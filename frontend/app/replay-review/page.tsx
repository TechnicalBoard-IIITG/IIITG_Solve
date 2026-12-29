"use client";

import { useEffect, useState, type FormEvent } from "react";
import SourceDiff from "./source-diff";
import PortalShell, { TerminalPanel } from "../portal-shell";
import { errorText, istTime } from "../use-report";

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
      setMessage(errorText(error, "Request failed."));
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

  return (
    <PortalShell
      path="~/staff/replay-review"
      title="Replay review"
      aside={
        <>
          <TerminalPanel title="staff.links">
            <ul className="rules-list">
              <li><a className="link-cell" href="/integrity">Integrity cases</a></li>
              <li><a className="link-cell" href="/operations-health">Operational health</a></li>
              <li><a className="link-cell" href="/">Overview</a></li>
            </ul>
          </TerminalPanel>
          <TerminalPanel title="review.notes">
            <ul className="rules-list">
              <li>Access to replay recordings is logged for audit.</li>
              <li>Evidence holds prevent expiry purges until released.</li>
              <li>Missing sequences and gaps are marked explicitly.</li>
            </ul>
          </TerminalPanel>
        </>
      }
    >
      <TerminalPanel title="replay.sessions" tag={allowed ? String(sessions.length).padStart(2, "0") : undefined}>
        <div className="panel-body">
          <p role="status">{message || (busy ? "Loading…" : "")}</p>
          {allowed && (
            <section aria-label="Replay sessions" style={{ display: "grid", gap: "16px" }}>
              <form onSubmit={openSession}>
                <label>Session ID <input required value={sessionInput} onChange={event => setSessionInput(event.target.value)} /></label>
                <button disabled={busy}>Open session</button>
              </form>
              <h2 style={{ margin: 0 }}>Sessions</h2>
              {sessions.length === 0 ? (
                <p className="stats-note">No recordings on this page.</p>
              ) : (
                <ul className="rules-list" style={{ padding: 0 }}>
                  {sessions.map(item => (
                    <li key={item.id} style={{ display: "flex", flexWrap: "wrap", alignItems: "center", gap: "10px" }}>
                      <button type="button" disabled={busy} onClick={() => load(item.id)}>{item.id}</button>
                      <time dateTime={item.started_at}>{istTime(item.started_at)}</time>
                      {item.hold && <span className="verdict-accent">· Held</span>}
                      <small style={{ color: "var(--muted)" }}>Target {item.target_id}</small>
                    </li>
                  ))}
                </ul>
              )}
              <div style={{ display: "flex", flexWrap: "wrap", gap: "10px" }}>
                <button type="button" disabled={busy} onClick={() => void run(async () => setSessions(await request<Session[]>(API)))}>Newest sessions</button>
                <button type="button" disabled={busy || sessions.length < 50} onClick={() => void run(async () => setSessions(await request<Session[]>(API + "?before=" + sessions.at(-1)?.id)))}>Older sessions</button>
              </div>
            </section>
          )}
        </div>
      </TerminalPanel>
      {view && snapshot && (
        <TerminalPanel title="replay.recording" tag={view.id.slice(0, 8)}>
          <div className="panel-body">
            <section aria-label="Recording" style={{ display: "grid", gap: "16px" }}>
              <p style={{ margin: 0 }}><code>{view.id}</code></p>
              <p style={{ margin: 0 }}>{snapshot.hold ? "Held for " + holdReasons[snapshot.hold as keyof typeof holdReasons] : "No evidence hold"}</p>
              <div style={{ display: "flex", flexWrap: "wrap", alignItems: "end", gap: "12px" }}>
                {!snapshot.hold && (
                  <label>Hold reason
                    <select value={reason} onChange={event => setReason(event.target.value)}>
                      {Object.entries(holdReasons).map(([value, label]) => <option key={value} value={value}>{label}</option>)}
                    </select>
                  </label>
                )}
                <button type="button" disabled={busy} onClick={changeHold}>{snapshot.hold ? "Release evidence hold" : "Place evidence hold"}</button>
              </div>

              <h3 style={{ margin: "8px 0 0" }}>Timeline</h3>
              <form onSubmit={event => { event.preventDefault(); load(view.id, Number(sequence)); }}>
                <label>Sequence <input required type="number" min={0} max={snapshot.last_seq} value={sequence} onChange={event => setSequence(event.target.value)} /></label>
                <div style={{ display: "flex", flexWrap: "wrap", gap: "10px" }}>
                  <button disabled={busy}>Seek</button>
                  <button type="button" disabled={busy} onClick={() => load(view.id)}>Latest</button>
                </div>
              </form>
              <p className="stats-note">Sequence {snapshot.seq} of {snapshot.last_seq}{snapshot.incomplete && " · Recording has gaps"}</p>
              <div style={{ display: "flex", flexWrap: "wrap", gap: "10px" }}>
                <button type="button" disabled={busy || !first} onClick={() => first && load(view.id, first.seq - 1)}>Earlier events</button>
                <button type="button" disabled={busy || snapshot.seq >= snapshot.last_seq} onClick={() => load(view.id, Math.min(snapshot.last_seq, Math.max(snapshot.seq + 1, (selected?.end_seq ?? 0) + 1)))}>Next event</button>
              </div>
              <ol style={{ maxHeight: "18rem", overflow: "auto", margin: 0, paddingLeft: "20px", display: "grid", gap: "8px" }}>
                {snapshot.timeline.map(entry => (
                  <li key={entry.seq}>
                    <button type="button" aria-current={entry === selected ? "step" : undefined} disabled={busy} onClick={() => load(view.id, entry.seq)}>
                      {entry.seq}{entry.end_seq && entry.end_seq !== entry.seq ? "–" + entry.end_seq : ""} · {labels[entry.kind]}
                    </button>{" "}
                    {entry.kind !== "missing" && <small style={{ color: "var(--muted)" }}>{entry.elapsed_ms / 1000}s</small>}
                    {entry.model && " · " + entry.model}
                    {entry.incomplete && entry.kind !== "missing" && entry.kind !== "gap" && " · Source unavailable"}
                  </li>
                ))}
              </ol>

              {snapshot.submission && (
                <section aria-label="Submission comparison" style={{ paddingTop: "12px", borderTop: "1px solid var(--line)" }}>
                  <h3>Submission</h3>
                  <p>{submissionResults[snapshot.submission.status]}</p>
                  {snapshot.submission.receipt_id && <p>Receipt <code>{snapshot.submission.receipt_id}</code></p>}
                  {snapshot.submission.source_sha256 && <p>Reconstructed SHA-256 <code style={{ overflowWrap: "anywhere" }}>{snapshot.submission.source_sha256}</code></p>}
                </section>
              )}

              {snapshot.previous_source !== undefined && changedSource !== undefined &&
                <SourceDiff before={snapshot.previous_source} after={changedSource} />}
              <h3>Reconstructed source</h3>
              {Object.entries(snapshot.models).length === 0 && <p className="stats-note">No source available at this sequence.</p>}
              {Object.entries(snapshot.models).map(([model, source]) => (
                <details key={model} open>
                  <summary>{model}</summary>
                  <pre style={{ overflow: "auto", maxHeight: "28rem" }}>{source}</pre>
                </details>
              ))}
            </section>
          </div>
        </TerminalPanel>
      )}
    </PortalShell>
  );
}
