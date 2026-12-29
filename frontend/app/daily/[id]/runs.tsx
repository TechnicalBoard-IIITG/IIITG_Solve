"use client";

import { useState } from "react";
import styles from "./workspace.module.css";
import { errorText } from "../../use-report";

type Props={onRun:()=>void;event:string;language:string;source:string;examples:number};
export default function Runs({onRun,event,language,source,examples}:Props){
  const [choice,setChoice]=useState("0");
  const [input,setInput]=useState("");
  const [busy,setBusy]=useState(false);
  const [message,setMessage]=useState("");
  async function run(){
    onRun();
    setBusy(true);setMessage("Sending run…");
    try {
      const me=await fetch("/api/v1/me",{cache:"no-store"});
      if(!me.ok)throw new Error("Sign in again to run code.");
      const {csrf}=await me.json();
      const response=await fetch("/api/v1/runs",{method:"POST",headers:{"Content-Type":"application/json","X-CSRF-Token":csrf},
        body:JSON.stringify({event_id:event,language,source,...(choice==="custom"?{input}:{example:Number(choice)})})});
      if(!response.ok)throw new Error(response.status===404?"The problem is no longer open for your division.":response.status===400?"Check your source and input. Each must fit within 64 KiB.":"Could not complete the run. Try again.");
      const result=await response.json();setMessage(result.stdout);
    }catch(err){setMessage(errorText(err, "Run failed."));}finally{setBusy(false);}
  }
  return <section aria-label="Test your input">
    <label>Run input <select value={choice} onChange={e=>setChoice(e.target.value)}>{Array.from({length:examples},(_,i)=><option key={i} value={i}>Example {i+1}</option>)}<option value="custom">Custom input</option></select></label>
    {choice==="custom" && <label className={styles.customInput}>Custom input<textarea rows={4} value={input} onChange={e=>setInput(e.target.value)}/></label>}
    <button disabled={busy||!source.trim()} onClick={run}>Run code</button>
    <p className={styles.result}>The development judge acknowledges runs without executing code. Runs award zero points.</p>
    {message && <h3 className={styles.result}>Run result</h3>}<output className={styles.result} aria-live="polite">{message}</output></section>;
}
