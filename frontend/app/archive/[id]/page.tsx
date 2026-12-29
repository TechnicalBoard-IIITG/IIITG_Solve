"use client";

import { use, useEffect, useRef, useState, type FormEvent } from "react";
import styles from "../../daily/[id]/workspace.module.css";
import Markdown from "react-markdown";
import { errorText, useReport } from "../../use-report";
import { verdictLabel } from "../../verdicts";
import { TerminalPanel } from "../../portal-shell";

type Problem = {
  event_id: string;
  title: string;
  statement: string;
  constraints: string;
  editorial: string;
  limits: { time_ms: number; memory_mib: number };
  examples: { input: string; expected: string }[];
  starters: Record<string, string>;
};
type Receipt = { id: string; state: string };

function Practice({ problem }: { problem: Problem }) {
  const [language, setLanguage] = useState("python");
  const [sources, setSources] = useState(problem.starters);
  const [receipt, setReceipt] = useState<Receipt>();
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const request = useRef({ body: "", key: "" });
  const token = useReport<{ csrf: string }>("me");
  const pending = receipt?.state === "queued" ? "practice/" + receipt.id : "";
  const status = useReport<Receipt>(pending, 3000);
  // Stop polling as soon as this receipt has a terminal verdict.
  useEffect(() => {
    if (status?.data && status.data.state !== "queued") setReceipt(status.data);
  }, [status]);
  async function submit(e: FormEvent) {
    e.preventDefault();
    if (!token?.data || busy) return;
    setBusy(true);
    setError("");
    const body = JSON.stringify({ event_id: problem.event_id, language, source: sources[language] });
    if (request.current.body !== body) request.current = { body, key: crypto.randomUUID() };
    try {
      const response = await fetch("/api/v1/practice", {
        method: "POST",
        headers: {
          "Content-Type": "application/json",
          "X-CSRF-Token": token.data.csrf,
          "Idempotency-Key": request.current.key,
        },
        body,
      });
      if (!response.ok)
        throw Error(
          response.status === 404
            ? "This problem is no longer available for practice."
            : "Submission failed. Try again.",
        );
      setReceipt(await response.json());
      request.current = { body: "", key: "" };
    } catch (e) {
      setError(errorText(e, "Submission failed."));
    } finally {
      setBusy(false);
    }
  }
  return (
    <>
      <p className="page-kicker">~/archive/{problem.event_id.slice(0, 8)}</p>
      <h1 className="page-title">{problem.title}</h1>
      <div className={`${styles.columns} ${styles.practice}`}>
        <TerminalPanel title="problem.statement">
          <div className="panel-body">
            <Markdown>{problem.statement}</Markdown>
            <h2>Constraints</h2>
            <Markdown>{problem.constraints}</Markdown>
            <p className="stats-note">
              {problem.limits.time_ms} ms · {problem.limits.memory_mib} MiB
            </p>
            {problem.examples.map((x, i) => (
              <section key={i}>
                <h3>Example {i + 1}</h3>Input<pre>{x.input}</pre>Expected output<pre>{x.expected}</pre>
              </section>
            ))}
            <details>
              <summary>Editorial</summary>
              <Markdown>{problem.editorial}</Markdown>
            </details>
          </div>
        </TerminalPanel>
        <TerminalPanel title="practice.submit" tag="0 pts">
          <div className="panel-body">
            <p className="stats-note">Practice submissions run against the problem’s tests and earn zero ranked points.</p>
            <form onSubmit={submit}>
              <label>
                Language
                <select value={language} onChange={(e) => setLanguage(e.target.value)}>
                  <option value="python">Python</option>
                  <option value="cpp">C++</option>
                </select>
              </label>
              <label style={{ width: "100%" }}>
                Solution
                <textarea
                  rows={15}
                  spellCheck={false}
                  required
                  value={sources[language]}
                  onChange={(e) => setSources({ ...sources, [language]: e.target.value })}
                />
              </label>
              <button disabled={busy || !token?.data}>Submit for practice</button>
            </form>
            <p role="status">
              {error || token?.error || status?.error || (receipt ? "Practice verdict: " + verdictLabel(receipt.state) : "")}
            </p>
          </div>
        </TerminalPanel>
      </div>
    </>
  );
}

export default function ArchiveProblem({ params }: { params: Promise<{ id: string }> }) {
  const { id } = use(params);
  const report = useReport<Problem>("archive/" + id);
  return (
    <main className="page-shell">
      <title>{(report?.data?.title ?? "Archive problem") + " | IIITGSolve"}</title>
      <p style={{ margin: "0 0 12px" }}><a className="link-cell" href="/archive">‹ Event archive</a></p>
      {report?.data ? (
        <Practice key={id} problem={report.data} />
      ) : (
        <TerminalPanel title="archive.problem">
          <div className="panel-body">
            <p role="status">{report?.error ?? "Loading problem…"}</p>
          </div>
        </TerminalPanel>
      )}
      <footer className="dashboard-footer">
        <span>IIIT Guwahati / IST</span>
      </footer>
    </main>
  );
}
