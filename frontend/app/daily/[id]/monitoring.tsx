"use client";
import {useState} from "react";
import styles from "./workspace.module.css";

export default function Monitoring({event,onStart}:{event:string;onStart:(id:string,csrf:string)=>void}){
 const [busy,setBusy]=useState(false);
 const [message,setMessage]=useState("");
 const [id]=useState(()=>crypto.randomUUID());
 async function start(){
 setBusy(true);
 try{
 const me=await fetch("/api/v1/me",{cache:"no-store"});if(!me.ok)throw Error();
 const {csrf}=await me.json();
 const res=await fetch("/api/v1/replay/sessions",{method:"POST",headers:{"Content-Type":"application/json","X-CSRF-Token":csrf},
 body:JSON.stringify({id,event_id:event,notice_version:1,accepted:true})});
 if(!res.ok)throw Error();onStart(id,csrf);
 }catch{setMessage("Could not start the ranked session. Please retry.");}finally{setBusy(false);}
 }
 return <section className={styles.gate}><h2>Ranked editor monitoring</h2>
 <p>Work independently. AI assistance, collaboration and sharing solutions are prohibited. This workspace records solution edits, paste length, language changes, page focus and connectivity, and run and submission markers for competition review. A recording gap alone does not establish misconduct.</p>
 <button className={styles.submit} disabled={busy} onClick={start}>Accept rules and open ranked editor</button><p role="status">{message}</p></section>;
}
