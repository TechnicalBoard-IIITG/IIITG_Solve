"use client";

import { useRef, useState } from "react";

type Attempt = { body: string; key: string };
type Receipt = { id: string; received_at: string; state: string };

export default function Submission({ event, account, language, source }: {
  event: string; account: string; language: string; source: string
}) {
  const storageKey = "iiitgsolve:pending:" + account + ":" + event;
  const attempt = useRef<Attempt | null>(null);
  const sending = useRef(false);
  const [busy, setBusy] = useState(false);
  const [message, setMessage] = useState("");
  const [receipt, setReceipt] = useState<Receipt | null>(null);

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
        attempt.current = { body, key: crypto.randomUUID() };
        try { sessionStorage.setItem(storageKey, JSON.stringify(attempt.current)); } catch {}
      }
      const me = await fetch("/api/v1/me", { cache: "no-store" });
      if (!me.ok) throw new Error("Sign in again to submit.");
      const { csrf } = await me.json();
      const response = await fetch("/api/v1/submissions", {
        method: "POST", body, headers: {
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

  return <section><h3>Ranked submission</h3>
    <button disabled={busy || !source.trim()} onClick={submit}>Submit for ranking</button>
    <div aria-live="polite">{message}
      {receipt && <p>Receipt <a href={"/api/v1/submissions/" + receipt.id}>{receipt.id}</a> · {receipt.state} · Received {new Date(receipt.received_at).toLocaleTimeString("en-IN", { timeZone: "Asia/Kolkata" })} IST</p>}
    </div>
  </section>;
}
