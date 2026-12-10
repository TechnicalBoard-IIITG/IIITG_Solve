"use client";

import { useEffect, useState, type FormEvent } from "react";
import SourceDiff from "./source-diff";

type Session = { id: string; target_id: string; started_at: string; hold: string };
type Entry = { seq: number; end_seq?: number; elapsed_ms: number; kind: string; model?: string; incomplete?: boolean };
type Submission = { model: string; receipt_id?: string; source_sha256?: string; status: string };
type Snapshot = {
  seq: number;
  last_seq: number;
  models: Record<string, string>;
  incomplete: boolean;
  previous_source?: string;
  submission?: Submission;
  timeline: Entry[];
  hold: string;
};

const API = "/api/v1/admin/replay";
const holdReasons = { integrity_review: "Integrity review", appeal: "Appeal", legal: "Legal hold" };
const labels: Record<string, string> = {
  snapshot: "Snapshot", edit: "Edit", submit: "Submission", run: "Run", language: "Language switch",
  paste: "Paste", focus: "Focus", blur: "Blur", visible: "Page visible", hidden: "Page hidden",
  online: "Reconnect", offline: "Disconnect", missing: "Missing sequences", gap: "Recording gap",
};
const submissionResults: Record<string, string> = {
  match: "Source digest matches the receipt", mismatch: "Source digest or language differs from the receipt",
  incomplete: "Source could not be reconstructed at submission", version_changed: "The submitted problem version differs from the recording",
  unlinked: "No receipt is linked to this marker",
};

async function request<T>(url: string, init?: RequestInit): Promise<T> {
  const response = await fetch(url, { ...init, cache: "no-store" });
  if (response.ok) return response.json();
  const messages: Record<number, string> = {
    400: "Choose a valid replay session or sequence.",
    401: "Sign in to review replays.",
    403: "Your account needs integrity review access.",
    404: "This replay is unavailable.",
    409: "Release the current hold before changing its reason.",
  };
  throw new Error(messages[response.status] ?? "The replay service is unavailable. Try again.");
}

