"use client";

import { useEffect, useState } from "react";
import PortalShell, { TerminalPanel } from "../portal-shell";
import { errorText } from "../use-report";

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
  })().catch(e=>setMessage(errorText(e)));},[]);
  async function change(path:string,body:object){
    setBusy(true);
    try{
      const response=await fetch("/api/v1/admin/potd/"+path,{method:"POST",headers:{"Content-Type":"application/json","X-CSRF-Token":csrf},body:JSON.stringify(body)});
      await refresh();
      setMessage(response.ok?"Schedule updated.":"The slot or inventory has changed. Review the refreshed schedule.");
    }catch{setMessage("Could not update the schedule.");}finally{setBusy(false);}
  }
  return (
    <PortalShell
      path="~/staff/daily-schedule"
      title="Daily schedule"
      aside={
        <>
          <TerminalPanel title="staff.links">
            <ul className="rules-list">
              <li><a className="link-cell" href="/operations-health">Operational health</a></li>
              <li><a className="link-cell" href="/event-operations">Event operations</a></li>
              <li><a className="link-cell" href="/problems">Private problem bank</a></li>
              <li><a className="link-cell" href="/">Overview</a></li>
            </ul>
          </TerminalPanel>
          <TerminalPanel title="schedule.notes">
            <ul className="rules-list">
              <li>Slots are scheduled in Asia/Kolkata dates.</li>
              <li>Empty pools raise an alert so you can assign a reserve or cancel.</li>
            </ul>
          </TerminalPanel>
        </>
      }
    >
      <TerminalPanel title="potd.slots" tag={String(board.events.length).padStart(2, "0")}>
        <div className="panel-body">
          {csrf && (
            <fieldset disabled={busy} style={{ border: 0, padding: 0, margin: 0, display: "grid", gap: "18px" }}>
              <legend style={{ color: "var(--muted)", marginBottom: "8px" }}>Division events · Kolkata dates</legend>
              <div>
                <button type="button" onClick={() => refresh().catch(e => setMessage(errorText(e)))}>Refresh schedule</button>
              </div>
              {board.events.map(e => (
                <section key={e.id} style={{ paddingTop: "14px", borderTop: "1px solid var(--line)" }}>
                  <h2 style={{ margin: "0 0 6px" }}>{e.local_date} · {e.division}</h2>
                  <p style={{ margin: "0 0 10px", color: "var(--muted)" }}>
                    {e.state}{e.method ? " · " + e.method.replaceAll("_", " ") : ""}{e.alert ? " · " + e.alert.replaceAll("_", " ") : ""}
                  </p>
                  {e.alert === "pool_empty" && (
                    <div style={{ display: "flex", flexWrap: "wrap", gap: "10px" }}>
                      {e.reserves.map(v => <button type="button" key={v} onClick={() => change(e.id + "/resolve", { action: "reserve", version_id: v })}>Use reserve {v}</button>)}
                      <button type="button" onClick={() => { if (window.confirm("Cancel this division’s daily event?")) void change(e.id + "/resolve", { action: "cancel" }); }}>Cancel empty slot</button>
                    </div>
                  )}
                </section>
              ))}
            </fieldset>
          )}
          <p role="status">{message || (csrf ? "" : "Loading schedule…")}</p>
        </div>
      </TerminalPanel>
      {csrf && (
        <TerminalPanel title="emergency.inventory" tag={String(board.available.length).padStart(2, "0")}>
          <div className="panel-body">
            {board.available.length === 0 ? (
              <p className="stats-note">No unassigned approved versions.</p>
            ) : (
              <div style={{ display: "grid", gap: "12px" }}>
                {board.available.map(v => (
                  <p key={v.id} style={{ margin: 0, display: "flex", flexWrap: "wrap", alignItems: "center", justifyContent: "space-between", gap: "12px" }}>
                    <span className="mono">{v.division} · {v.id}</span>
                    <button type="button" disabled={busy} onClick={() => change("reserves/" + v.id, {})}>Set aside as reserve</button>
                  </p>
                ))}
              </div>
            )}
          </div>
        </TerminalPanel>
      )}
    </PortalShell>
  );
}
