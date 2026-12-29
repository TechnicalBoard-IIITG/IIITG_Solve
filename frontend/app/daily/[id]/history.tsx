import { currentMonth, istTime, previousMonth, useReport } from "../../use-report";
import { verdictClass, verdictLabel } from "../../verdicts";
import styles from "./workspace.module.css";

type Attempt = { id: string; target_id: string; received_at: string; language: string; state: string; mode: string };

export default function History({ event }: { event: string }) {
  const month = currentMonth();
  const report = useReport<{ attempts: Attempt[] }>("me/history?month=" + month, 5000);
  // An extended event can cross into a new month.
  const earlier = useReport<{ attempts: Attempt[] }>("me/history?month=" + previousMonth(month), 5000);
  if (!report?.data || !earlier?.data) return <p role="status">{report?.error ?? earlier?.error ?? "Loading submissions…"}</p>;
  const attempts = [...report.data.attempts, ...earlier.data.attempts].filter(a => a.mode === "ranked" && a.target_id === event);
  if (!attempts.length) return <p>No submissions for this problem yet.</p>;
  return <ul className={styles.history}>{attempts.map(a => <li key={a.id}>
    <b className={verdictClass(a.state)}>{verdictLabel(a.state)}</b>
    <span>{a.language === "cpp" ? "C++" : "Python"} · {istTime(a.received_at)}</span>
    <small>Receipt {a.id}</small>
  </li>)}</ul>;
}