export default function ReplayReview() {
  const [sessions, setSessions] = useState<Session[]>([]);
  const [view, setView] = useState<{ id: string; snapshot: Snapshot } | null>(null);
  const [sequence, setSequence] = useState("");
  const [sessionInput, setSessionInput] = useState("");
  const [reason, setReason] = useState("integrity_review");
  const [message, setMessage] = useState("");
  const [busy, setBusy] = useState(true);
  const [allowed, setAllowed] = useState(false);

  async function run(action: () => Promise<void>) {
    setBusy(true);
    setMessage("");
    try {
      await action();
    } catch (error) {
      setMessage(error instanceof Error ? error.message : "Request failed.");
    } finally {
      setBusy(false);
    }
  }

  useEffect(() => {
    void run(async () => {
      setSessions(await request<Session[]>(API));
      setAllowed(true);
    });
  }, []);

  function load(id: string, seq?: number) {
    void run(async () => {
      const snapshot = await request<Snapshot>(API + "/" + encodeURIComponent(id) + (seq === undefined ? "" : "?seq=" + seq));
      setView({ id, snapshot });
      setSequence(String(snapshot.seq));
    });
  }

  function openSession(event: FormEvent) {
    event.preventDefault();
    load(sessionInput.trim());
  }

  function changeHold() {
    if (!view) return;
    const { id, snapshot } = view;
    void run(async () => {
      const profile = await request<{ csrf: string }>("/api/v1/me");
      const { hold } = await request<{ hold: string }>(API + "/" + id + "/hold", {
        method: "POST",
        headers: { "Content-Type": "application/json", "X-CSRF-Token": profile.csrf },
        body: JSON.stringify(snapshot.hold ? { action: "release" } : { action: "place", reason }),
      });
      setView({ id, snapshot: { ...snapshot, hold } });
      setSessions(items => items.map(item => item.id === id ? { ...item, hold } : item));
      setMessage(hold ? "Evidence hold placed." : "Evidence hold released.");
    });
  }

  const snapshot = view?.snapshot;
  const first = snapshot?.timeline[0];
  const selected = snapshot?.timeline.find(entry => entry.seq <= snapshot.seq && snapshot.seq <= (entry.end_seq ?? entry.seq));
  const changedSource = selected?.model && snapshot ? snapshot.models[selected.model] : undefined;

  return <main>
    <p><a href="/">Account</a></p>
    <h1>Replay review</h1>
    <p role="status">{message || (busy ? "Loading…" : "")}</p>
    {allowed && <section aria-label="Replay sessions">
      <form onSubmit={openSession}>
        <label>Session ID <input required value={sessionInput} onChange={event => setSessionInput(event.target.value)} /></label>{" "}
        <button disabled={busy}>Open session</button>
      </form>
      <h2>Sessions</h2>
      {sessions.length === 0 ? <p>No recordings on this page.</p> : <ul>
        {sessions.map(item => <li key={item.id}>
          <button disabled={busy} onClick={() => load(item.id)}>{item.id}</button>{" "}
          <time dateTime={item.started_at}>{new Date(item.started_at).toLocaleString()}</time>
          {item.hold && " · Held"} <small>Target {item.target_id}</small>
        </li>)}
      </ul>}
      <button disabled={busy} onClick={() => void run(async () => setSessions(await request<Session[]>(API)))}>Newest sessions</button>{" "}
      <button disabled={busy || sessions.length < 50} onClick={() => void run(async () => setSessions(await request<Session[]>(API + "?before=" + sessions.at(-1)?.id)))}>Older sessions</button>
    </section>}
    {view && snapshot && <section aria-label="Recording">
      <h2>Recording</h2>
      <p><code>{view.id}</code></p>
      <p>{snapshot.hold ? "Held for " + holdReasons[snapshot.hold as keyof typeof holdReasons] : "No evidence hold"}</p>
      {!snapshot.hold && <label>Hold reason{" "}
        <select value={reason} onChange={event => setReason(event.target.value)}>
          {Object.entries(holdReasons).map(([value, label]) => <option key={value} value={value}>{label}</option>)}
        </select>
      </label>}{" "}
      <button disabled={busy} onClick={changeHold}>{snapshot.hold ? "Release evidence hold" : "Place evidence hold"}</button>

      <h3>Timeline</h3>
      <form onSubmit={event => { event.preventDefault(); load(view.id, Number(sequence)); }}>
        <label>Sequence <input required type="number" min={0} max={snapshot.last_seq} value={sequence} onChange={event => setSequence(event.target.value)} /></label>{" "}
        <button disabled={busy}>Seek</button>{" "}
        <button type="button" disabled={busy} onClick={() => load(view.id)}>Latest</button>
      </form>
      <p>Sequence {snapshot.seq} of {snapshot.last_seq}{snapshot.incomplete && " · Recording has gaps"}</p>
      <button disabled={busy || !first} onClick={() => first && load(view.id, first.seq - 1)}>Earlier events</button>{" "}
      <button disabled={busy || snapshot.seq >= snapshot.last_seq} onClick={() => load(view.id, Math.min(snapshot.last_seq, Math.max(snapshot.seq + 1, (selected?.end_seq ?? 0) + 1)))}>Next event</button>
      <ol style={{ maxHeight: "18rem", overflow: "auto" }}>
        {snapshot.timeline.map(entry => <li key={entry.seq}>
          <button aria-current={entry === selected ? "step" : undefined} disabled={busy} onClick={() => load(view.id, entry.seq)}>
            {entry.seq}{entry.end_seq && entry.end_seq !== entry.seq ? "–" + entry.end_seq : ""} · {labels[entry.kind]}
          </button>{" "}
          {entry.kind !== "missing" && <small>{entry.elapsed_ms / 1000}s</small>}
          {entry.model && " · " + entry.model}
          {entry.incomplete && entry.kind !== "missing" && entry.kind !== "gap" && " · Source unavailable"}
        </li>)}
      </ol>

      {snapshot.submission && <section aria-label="Submission comparison">
        <h3>Submission</h3>
        <p>{submissionResults[snapshot.submission.status]}</p>
        {snapshot.submission.receipt_id && <p>Receipt <code>{snapshot.submission.receipt_id}</code></p>}
        {snapshot.submission.source_sha256 && <p>Reconstructed SHA-256 <code style={{ overflowWrap: "anywhere" }}>{snapshot.submission.source_sha256}</code></p>}
      </section>}

      {snapshot.previous_source !== undefined && changedSource !== undefined &&
        <SourceDiff before={snapshot.previous_source} after={changedSource} />}
      <h3>Reconstructed source</h3>
      {Object.entries(snapshot.models).length === 0 && <p>No source available at this sequence.</p>}
      {Object.entries(snapshot.models).map(([model, source]) => <details key={model} open>
        <summary>{model}</summary>
        <pre style={{ overflow: "auto", maxHeight: "28rem" }}>{source}</pre>
      </details>)}
    </section>}
  </main>;
}
