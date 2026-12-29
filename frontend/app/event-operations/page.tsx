"use client";

import Reconciliation from "./reconciliation";
import {FormEvent, useCallback, useEffect, useState} from "react";
import PortalShell, { TerminalPanel } from "../portal-shell";
import { errorText } from "../use-report";

type Target={id:string;position:number;version:string;versions:string[]};
type EventRow={id:string;kind:string;division:string;local_date:string;closes_at:string;revision:number;state:string;targets:Target[]};

export default function Operations(){
 const [events,setEvents]=useState<EventRow[]>([]);
 const [id,setId]=useState("");
 const [action,setAction]=useState("pause");
 const [targetId,setTargetId]=useState("");
 const [policy,setPolicy]=useState("daily");
 const [message,setMessage]=useState("Loading events…");
 const [busy,setBusy]=useState(false);
 const [csrf,setCsrf]=useState("");
 const event=events.find(e=>e.id===id);
 const target=event?.targets.find(t=>t.id===targetId);
 const load=useCallback(async()=>{
  const res=await fetch("/api/v1/admin/events",{cache:"no-store"});
  if(!res.ok)throw Error("Coordinator access is required.");
  setEvents(await res.json());
 },[]);
 useEffect(()=>{(async()=>{await load();const res=await fetch("/api/v1/me");if(res.ok)setCsrf((await res.json()).csrf);setMessage("");})().catch(e=>setMessage(errorText(e)));},[load]);
 async function save(path:string,body:object){
 setBusy(true);
 try {
 const res=await fetch("/api/v1/"+path,{method:"POST",headers:{"Content-Type":"application/json","X-CSRF-Token":csrf},body:JSON.stringify(body)});
 if(!res.ok)throw Error(res.status===409?"The event or policy conflicts with this change. Review its current state.":"Change declined. Check the fields and your access.");
 setMessage("Change recorded.");
 }catch(e){setMessage(errorText(e, "Change failed."));}
 finally{await load().catch(e=>setMessage(errorText(e)));setBusy(false);}
 }
 function apply(e:FormEvent<HTMLFormElement>){
 e.preventDefault();if(!event)return;
 const f=new FormData(e.currentTarget);
 const body={action,reason:f.get("reason"),revision:event.revision,
 ...(action==="extend"?{deadline:new Date(String(f.get("deadline"))+"+05:30").toISOString()}:{}),
 ...(["correct","rejudge"].includes(action)?{target_id:targetId}:{}),
 ...(action==="correct"?{version_id:f.get("version")}:{})};
 void save("admin/events/"+id+"/actions",body);
 }
 return (
   <PortalShell
     path="~/staff/event-operations"
     title="Event operations"
     aside={
       <>
         <TerminalPanel title="staff.links">
           <ul className="rules-list">
             <li><a className="link-cell" href="/daily-schedule">Daily schedule</a></li>
             <li><a className="link-cell" href="/operations-health">Operational health</a></li>
             <li><a className="link-cell" href="/championship">Championship closure</a></li>
             <li><a className="link-cell" href="/">Overview</a></li>
           </ul>
         </TerminalPanel>
         <TerminalPanel title="ops.notes">
           <ul className="rules-list">
             <li>Every incident action and policy edit requires a documented reason.</li>
             <li>Extensions and policy changes use Asia/Kolkata (IST) times.</li>
             <li>Policy edits apply only to future events.</li>
           </ul>
         </TerminalPanel>
       </>
     }
   >
     <TerminalPanel title="event.controls">
       <div className="panel-body">
         <form onSubmit={apply}>
           <label>Event <select value={id} required onChange={e=>{setId(e.target.value);setTargetId("");}}>
           <option value="">Choose an event</option>{events.map(e=><option key={e.id} value={e.id}>{e.local_date} · {e.division} · {e.kind} · {e.state}</option>)}</select></label>
           {event && <>
             <p className="stats-note">Current deadline {new Date(event.closes_at).toLocaleString("en-IN",{timeZone:"Asia/Kolkata"})} IST · revision {event.revision}</p>
             <label>Action <select value={action} onChange={e=>setAction(e.target.value)}>{["pause","resume","extend","cancel","correct","rejudge"].map(a=><option key={a}>{a}</option>)}</select></label>
             {action==="extend" && <label>New deadline (IST) <input name="deadline" type="datetime-local" required/></label>}
             {["correct","rejudge"].includes(action) && <label>Problem <select required={action==="correct"} value={targetId} onChange={e=>setTargetId(e.target.value)}>
             <option value="">{action==="rejudge"?"All event problems":"Choose a problem"}</option>{event.targets.map(t=><option key={t.id} value={t.id}>Problem {t.position}</option>)}</select></label>}
             {action==="correct" && <label>Approved replacement <select required name="version" key={targetId}><option value="">Choose a version</option>{target?.versions.filter(v=>v!==target.version).map(v=><option key={v}>{v}</option>)}</select></label>}
             <label>Reason shown to students <textarea name="reason" maxLength={500} required/></label>
             {action==="cancel" && <p className="verdict-bad">Cancellation closes entry and reverses this event’s awards.</p>}
             <button disabled={busy||!csrf}>Apply event change</button>
           </>}
         </form>
         <p role="status">{message}</p>
       </div>
     </TerminalPanel>
     {event && (
       <TerminalPanel title="event.reconciliation">
         <div className="panel-body">
           <Reconciliation key={event.id+":"+event.revision} id={event.id}/>
         </div>
       </TerminalPanel>
     )}
     <TerminalPanel title="announcements.publish">
       <div className="panel-body">
         <form onSubmit={e=>{e.preventDefault();const f=new FormData(e.currentTarget);
         void save("admin/announcements",{division:f.get("division"),title:f.get("title"),body:f.get("body")});}}>
           <label>Audience <select name="division"><option value="">Both divisions</option><option>junior</option><option>senior</option></select></label>
           <label>Title <input name="title" required maxLength={100}/></label>
           <label>Message <textarea name="body" required maxLength={500}/></label>
           <button disabled={busy||!csrf}>Publish for seven days</button>
         </form>
       </div>
     </TerminalPanel>
     <TerminalPanel title="policy.schedule">
       <div className="panel-body">
         <form onSubmit={e=>{e.preventDefault();const f=new FormData(e.currentTarget);
         void save("admin/settings",{kind:policy,division:f.get("division")||"",date:f.get("date"),minutes:Number(f.get("minutes")),
         points:String(f.get("points")).split(",").map(Number),reason:f.get("reason")});}}>
           <label>Event type <select value={policy} onChange={e=>setPolicy(e.target.value)}><option>daily</option><option>contest</option></select></label>
           {policy==="daily" && <label>Division <select name="division"><option>junior</option><option>senior</option></select></label>}
           <label>Effective date (IST) <input name="date" type="date" required/></label>
           <label>Duration in minutes <input name="minutes" type="number" min="1" max="1440" required/></label>
           <label>{policy==="daily"?"Points per solve":"Points for four slots, comma-separated"} <input name="points" required/></label>
           <label>Policy change reason <textarea name="reason" maxLength={500} required/></label>
           <button disabled={busy||!csrf}>Schedule policy</button>
         </form>
       </div>
     </TerminalPanel>
   </PortalShell>
 );
}
