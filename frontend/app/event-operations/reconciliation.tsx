import { useState } from "react";

type Report = {
  checked_at: string;
  revision: number;
  state: string;
  reconciled: boolean;
  receipts: number;
  solves: number;
  problems: number;
  queued: number;
  judge_errors: number;
  open_cases: number;
  mismatches: number;
  ledger_points: number;
  eligible_points: number;
};

export default function Reconciliation({ id }: { id: string }) {
  const [report, setReport] = useState<Report | null>(null);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  async function check() {
    setBusy(true);
    setReport(null);
    setError("");
    try {
      const response = await fetch("/api/v1/admin/events/" + id + "/reconciliation", { cache: "no-store" });
      if (!response.ok) throw new Error();
      setReport(await response.json());
    } catch {
      setError("Could not check this event. Refresh and verify coordinator access.");
    } finally {
      setBusy(false);
    }
  }
  return <section>
    <h2>Event results</h2>
    <button disabled={busy} onClick={check}>{busy ? "Checking…" : "Check event results"}</button>
    <div role="status">
      {error}
      {report && <>
        <p>{report.reconciled ? "Reconciled" : "Not reconciled"} · {report.state} · revision {report.revision} · {new Date(report.checked_at).toLocaleString("en-IN", { timeZone: "Asia/Kolkata" })} IST</p>
        <p>{report.problems} problems · {report.receipts} receipts · {report.solves} qualifying solves before review</p>
        <p>{report.queued} queued · {report.judge_errors} judge errors · {report.open_cases} open cases · {report.mismatches} ledger mismatches</p>
        <p>{report.ledger_points} ledger points · {report.eligible_points} eligible points after review</p>
        <p>Check again after any verdict or review changes. Confirm the appeal window has ended before sign-off.</p>
        <a download={"event-" + id + ".json"} href={"data:application/json;charset=utf-8," + encodeURIComponent(JSON.stringify(report, null, 2))}>Save this report</a>
      </>}
    </div>
  </section>;
}
