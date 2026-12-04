"use client";

import { use, useEffect, useState } from "react";
import Markdown from "react-markdown";
import CodeEditor from "./editor";
import Submission from "./submission";
import Runs from "./runs";
import styles from "./workspace.module.css";

type Problem = {event_id:string; title:string; statement:string; constraints:string; division:string; closes_at:string;
  limits:{time_ms:number;memory_mib:number;output_bytes:number}; examples:{input:string;expected:string}[]; starters:Record<string,string>};

function Workspace({problem,account}:{problem:Problem;account:string}) {
  const [language,setLanguage]=useState("python");
  const [plain,setPlain]=useState(false);
  const draftKey="iiitgsolve:draft:"+account+":"+problem.event_id+":";
  const [sources,setSources]=useState(()=>{
    const drafts={...problem.starters};
    try { for(const lang of Object.keys(drafts)) drafts[lang]=sessionStorage.getItem(draftKey+lang)??drafts[lang]; } catch { /* Storage can be disabled. */ }
    return drafts;
  });
  const change=(code:string)=>{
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
      <p><label>Language <select value={language} onChange={e=>setLanguage(e.target.value)}>{Object.keys(problem.starters).sort().map(k=><option key={k} value={k}>{k==="cpp"?"C++":"Python"}</option>)}</select></label></p>
      <p><label><input type="checkbox" checked={plain} onChange={e=>setPlain(e.target.checked)}/> Use plain-text editor</label></p>
      {plain ? <label>Solution code<textarea rows={18} spellCheck={false} value={sources[language]} onChange={e=>change(e.target.value)}/></label> :
        <CodeEditor key={language} language={language} initial={sources[language]} onChange={change} onError={()=>setPlain(true)}/>}
      <Runs event={problem.event_id} language={language} source={sources[language]} examples={problem.examples.length}/>
      <Submission event={problem.event_id} account={account} language={language} source={sources[language]}/>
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
  const [account,setAccount]=useState("");
  const [message,setMessage]=useState("Loading problem…");
  useEffect(()=>{
    const controller=new AbortController();
    setProblem(null);setMessage("Loading problem…");
    (async()=>{
      const res=await fetch("/api/v1/events/"+encodeURIComponent(id)+"/problem",{cache:"no-store",signal:controller.signal});
      if(!res.ok)throw new Error(res.status===401?"Sign in to open this problem.":res.status===404?"This problem is unavailable for your division or the event has closed.":"Could not load the problem.");
      const serverDate=res.headers.get("Date");
      const data=await res.json();
      if(serverDate && !controller.signal.aborted)setDeadline(performance.now()+Date.parse(data.closes_at)-Date.parse(serverDate));
      const me=await fetch("/api/v1/me/access",{cache:"no-store",signal:controller.signal});
      if(!me.ok)throw new Error("Please sign in again.");
      const access=await me.json();
      if(!controller.signal.aborted){setAccount(access.id);setProblem(data);}
    })().catch(err=>{if(!controller.signal.aborted)setMessage(err.message);});
    return ()=>controller.abort();
  },[id]);
  return <main><a href="/">Student account</a>
    {contest && <> / <a href="/contests">Contest problems and clarifications</a>
      {problem && deadline!==null && <p>Time remaining: {Math.floor(remaining/60)}m {remaining%60}s</p>}</>}
    {problem?.event_id===id?<Workspace key={id} problem={problem} account={account}/>:<p role="status">{message}</p>}</main>;
}
