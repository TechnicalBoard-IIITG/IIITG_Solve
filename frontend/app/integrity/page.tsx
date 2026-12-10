"use client";
import {useState,useEffect} from "react";

type Case = {id:string;submission_id:string;reason:string;state:string;history:{kind:string;note:string}[]};
const staffActions:Record<string,string[]> = {
 appealed:["uphold","overturn"], review:["evidence","finalist_check","notify"], notified:["evidence","finalist_check","clear"], responded:["evidence","finalist_check","clear","propose_disqualification"],
 awaiting_approval:["approve_disqualification","decline_disqualification"],
};
const studentActions:Record<string,string[]> = {notified:["respond"],disqualified:["appeal"]};

export default function Integrity(){
 const [staff,setStaff]=useState(false),[csrf,setCsrf]=useState("");
 const [cases,setCases]=useState<Case[]>([]),[personal,setPersonal]=useState<Case[]>([]);
 const [evidence,setEvidence]=useState<{id:string;source:string;session_id:string}|null>(null);
 const [message,setMessage]=useState(""),[busy,setBusy]=useState(true);
 async function request(path:string,body?:unknown){
  const res=await fetch("/api/v1/"+path,{cache:"no-store",method:body?"POST":"GET",headers:{"Content-Type":"application/json","X-CSRF-Token":csrf},body:body?JSON.stringify(body):undefined});
  if(!res.ok) throw Error("Request failed ("+res.status+").");
  return res.json();
 }
 async function refresh(reviewer:boolean){
  setPersonal(await request("integrity"));
  if(reviewer)setCases(await request("admin/integrity"));
 }
 useEffect(()=>{(async()=>{
  const me=await request("me");setCsrf(me.csrf);
  const access=await request("me/access");const reviewer=access.permissions.includes("integrity.review");
  setStaff(reviewer);await refresh(reviewer);
 })().catch(e=>setMessage(e.message)).finally(()=>setBusy(false));},[]);
 async function save(path:string,body:unknown,compare=false){
  setBusy(true);setMessage("");
  try{const result=await request(path,body);await refresh(staff);
    if(compare)setMessage("Shared five-token sequences: "+result.shared+" (first submission: "+result.left+", second: "+result.right+").");
  }catch(e){setMessage(e instanceof Error?e.message:"Request failed.");}finally{setBusy(false);}
 }
 function display(item:Case,reviewer:boolean){
  const actions=(reviewer?staffActions:studentActions)[item.state]??[];
  return <article key={item.id}><h3>{item.reason}</h3><p>Receipt {item.submission_id} · {item.state}</p>
   <ol>{item.history.map((entry,i)=><li key={i}>{entry.kind} · {entry.note}</li>)}</ol>
   {reviewer && actions.includes("finalist_check") && <p>For a supervised finalist check, record the task, explanation of the algorithm, handling of edge cases, accommodations offered and outcome.</p>}
   {actions.length>0 && <form onSubmit={e=>{e.preventDefault();const data=new FormData(e.currentTarget);void save("integrity/"+item.id+"/actions",Object.fromEntries(data));}}>
    <label>Action <select name="action">{actions.map(action=><option key={action}>{action}</option>)}</select></label>{" "}
    <label>Statement <textarea name="note" required maxLength={500}/></label>{" "}<button disabled={busy}>Record action</button>
   </form>}
   {reviewer && <button disabled={busy} onClick={async()=>{try{setEvidence({id:item.id,...await request("admin/integrity/"+item.id+"/evidence")});}catch(e){setMessage(e instanceof Error?e.message:"Request failed.");}}}>Read submitted source</button>}
   {evidence?.id===item.id && <details open><summary>Submitted source</summary><pre>{evidence.source}</pre>{evidence.session_id && <p><a href="/replay-review">Review replay or place a hold</a> · {evidence.session_id}</p>}</details>}
   {reviewer && <form onSubmit={e=>{e.preventDefault();void save("admin/integrity/"+item.id+"/compare",Object.fromEntries(new FormData(e.currentTarget)),true);}}>
    <label>Comparison receipt <input name="submission_id" required/></label> <button disabled={busy}>Compare sources</button>
   </form>}
  </article>;
 }
 return <main><a href="/">Account</a><h1>Integrity cases</h1><p role="status">{message}</p>
 <h2>Your notices</h2>{personal.map(c=>display(c,false))}{!busy && !personal.length && <p>No notices.</p>}
 {staff && <section><h2>Reviewer queue</h2><form onSubmit={e=>{e.preventDefault();void save("admin/integrity",Object.fromEntries(new FormData(e.currentTarget)));}}>
 <label>Submission receipt <input name="submission_id" required/></label>{" "}
 <label>Reason for review <textarea name="Reason" required maxLength={500}/></label>{" "}<button disabled={busy}>Open case</button></form>
 {cases.map(c=>display(c,true))}</section>}</main>;
}
