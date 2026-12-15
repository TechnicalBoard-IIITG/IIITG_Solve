"use client";

import PortalShell, { TerminalPanel } from "../portal-shell";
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
type History = {
  points: number;
  current_streak: number;
  best_streak: number;
  attempts: Attempt[];
};
type Winner = {
  month: string;
  division: string;
  version: number;
  points: number;
  competitor: number;
};

function verdictClass(state: string): string {
  const s = state.toLowerCase();
  if (s === "accepted") return "verdict-good";
  if (s === "queued" || s === "judging") return "verdict-accent";
  return "verdict-bad";
}

function formatLanguage(lang: string): string {
  if (lang.toLowerCase() === "cpp") return "C++";
  if (lang.toLowerCase() === "python") return "Python";
  return lang;
}

export default function Profile() {
  const [month, setMonth] = useMonth();
  const history = useReport<History>(month ? "me/history?month=" + month : "");
  const winners = useReport<Winner[]>("winners");
  const h = history?.data;

  const aside = (
    <>
      <TerminalPanel title="profile.stats">
        <div className="stats-list">
          {h ? (
            <>
              <dl style={{ margin: 0, display: "grid", gap: "18px" }}>
                <div className="stats-row">
                  <dt>Ranked points</dt>
                  <dd>{h.points}</dd>
                </div>
                <div className="stats-row">
                  <dt>Solve streak</dt>
                  <dd>
                    {h.current_streak} {h.current_streak === 1 ? "day" : "days"} (best {h.best_streak})
                  </dd>
                </div>
              </dl>
              <p className="stats-note">
                {winners?.data?.length
                  ? `${winners.data.length} championship result${winners.data.length === 1 ? "" : "s"} published.`
                  : "No frozen results this month."}
              </p>
            </>
          ) : (
            <p role="status" className="stats-note">
              {history?.error ?? (month ? "Loading stats…" : "Choose a month.")}
            </p>
          )}
        </div>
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
    <PortalShell path="~/profile" title="My competition history" aside={aside}>
      <TerminalPanel title="history.attempts">
        {h ? (
          h.attempts.length ? (
            <div
              className={styles.scroll}
              role="region"
              aria-label="Submission history"
              tabIndex={0}
            >
              <table className="panel-table">
                <thead>
                  <tr>
                    {["Problem", "Language", "Verdict", "Mode"].map((t) => (
                      <th scope="col" key={t}>
                        {t}
                      </th>
                    ))}
                  </tr>
                </thead>
                <tbody>
                  {h.attempts.map((a) => (
                    <tr key={a.id} title={istTime(a.received_at)}>
                      <td className="link-cell">{a.title}</td>
                      <td>{formatLanguage(a.language)}</td>
                      <td className={verdictClass(a.state)}>{a.state}</td>
                      <td>{a.mode}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          ) : (
            <div className="panel-body">
              <p className="stats-note">No submissions this month.</p>
            </div>
          )
        ) : (
          <div className="panel-body">
            <p role="status" className="stats-note">
              {history?.error ?? (month ? "Loading history…" : "Choose a month.")}
            </p>
          </div>
        )}
      </TerminalPanel>

      <TerminalPanel title="championship.winners">
        <div className="panel-body">
          {winners?.data ? (
            winners.data.length ? (
              <ul className="rules-list" style={{ padding: 0 }}>
                {winners.data.map((w) => (
                  <li key={w.month + w.division + w.competitor}>
                    {w.month.slice(0, 7)} · {w.division} · Competitor{" "}
                    {w.competitor} · {w.points} points · snapshot {w.version}
                  </li>
                ))}
              </ul>
            ) : (
              <p className="stats-note">
                No winners published for your division yet.
              </p>
            )
          ) : (
            <p role="status" className="stats-note">
              {winners?.error ?? "Loading winners…"}
            </p>
          )}
        </div>
      </TerminalPanel>
    </PortalShell>
  );
}
