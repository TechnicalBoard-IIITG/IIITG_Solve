"use client";

import { useCallback, useEffect, useState } from "react";

type Contest = { id:string; division:string; state:string; opens_at:string; closes_at:string; policy_id:string; rules:string; registered:boolean;
 problems:{id:string;position:number;title:string;points:number}[] };
type Payload = {server_time:string;contests:Contest[]};

export default function Contests(){
 const [data,setData]=useState<Payload|null>(null);
 const [clock,setClock]=useState(0);
 const [anchor,setAnchor]=useState(0);
 const [csrf,setCsrf]=useState("");
 const [manage,setManage]=useState(false);
 const [message,setMessage]=useState("");
 const refresh=useCallback(async()=>{
   const res=await fetch("/api/v1/contests",{cache:"no-store"});
   if(!res.ok)throw Error("Sign in to view Sunday contests.");
   const snapshot:Payload=await res.json();
   setAnchor(Date.parse(snapshot.server_time)-performance.now());setClock(Date.parse(snapshot.server_time));setData(snapshot);
 },[]);
 useEffect(()=>{
   async function load(){
     await refresh();
     const me=await fetch("/api/v1/me");if(me.ok)setCsrf((await me.json()).csrf);
     const access=await fetch("/api/v1/me/access");if(access.ok)setManage((await access.json()).permissions.includes("event.manage"));
   }
   load().catch(e=>setMessage(e.message));
   const timer=setInterval(()=>refresh().catch(e=>setMessage(e.message)),5000);
   return ()=>clearInterval(timer);
 },[refresh]);
 useEffect(()=>{const timer=setInterval(()=>setClock(anchor+performance.now()),1000);return ()=>clearInterval(timer);},[anchor]);
 async function post(path:string,body:object){
   const res=await fetch("/api/v1/"+path,{method:"POST",headers:{"Content-Type":"application/json","X-CSRF-Token":csrf},body:JSON.stringify(body)});
   if(!res.ok)throw Error(res.status===409?"Check the Sunday slot, rules version and available problem inventory.":"The request could not be completed.");
   await refresh();
 }
 return <main><a href="/">Student account</a><h1>Sunday contests</h1>
 {manage && <form onSubmit={async e=>{e.preventDefault();const f=new FormData(e.currentTarget);
 try{await post("admin/contests",{division:f.get("division"),date:f.get("date")});setMessage("Contest scheduled.");}catch(err){setMessage(String(err));}}}>
 <h2>Schedule a contest</h2><label>Sunday <input required type="date" name="date"/></label>{" "}
 <label>Division <select name="division"><option>junior</option><option>senior</option></select></label>{" "}
 <button>Schedule four problems</button></form>}
 <p role="status">{message}</p>
 {data?.contests.length===0 && <p>No contests scheduled for your division.</p>}
 {data?.contests.map(c=><section key={c.id}><h2>{c.division} · {new Date(c.opens_at).toLocaleDateString("en-IN",{timeZone:"Asia/Kolkata"})}</h2>
 <p>{new Date(c.opens_at).toLocaleTimeString("en-IN",{timeZone:"Asia/Kolkata"})} to {new Date(c.closes_at).toLocaleTimeString("en-IN",{timeZone:"Asia/Kolkata"})} IST · {c.state}</p>
 {c.state==="open" && <p>{Math.max(0,Math.ceil((Date.parse(c.closes_at)-clock)/60000))} minutes remaining</p>}
 <p>{c.rules}</p>
 {!c.registered && c.state!=="closed" && <form onSubmit={async e=>{e.preventDefault();try{await post("contests/"+c.id+"/register",{policy_id:c.policy_id,accepted:true});setMessage("Registered.");}catch(err){setMessage(String(err));}}}>
 <label><input required type="checkbox"/> I accept these contest rules.</label>{" "}<button disabled={!csrf}>Register</button></form>}
 {c.registered && <p>Registered</p>}
 {c.problems.length>0 && <ol>{c.problems.map(p=><li key={p.id}><a href={"/daily/"+p.id}>{p.title}</a> · {p.points} points</li>)}</ol>}
 </section>)}</main>;
}
