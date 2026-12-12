"use client";

import styles from "../standings/standings.module.css";
import { useMonth, istTime, useReport } from "../use-report";

type Attempt = {
  id: string;
  title: string;
  received_at: string;
  language: string;
  state: string;
  mode: string;
};
type History = { points: number; current_streak: number; best_streak: number; attempts: Attempt[] };
type Winner = { month: string; division: string; version: number; points: number; competitor: number };

export default function Profile() {
  const [month, setMonth] = useMonth();
  const history = useReport<History>(month ? "me/history?month=" + month : "");
  const winners = useReport<Winner[]>("winners");
  const h = history?.data;
  return (
    <main>
      <a href="/">Student account</a>
      <h1>My competition history</h1>
      <label>
        Month (IST) <input type="month" value={month} onChange={(e) => setMonth(e.target.value)} />
      </label>
      {h ? (
        <>
          <p>{h.points} ranked points this month</p>
          <p>
            Ranked solve streak · {h.current_streak} {h.current_streak === 1 ? "day" : "days"} current ·{" "}
            {h.best_streak} {h.best_streak === 1 ? "day" : "days"} longest
          </p>
          <h2>Submissions</h2>
          {h.attempts.length ? (
            <div className={styles.scroll} role="region" aria-label="Submission history" tabIndex={0}>
              <table>
                <thead>
                  <tr>
                    {["Problem", "Received", "Mode", "Language", "Verdict"].map((t) => (
                      <th key={t}>{t}</th>
                    ))}
                  </tr>
                </thead>
                <tbody>
                  {h.attempts.map((a) => (
                    <tr key={a.id}>
                      <td>{a.title}</td>
                      <td>{istTime(a.received_at)}</td>
                      <td>{a.mode}</td>
                      <td>{a.language}</td>
                      <td>{a.state}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          ) : (
            <p>No submissions this month.</p>
          )}
        </>
      ) : (
        <p role="status">{history?.error ?? (month ? "Loading history…" : "Choose a month.")}</p>
      )}
      <h2>Monthly championship winners</h2>
      {winners?.data ? (
        winners.data.length ? (
          <ul>
            {winners.data.map((w) => (
              <li key={w.month + w.division + w.competitor}>
                {w.month.slice(0, 7)} · {w.division} · Competitor {w.competitor} · {w.points} points ·
                snapshot {w.version}
              </li>
            ))}
          </ul>
        ) : (
          <p>No winners published for your division yet.</p>
        )
      ) : (
        <p role="status">{winners?.error ?? "Loading winners…"}</p>
      )}
    </main>
  );
}
