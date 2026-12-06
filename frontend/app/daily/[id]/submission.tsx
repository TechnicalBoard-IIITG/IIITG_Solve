"use client";

import { useEffect, useRef, useState } from "react";

type Attempt = { body: string; key: string; payload?:string };
type Receipt = { id: string; received_at: string; state: string };

export default function Submission({ event, account, language, source, mark }: {
  event: string; account: string; language: string; source: string; mark:(key:string)=>{session_id:string;last_ack:number}|undefined
}) {
  const storageKey = "iiitgsolve:pending:" + account + ":" + event;
  const attempt = useRef<Attempt | null>(null);
  const sending = useRef(false);
  const [busy, setBusy] = useState(false);
  const [message, setMessage] = useState("");
  const [receipt, setReceipt] = useState<Receipt | null>(null);

  const receiptId = receipt?.id;
  const queued = receipt?.state === "queued";
  useEffect(() => {
    if (!receiptId || !queued) return;
    const live = new EventSource("/api/v1/submissions/" + receiptId + "/live");
    live.onmessage = event => {
      const snapshot: Receipt = JSON.parse(event.data);
      setReceipt(current => current?.id === snapshot.id ? snapshot : current);
      if (snapshot.state !== "queued") live.close();
    };
    return () => live.close();
  }, [receiptId, queued]);

  async function submit() {
    if (sending.current) return;
    sending.current = true;
    setBusy(true);
    setMessage("Submitting…");
    try {
      const body = JSON.stringify({ event_id: event, language, source });
      if (!attempt.current) {
        try { attempt.current = JSON.parse(sessionStorage.getItem(storageKey) || "null"); } catch {}
      }
      if (attempt.current?.body !== body) {
        const key=crypto.randomUUID();
        const ref=mark(key);
        const hash=await crypto.subtle.digest("SHA-256",new TextEncoder().encode(source));
        const source_sha256=Array.from(new Uint8Array(hash),b=>b.toString(16).padStart(2,"0")).join("");
        const payload=ref?JSON.stringify({...JSON.parse(body),replay:{...ref,source_sha256}}):body;
        attempt.current = { body, key, payload };
        try { sessionStorage.setItem(storageKey, JSON.stringify(attempt.current)); } catch {}
      }
      const me = await fetch("/api/v1/me", { cache: "no-store" });
      if (!me.ok) throw new Error("Sign in again to submit.");
      const { csrf } = await me.json();
      const response = await fetch("/api/v1/submissions", {
        method: "POST", body:attempt.current.payload??body, headers: {
          "Content-Type": "application/json", "X-CSRF-Token": csrf, "Idempotency-Key": attempt.current.key
        }
      });
      if (!response.ok) throw new Error(response.status === 404 ? "This event is unavailable for your division or has closed."
        : response.status === 400 ? "Enter a Python or C++ solution of up to 64 KiB." : "Could not confirm your submission. Retry with the same source.");
      setReceipt(await response.json());
      attempt.current = null;
      try { sessionStorage.removeItem(storageKey); } catch {}
      setMessage("");
    } catch (err) {
      setMessage(err instanceof Error ? err.message : "Could not confirm your submission.");
    } finally {
      sending.current = false;
      setBusy(false);
    }
  }

  async function refresh() {
    if (!receipt) return;
    setBusy(true);
    try {
      const res = await fetch("/api/v1/submissions/" + receipt.id, {cache: "no-store"});
      if (!res.ok) throw new Error();
      setReceipt(await res.json());
      setMessage("");
    } catch { setMessage("Could not refresh the verdict."); }
    finally { setBusy(false); }
  }

  const labels: Record<string, string> = {
    queued: "Queued for judging", AC: "Accepted", WA: "Wrong answer", CE: "Compilation error",
    RE: "Runtime error", TLE: "Time limit exceeded", MLE: "Memory limit exceeded",
    OLE: "Output limit exceeded", IE: "Judge error"
  };
  return <section><h3>Ranked submission</h3>
    <button disabled={busy || !source.trim()} onClick={submit}>Submit for ranking</button>
    <div aria-live="polite">{message}
      {receipt && <p>Receipt <a href={"/api/v1/submissions/" + receipt.id}>{receipt.id}</a> · {labels[receipt.state] ?? receipt.state} · Received {new Date(receipt.received_at).toLocaleTimeString("en-IN", { timeZone: "Asia/Kolkata" })} IST</p>}
    </div>
    {receipt?.state === "queued" && <button disabled={busy} onClick={refresh}>Refresh verdict</button>}
  </section>;
}
