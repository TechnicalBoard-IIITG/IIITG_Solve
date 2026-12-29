"use client";

import {useEffect,useState} from "react";
import {TerminalPanel} from "./portal-shell";
import {istTime} from "./use-report";
type Notice={kind:string;local_date:string;action:string;reason:string;occurred_at:string;closes_at:string};
export default function EventNotices(){
 const [notices,setNotices]=useState<Notice[]>([]);
 useEffect(()=>{
 const controller=new AbortController();
 async function load(){const r=await fetch("/api/v1/event-notices",{signal:controller.signal,cache:"no-store"});if(r.ok)setNotices(await r.json());}
 const refresh=()=>load().catch(()=>{});refresh();const timer=setInterval(refresh,5000);
 return ()=>{controller.abort();clearInterval(timer);};
 },[]);
 if(!notices.length)return null;
 return <TerminalPanel title="event.notices"><div className="panel-body"><ul className="rules-list" style={{padding:0}}>{notices.map(n=><li key={n.occurred_at+n.kind}>{n.local_date} · {n.kind} · {n.action} — {n.reason}
 {n.action==="extend" && <> · New deadline {istTime(n.closes_at)}</>}</li>)}</ul></div></TerminalPanel>;
}
