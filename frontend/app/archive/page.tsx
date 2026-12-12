"use client";

import { useMonth, useReport } from "../use-report";

type Entry = { target_id: string; kind: string; local_date: string; position: number; title: string };
export default function Archive() {
  const [month, setMonth] = useMonth();
  const report = useReport<Entry[]>(month ? "archive?month=" + month : "");
  return (
    <main>
      <a href="/">Student account</a>
      <h1>Event archive</h1>
      <label>
        Event month (IST) <input type="month" value={month} onChange={(e) => setMonth(e.target.value)} />
      </label>
      {report?.data ? (
        report.data.length ? (
          <ul>
            {report.data.map((e) => (
              <li key={e.target_id}>
                {e.local_date} ·{e.kind === "daily" ? " Daily problem" : " Contest problem " + e.position} ·{" "}
                <a href={"/archive/" + e.target_id}>{e.title}</a>
              </li>
            ))}
          </ul>
        ) : (
          <p>No archived problems this month.</p>
        )
      ) : (
        <p role="status">{report?.error ?? (month ? "Loading archive…" : "Choose a month.")}</p>
      )}
    </main>
  );
}
