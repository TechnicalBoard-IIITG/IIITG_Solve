"use client";

import PortalShell, { TerminalPanel } from "../portal-shell";
import styles from "../standings/standings.module.css";
import { useMonth, useReport } from "../use-report";

type Entry = {
  target_id: string;
  kind: string;
  local_date: string;
  position: number;
  title: string;
};

export default function Archive() {
  const [month, setMonth] = useMonth();
  const report = useReport<Entry[]>(month ? "archive?month=" + month : "");

  const aside = (
    <>
      <TerminalPanel title="practice.info">
        <ul className="rules-list">
          <li>Read editorials after close.</li>
          <li>Practice does not affect rank.</li>
        </ul>
      </TerminalPanel>
      <TerminalPanel title="filter">
        <div className="panel-body">
          <label>
            Month (IST)
            <input
              className="panel-input"
              type="month"
              value={month}
              onChange={(e) => setMonth(e.target.value)}
            />
          </label>
        </div>
      </TerminalPanel>
    </>
  );

  return (
    <PortalShell path="~/archive" title="Event archive" aside={aside}>
      <TerminalPanel title="archive.closed">
        {report?.data ? (
          report.data.length ? (
            <div
              className={styles.scroll}
              role="region"
              aria-label="Closed archive problems"
              tabIndex={0}
            >
              <table className="panel-table">
                <thead>
                  <tr>
                    <th scope="col">Problem</th>
                    <th scope="col">Event</th>
                    <th scope="col">Closed</th>
                  </tr>
                </thead>
                <tbody>
                  {report.data.map((e) => (
                    <tr key={e.target_id}>
                      <td>
                        <a className="link-cell" href={"/archive/" + e.target_id}>
                          {e.title}
                        </a>
                      </td>
                      <td>
                        {e.kind === "daily" ? "Daily" : `Sunday · ${e.position}`}
                      </td>
                      <td>{e.local_date}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          ) : (
            <div className="panel-body">
              <p className="stats-note">No archived problems this month.</p>
            </div>
          )
        ) : (
          <div className="panel-body">
            <p role="status" className="stats-note">
              {report?.error ?? (month ? "Loading archive…" : "Choose a month.")}
            </p>
          </div>
        )}
      </TerminalPanel>
    </PortalShell>
  );
}
