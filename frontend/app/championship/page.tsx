"use client";

import { useEffect, useState, type FormEvent } from "react";
import PortalShell, { TerminalPanel } from "../portal-shell";
import { errorText } from "../use-report";

const closureActions = [
  ["check", "Check closure blockers", "event.manage"],
  ["freeze", "Freeze standings", "event.manage"],
  ["snapshots", "Read standings snapshots", "event.manage"],
];
const allActions = [
  ...closureActions,
  ["allocations", "Review rehearsal allocations", "prize.approve"],
  ["verify", "Verify a supervised finalist check", "integrity.review"],
  ["approve", "Approve rehearsal allocation", "prize.approve"],
  ["record", "Record external rehearsal reference", "prize.approve"],
];

export default function Championship() {
  const [beta,setBeta] = useState(true);
  const actions = beta ? closureActions : allActions;
  const [permissions, setPermissions] = useState<string[]>([]);
  const [csrf, setCsrf] = useState("");
  const [action, setAction] = useState("");
  const [busy, setBusy] = useState(false);
  const [message, setMessage] = useState("");
  const [result, setResult] = useState("");
  useEffect(() => {
    async function init() {
      const [access, profile] = await Promise.all(["me/access", "me"].map(path => fetch("/api/v1/" + path, {cache:"no-store"})));
      if (!access.ok || !profile.ok) throw Error("Sign in with an authorised staff account.");
      const { permissions: grants, closed_beta } = await access.json();
      setBeta(closed_beta);
      setPermissions(grants);
      setCsrf((await profile.json()).csrf);
      const first = (closed_beta ? closureActions : allActions).find(([, , permission]) => grants.includes(permission));
      if (!first) throw Error("This account has no championship permissions.");
      setAction(first[0]);
    }
    void init().catch(error => setMessage(errorText(error)));
  }, []);

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const data = Object.fromEntries(new FormData(event.currentTarget));
    setBusy(true);
    setMessage("");
    setResult("");
    try {
      const response = await fetch("/api/v1/admin/championship/" + action, {
        method:"POST", headers:{"Content-Type":"application/json","X-CSRF-Token":csrf},
        body: JSON.stringify({...data, version:Number(data.version ?? 0)}),
      });
      if (!response.ok) throw Error(response.status === 409 ? "Action blocked. Check closure blockers, snapshot version and permissions." : "Request failed (" + response.status + ").");
      setResult(JSON.stringify(await response.json(), null, 2));
    } catch (error) {
      setMessage(errorText(error, "Request failed."));
    } finally { setBusy(false); }
  }

  return (
    <PortalShell
      path="~/staff/championship"
      title="Championship closure"
      aside={
        <>
          <TerminalPanel title="closure.mode">
            <ul className="rules-list">
              <li>{beta ? "Closed beta mode: prize approvals and payouts are disabled." : "Full rehearsal mode enabled."}</li>
              <li>Unresolved events, pending evaluations and open appeals block closure or payout.</li>
              <li>Earlier snapshots remain immutable after corrections.</li>
            </ul>
          </TerminalPanel>
          <TerminalPanel title="staff.links">
            <ul className="rules-list">
              <li><a className="link-cell" href="/event-operations">Event operations</a></li>
              <li><a className="link-cell" href="/operations-health">Operational health</a></li>
              <li><a className="link-cell" href="/">Overview</a></li>
            </ul>
          </TerminalPanel>
        </>
      }
    >
      <TerminalPanel title="closure.actions">
        <div className="panel-body">
          {action ? (
            <form onSubmit={submit}>
              <label>Action <select value={action} onChange={e => { setAction(e.target.value); setResult(""); }}>
                {actions.filter(([, , permission]) => permissions.includes(permission)).map(([key, label]) => <option key={key} value={key}>{label}</option>)}
              </select></label>
              <label>Championship month <input name="month" type="month" required /></label>
              <label>Division <select name="division"><option>junior</option><option>senior</option></select></label>
              {action !== "check" && <label>Snapshot version <input key={action} name="version" type="number" required min={["snapshots", "freeze"].includes(action) ? 0 : 1} defaultValue={["snapshots", "freeze"].includes(action) ? 0 : 1} /></label>}
              {action === "freeze" && <p className="stats-note">Enter the current version, or zero for the first snapshot.</p>}
              {["verify", "approve", "record"].includes(action) && <label>Recipient ID <input name="recipient" required /></label>}
              {action === "verify" && <label>Supervised check findings <textarea name="note" maxLength={500} required /></label>}
              {action === "record" && <label>External rehearsal reference <input name="reference" maxLength={100} required /></label>}
              <button disabled={busy}>{busy ? "Processing…" : actions.find(([key]) => key === action)?.[1]}</button>
            </form>
          ) : (
            <p className="stats-note">{message ? "Authorised staff access is required." : "Checking permissions…"}</p>
          )}
          <p role="status">{message}</p>
        </div>
      </TerminalPanel>
      {result && (
        <TerminalPanel title="response.json">
          <div className="panel-body">
            <pre aria-label="Result" style={{ overflow: "auto", margin: 0 }}>{result}</pre>
          </div>
        </TerminalPanel>
      )}
    </PortalShell>
  );
}
