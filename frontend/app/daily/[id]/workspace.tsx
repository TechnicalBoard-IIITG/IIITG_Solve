"use client";

import { use, useEffect, useRef, useState } from "react";
import Markdown from "react-markdown";
import CodeEditor from "./editor";
import Submission from "./submission";
import {plainChange,type Change,type Model,type ReplayEvent} from "./replay-events";
import {ReplayBuffer,recoverUploads} from "./replay-buffer";
import Monitoring from "./monitoring";
import Runs from "./runs";
import styles from "./workspace.module.css";

type Problem = {event_id:string; title:string; statement:string; constraints:string; division:string; closes_at:string;
  limits:{time_ms:number;memory_mib:number;output_bytes:number}; examples:{input:string;expected:string}[]; starters:Record<string,string>};

function Workspace({problem,account,beta}:{problem:Problem;account:string;beta:boolean}) {
  const [session,setSession]=useState<{id:string;csrf:string}|null>(null);
  const [language,setLanguage]=useState<Model>("python");
  const [plain,setPlain]=useState(false);
  const draftKey="iiitgsolve:draft:"+account+":"+problem.event_id+":";
  const [sources,setSources]=useState(()=>{
    const drafts={...problem.starters};
    try { for(const lang of Object.keys(drafts)) drafts[lang]=sessionStorage.getItem(draftKey+lang)??drafts[lang]; } catch { /* Storage can be disabled. */ }
    return drafts;
  });
  const sink=useRef<((event:ReplayEvent)=>void)|null>(null);
  const currentSources=useRef(sources);
  currentSources.current=sources;
  const recorder=useRef<ReplayBuffer|null>(null);
  useEffect(()=>{
    if(!session)return;
    const buffer=new ReplayBuffer(session.id,account,session.csrf);
    recorder.current=buffer;buffer.snapshots(currentSources.current);
    sink.current=event=>buffer.capture(event,currentSources.current);
    buffer.begin();
    const stopRecovery=recoverUploads(account,session.csrf,session.id);
    return ()=>{sink.current=null;recorder.current=null;buffer.stop();stopRecovery();};
  },[account,session]);
  const emit=(event:ReplayEvent)=>sink.current?.(event);
  useEffect(()=>{
    if(!session)return;
    const focus=()=>emit({kind:"focus"}),blur=()=>emit({kind:"blur"});
    const visibility=()=>emit({kind:document.hidden?"hidden":"visible"});
    const online=()=>emit({kind:"online"}),offline=()=>emit({kind:"offline"});
    window.addEventListener("focus",focus);window.addEventListener("blur",blur);
    document.addEventListener("visibilitychange",visibility);
    window.addEventListener("online",online);window.addEventListener("offline",offline);
    return ()=>{window.removeEventListener("focus",focus);window.removeEventListener("blur",blur);
      document.removeEventListener("visibilitychange",visibility);
      window.removeEventListener("online",online);window.removeEventListener("offline",offline);};
  },[session]);
  const change=(code:string,changes?:Change[],cause?:"undo"|"redo")=>{
    const edits=changes??plainChange(currentSources.current[language],code);
    currentSources.current={...currentSources.current,[language]:code};
    emit({kind:"edit",model:language,changes:edits,cause});
    setSources(prev=>({...prev,[language]:code}));
    try{sessionStorage.setItem(draftKey+language,code);}catch{ /* Keep the in-memory draft. */ }
  };
  return <>
    <h1>{problem.title}</h1>
    <p>{problem.division} division · Closes {new Date(problem.closes_at).toLocaleString("en-IN",{timeZone:"Asia/Kolkata"})} IST</p>
    <div className={styles.columns}><section aria-label="Problem description">
      <Markdown skipHtml components={{img:()=>null}}>{problem.statement}</Markdown>
      <h2>Constraints</h2><Markdown skipHtml components={{img:()=>null}}>{problem.constraints}</Markdown>
      <p>{problem.limits.time_ms} ms · {problem.limits.memory_mib} MiB · {problem.limits.output_bytes} output bytes</p>
      {problem.examples.map((ex,i)=><section key={i}><h3>Example {i+1}</h3><strong>Input</strong><pre>{ex.input}</pre><strong>Expected output</strong><pre>{ex.expected}</pre></section>)}
    </section><section aria-label="Solution workspace"><h2>Solution</h2>
      {!session ? <Monitoring event={problem.event_id} onStart={(id,csrf)=>setSession({id,csrf})}/> : <>
      <p><label>Language <select value={language} onChange={e=>{const next=e.target.value as Model;emit({kind:"language",model:next});setLanguage(next);}}>{Object.keys(problem.starters).sort().map(k=><option key={k} value={k}>{k==="cpp"?"C++":"Python"}</option>)}</select></label></p>
      <p><label><input type="checkbox" checked={plain} onChange={e=>setPlain(e.target.checked)}/> Use plain-text editor</label></p>
      {plain ? <label>Solution code<textarea rows={18} spellCheck={false} value={sources[language]} onPaste={e=>emit({kind:"paste",model:language,length:e.clipboardData.getData("text").length})} onChange={e=>{const input=e.nativeEvent as InputEvent;change(e.target.value,undefined,input.inputType==="historyUndo"?"undo":input.inputType==="historyRedo"?"redo":undefined);}}/></label> :
        <CodeEditor key={language} language={language} initial={sources[language]} onChange={change} onPaste={length=>emit({kind:"paste",model:language,length})} onError={()=>setPlain(true)}/>}
      {beta ? <p>Sample and custom runs are unavailable during the closed beta.</p> : <Runs onRun={()=>emit({kind:"run",model:language})} event={problem.event_id} language={language} source={sources[language]} examples={problem.examples.length}/>}
      <Submission mark={attempt=>{
        emit({kind:"submit",attempt,model:language});
        const buffer=recorder.current;
        return buffer?{session_id:buffer.id,last_ack:buffer.ack}:undefined;
      }} event={problem.event_id} account={account} language={language} source={sources[language]}/>
      </>}
    </section></div>
  </>;
}

