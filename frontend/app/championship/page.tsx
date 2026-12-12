"use client";

import { useEffect, useState, type FormEvent } from "react";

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
      setAction((closed_beta ? closureActions : allActions).find(([, , permission]) => grants.includes(permission))?.[0] ?? "");
    }
    void init().catch(error => setMessage(error.message));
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
      setMessage(error instanceof Error ? error.message : "Request failed.");
    } finally { setBusy(false); }
  }

  return <main><a href="/">Account</a><h1>Championship closure</h1>
    {action && <form onSubmit={submit}>
      <p><label>Action <select value={action} onChange={e => {setAction(e.target.value); setResult("");}}>
        {actions.filter(([, , permission]) => permissions.includes(permission)).map(([key,label]) => <option key={key} value={key}>{label}</option>)}
      </select></label></p>
      <p><label>Championship month <input name="month" type="month" required /></label>{" "}
        <label>Division <select name="division"><option>junior</option><option>senior</option></select></label></p>
      {action !== "check" && <p><label>Snapshot version <input key={action} name="version" type="number" required min={["snapshots","freeze"].includes(action)?0:1} defaultValue={["snapshots","freeze"].includes(action)?0:1}/></label></p>}
      {action === "freeze" && <p>Enter the current version, or zero for the first snapshot.</p>}
      {["verify","approve","record"].includes(action) && <p><label>Recipient ID <input name="recipient" required /></label></p>}
      {action === "verify" && <p><label>Supervised check findings <textarea name="note" maxLength={500} required /></label></p>}
      {action === "record" && <p><label>External rehearsal reference <input name="reference" maxLength={100} required /></label></p>}
      <button disabled={busy}>{busy ? "Processing…" : actions.find(([key])=>key===action)?.[1]}</button>
    </form>}
    <p role="status">{message}</p>{result && <pre aria-label="Result" style={{overflow:"auto"}}>{result}</pre>}
  </main>;
}
