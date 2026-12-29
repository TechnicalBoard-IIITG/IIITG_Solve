"use client";

import { useEffect, useState } from "react";
import PortalShell, { TerminalPanel } from "../portal-shell";
import { errorText } from "../use-report";

type Case = {
  id: string;
  submission_id: string;
  reason: string;
  state: string;
  history: { kind: string; note: string }[];
};

const staffActions: Record<string, string[]> = {
  appealed: ["uphold", "overturn"],
  review: ["evidence", "finalist_check", "notify"],
  notified: ["evidence", "finalist_check", "clear"],
  responded: ["evidence", "finalist_check", "clear", "propose_disqualification"],
  awaiting_approval: ["approve_disqualification", "decline_disqualification"],
};

const studentActions: Record<string, string[]> = {
  notified: ["respond"],
  disqualified: ["appeal"],
};

export default function Integrity() {
  const [staff, setStaff] = useState(false);
  const [csrf, setCsrf] = useState("");
  const [cases, setCases] = useState<Case[]>([]);
  const [personal, setPersonal] = useState<Case[]>([]);
  const [evidence, setEvidence] = useState<{
    id: string;
    source: string;
    session_id: string;
  } | null>(null);
  const [loaded, setLoaded] = useState(false);
  const [message, setMessage] = useState("");
  const [busy, setBusy] = useState(true);

  async function request(path: string, body?: unknown) {
    const res = await fetch("/api/v1/" + path, {
      cache: "no-store",
      method: body ? "POST" : "GET",
      headers: { "Content-Type": "application/json", "X-CSRF-Token": csrf },
      body: body ? JSON.stringify(body) : undefined,
    });
    if (!res.ok) throw Error(
        res.status === 401
          ? "Sign in to view integrity notices."
          : res.status === 409
            ? "The case has changed. Reload and check its current state."
            : "The request could not be completed. Check the details and try again.",
      );
    return res.json();
  }

  async function refresh(reviewer: boolean) {
    setPersonal(await request("integrity"));
    if (reviewer) setCases(await request("admin/integrity"));
    setLoaded(true);
  }

  useEffect(() => {
    (async () => {
      const me = await request("me");
      setCsrf(me.csrf);
      const access = await request("me/access");
      const reviewer = access.permissions.includes("integrity.review");
      setStaff(reviewer);
      await refresh(reviewer);
    })()
      .catch((e) => setMessage(errorText(e)))
      .finally(() => setBusy(false));
  }, []);

  async function save(path: string, body: unknown, compare = false) {
    setBusy(true);
    setMessage("");
    try {
      const result = await request(path, body);
      await refresh(staff);
      if (compare)
        setMessage(
          "Shared five-token sequences: " +
            result.shared +
            " (first submission: " +
            result.left +
            ", second: " +
            result.right +
            ").",
        );
    } catch (e) {
      setMessage(errorText(e, "Request failed."));
    } finally {
      setBusy(false);
    }
  }

  function display(item: Case, reviewer: boolean) {
    const actions = (reviewer ? staffActions : studentActions)[item.state] ?? [];
    return (
      <TerminalPanel key={item.id} title={`case.${item.id.slice(0, 8)}`}>
        <div className="panel-body">
          <p className="status-kicker">{item.state.replace(/_/g, " ")}</p>
          <h2>{item.reason}</h2>
          <p className="mono" style={{ color: "var(--muted)", fontSize: "0.875rem" }}>
            Receipt {item.submission_id}
          </p>
          {item.history.length > 0 && (
            <ol>
              {item.history.map((entry, i) => (
                <li key={i}>
                  {entry.kind} · {entry.note}
                </li>
              ))}
            </ol>
          )}
          {reviewer && actions.includes("finalist_check") && (
            <p className="stats-note">
              For a supervised finalist check, record the task, explanation of
              the algorithm, handling of edge cases, accommodations offered and
              outcome.
            </p>
          )}
          {actions.length > 0 && (
            <form
              onSubmit={(e) => {
                e.preventDefault();
                const data = new FormData(e.currentTarget);
                void save(
                  "integrity/" + item.id + "/actions",
                  Object.fromEntries(data),
                );
              }}
            >
              <label>
                Action{" "}
                <select name="action" className="panel-input">
                  {actions.map((action) => (
                    <option key={action} value={action}>{action.replace(/_/g, " ")}</option>
                  ))}
                </select>
              </label>
              <label>
                {reviewer ? "Statement" : "Your response"}{" "}
                <textarea
                  name="note"
                  required
                  maxLength={500}
                  placeholder={reviewer ? "Record review note or decision" : "Add context for the reviewer"}
                  className="panel-input"
                />
              </label>
              <button disabled={busy}>{reviewer ? "Record action" : "Send response →"}</button>
            </form>
          )}
          {reviewer && (
            <button
              disabled={busy}
              onClick={async () => {
                try {
                  setEvidence({
                    id: item.id,
                    ...(await request("admin/integrity/" + item.id + "/evidence")),
                  });
                } catch (e) {
                  setMessage(errorText(e, "Request failed."));
                }
              }}
            >
              Read submitted source
            </button>
          )}
          {evidence?.id === item.id && (
            <details open>
              <summary>Submitted source</summary>
              <pre>{evidence.source}</pre>
              {evidence.session_id && (
                <p>
                  <a href="/replay-review">Review replay or place a hold</a> ·{" "}
                  {evidence.session_id}
                </p>
              )}
            </details>
          )}
          {reviewer && (
            <form
              onSubmit={(e) => {
                e.preventDefault();
                void save(
                  "admin/integrity/" + item.id + "/compare",
                  Object.fromEntries(new FormData(e.currentTarget)),
                  true,
                );
              }}
            >
              <label>
                Comparison receipt{" "}
                <input name="submission_id" required className="panel-input" />
              </label>
              <button disabled={busy}>Compare sources</button>
            </form>
          )}
        </div>
      </TerminalPanel>
    );
  }

  const aside = (
    <TerminalPanel title="privacy.info">
      <ul className="rules-list">
        <li>Visible to you and authorized staff.</li>
        <li>Appeals are reviewed independently.</li>
      </ul>
    </TerminalPanel>
  );

  return (
    <PortalShell path="~/integrity" title="Integrity cases" aside={aside}>
      {(message || (busy && !loaded)) && <p role="status">{message || "Loading notices…"}</p>}
      {personal.map((c) => display(c, false))}
      {loaded && !personal.length && (
        <TerminalPanel title="cases.notices">
          <div className="panel-body">
            <p className="stats-note">No notices.</p>
          </div>
        </TerminalPanel>
      )}
      {staff && (
        <>
          <TerminalPanel title="reviewer.queue">
            <div className="panel-body">
              <form
                onSubmit={(e) => {
                  e.preventDefault();
                  void save(
                    "admin/integrity",
                    Object.fromEntries(new FormData(e.currentTarget)),
                  );
                }}
              >
                <label>
                  Submission receipt{" "}
                  <input name="submission_id" required className="panel-input" />
                </label>
                <label>
                  Reason for review{" "}
                  <textarea
                    name="Reason"
                    required
                    maxLength={500}
                    className="panel-input"
                  />
                </label>
                <button disabled={busy}>Open case</button>
              </form>
            </div>
          </TerminalPanel>
          {cases.map((c) => display(c, true))}
        </>
      )}
    </PortalShell>
  );
}