export default function ProblemPage({params,contest=false}:{params:Promise<{id:string}>;contest?:boolean}){
  const {id}=use(params);
  const [problem,setProblem]=useState<Problem|null>(null);
  const [deadline,setDeadline]=useState<number|null>(null);
  const [remaining,setRemaining]=useState(0);
  useEffect(()=>{
    if(!contest || deadline===null)return;
    function tick(){setRemaining(Math.max(0,Math.ceil((deadline!-performance.now())/1000)));}
    tick();const timer=setInterval(tick,1000);return ()=>clearInterval(timer);
  },[deadline,contest]);
  const [notice,setNotice]=useState("");
  const [beta,setBeta]=useState(true);
  const [account,setAccount]=useState("");
  const [message,setMessage]=useState("Loading problem…");
  useEffect(()=>{
    const controller=new AbortController();
    setProblem(null);setMessage("Loading problem…");
    let previous="",loading=false;
    async function refresh(){
      if(loading)return;
      loading=true;
      try {
      const windowResponse=await fetch("/api/v1/events/"+encodeURIComponent(id)+"/window",{cache:"no-store",signal:controller.signal});
      if(!windowResponse.ok)throw Error(windowResponse.status===401?"Sign in to open this problem.":"Problem unavailable.");
      const window=await windowResponse.json();
      setDeadline(performance.now()+Date.parse(window.closes_at)-Date.parse(window.server_time));
      setNotice(window.notice||"");
      if(window.state!=="open"){previous="";setProblem(null);setMessage("Event "+window.state+".");return;}
      const next=id+":"+window.revision;
      if(previous===next)return;
      const res=await fetch("/api/v1/events/"+encodeURIComponent(id)+"/problem",{cache:"no-store",signal:controller.signal});
      if(!res.ok)throw new Error(res.status===401?"Sign in to open this problem.":res.status===404?"This problem is unavailable for your division or the event has closed.":"Could not load the problem.");

      const data=await res.json();

      const me=await fetch("/api/v1/me/access",{cache:"no-store",signal:controller.signal});
      if(!me.ok)throw new Error("Please sign in again.");
      const access=await me.json();
      if(!controller.signal.aborted){setBeta(access.closed_beta);setAccount(access.id);setProblem(data);previous=next;}
      } catch(err){if(!controller.signal.aborted){previous="";if(!(err instanceof TypeError))setProblem(null);setMessage(err instanceof Error?err.message:"Problem unavailable.");}}
      finally{loading=false;}
    }
    refresh();const timer=setInterval(refresh,5000);
    return ()=>{controller.abort();clearInterval(timer);};
  },[id]);
  return <main><a href="/">Student account</a>
    {contest && <> / <a href="/contests">Contest problems and clarifications</a>
      {problem && deadline!==null && <p>Time remaining: {Math.floor(remaining/60)}m {remaining%60}s</p>}</>}
    {notice && <p role="status">{notice}</p>}
    {problem?.event_id===id?<Workspace beta={beta} key={id} problem={problem} account={account}/>:<p role="status">{message}</p>}</main>;
}
