"use client";

import { use, useEffect, useState } from "react";
import Markdown from "react-markdown";
import CodeEditor from "./editor";
import styles from "./workspace.module.css";

type Problem = {event_id:string; title:string; statement:string; constraints:string; division:string; closes_at:string;
  limits:{time_ms:number;memory_mib:number;output_bytes:number}; examples:{input:string;expected:string}[]; starters:Record<string,string>};

function Workspace({problem}:{problem:Problem}) {
  const [language,setLanguage]=useState("python");
  const [plain,setPlain]=useState(false);
  const [sources,setSources]=useState(problem.starters);
  const change=(code:string)=>setSources(prev=>({...prev,[language]:code}));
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
    </section></div>
  </>;
}

export default function Page({params}:{params:Promise<{id:string}>}){
  const {id}=use(params);
  const [problem,setProblem]=useState<Problem|null>(null);
  const [message,setMessage]=useState("Loading problem…");
  useEffect(()=>{
    const controller=new AbortController();
    setProblem(null);setMessage("Loading problem…");
    (async()=>{
      const res=await fetch("/api/v1/events/"+encodeURIComponent(id)+"/problem",{cache:"no-store",signal:controller.signal});
      if(!res.ok)throw new Error(res.status===401?"Sign in to open this problem.":res.status===404?"This problem is unavailable for your division or the event has closed.":"Could not load the problem.");
      const data=await res.json();if(!controller.signal.aborted)setProblem(data);
    })().catch(err=>{if(!controller.signal.aborted)setMessage(err.message);});
    return ()=>controller.abort();
  },[id]);
  return <main><a href="/">Student account</a>{problem?.event_id===id?<Workspace key={id} problem={problem}/>:<p role="status">{message}</p>}</main>;
}
