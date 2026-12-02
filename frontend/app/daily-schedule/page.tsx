"use client";

import { useEffect, useState } from "react";

type Slot = {id:string; division:string; local_date:string; state:string; method:string|null; alert:string|null; reserves:string[]};
type Board = {events:Slot[]; available:{id:string; division:string}[]};

export default function DailySchedule(){
  const [board,setBoard]=useState<Board>({events:[],available:[]});
  const [csrf,setCsrf]=useState("");
  const [message,setMessage]=useState("");
  const [busy,setBusy]=useState(false);
  async function refresh(){
    const response=await fetch("/api/v1/admin/potd",{cache:"no-store"});
    if(!response.ok)throw new Error("Coordinator access is required.");
    setBoard(await response.json());
  }
  useEffect(()=>{(async()=>{
    const me=await fetch("/api/v1/me",{cache:"no-store"});
    if(!me.ok)throw new Error("Sign in with a coordinator account.");
    await refresh();setCsrf((await me.json()).csrf);
  })().catch(e=>setMessage(e.message));},[]);
  async function change(path:string,body:object){
    setBusy(true);
    try{
      const response=await fetch("/api/v1/admin/potd/"+path,{method:"POST",headers:{"Content-Type":"application/json","X-CSRF-Token":csrf},body:JSON.stringify(body)});
      await refresh();
      setMessage(response.ok?"Schedule updated.":"The slot or inventory has changed. Review the refreshed schedule.");
    }catch{setMessage("Could not update the schedule.");}finally{setBusy(false);}
  }
  return <main><a href="/">Student account</a><h1>Daily schedule</h1>
    {csrf && <fieldset disabled={busy}><legend>Division events · Kolkata dates</legend>
      <button onClick={()=>refresh().catch(e=>setMessage(e.message))}>Refresh schedule</button>
      {board.events.map(e=><section key={e.id}><h2>{e.local_date} · {e.division}</h2>
        <p>{e.state}{e.method?" · "+e.method.replaceAll("_"," "):""}{e.alert?" · "+e.alert.replaceAll("_"," "):""}</p>
        {e.alert==="pool_empty" && <>
          {e.reserves.map(v=><button key={v} onClick={()=>change(e.id+"/resolve",{action:"reserve",version_id:v})}>Use reserve {v}</button>)}
          <button onClick={()=>{if(window.confirm("Cancel this division’s daily event?"))void change(e.id+"/resolve",{action:"cancel"});}}>Cancel empty slot</button>
        </>}
      </section>)}
      <h2>Emergency inventory</h2>{board.available.length===0 && <p>No unassigned approved versions.</p>}
      {board.available.map(v=><p key={v.id}>{v.division} · {v.id} <button onClick={()=>change("reserves/"+v.id,{})}>Set aside as reserve</button></p>)}
    </fieldset>}<p role="status">{message}</p></main>;
}
