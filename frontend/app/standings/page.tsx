"use client";

import { useEffect, useState } from "react";
import PortalShell, { TerminalPanel } from "../portal-shell";
import styles from "./standings.module.css";
import { errorText } from "../use-report";

type Entry = {
  rank: number;
  competitor: number;
  mine: boolean;
  points: number;
  solves: number;
  contest_points: number;
  penalty_minutes: number;
};
type Board = { month: string; division: string; rows: Entry[] };

function formatMonthLabel(month?: string): string {
  if (!month) return "Current month";
  const [y, m] = month.split("-").map(Number);
  if (!y || !m) return month;
  return new Date(Date.UTC(y, m - 1, 1)).toLocaleDateString("en-US", {
    month: "long",
    year: "numeric",
    timeZone: "UTC",
  });
}

function formatMonthSlug(month?: string): string {
  if (!month) return "current";
  const [y, m] = month.split("-").map(Number);
  if (!y || !m) return month;
  return new Date(Date.UTC(y, m - 1, 1))
    .toLocaleDateString("en-US", { month: "long", timeZone: "UTC" })
    .toLowerCase();
}

export default function Standings() {
  const [board, setBoard] = useState<Board | null>(null);
  const [message, setMessage] = useState("Loading standings…");
  useEffect(() => {
    const controller = new AbortController();
    let live: EventSource | undefined;
    fetch("/api/v1/standings", { cache: "no-store", signal: controller.signal })
      .then(async (response) => {
        if (!response.ok)
          throw new Error(
            response.status === 401
              ? "Sign in to view your division."
              : "Could not load standings.",
          );
        const snapshot = await response.json();
        if (controller.signal.aborted) return;
        setBoard(snapshot);
        setMessage("");
        live = new EventSource("/api/v1/standings/live");
        live.onmessage = (event) => {
          setBoard(JSON.parse(event.data));
          setMessage("");
        };
        live.onerror = () =>
          setMessage("Live updates interrupted. Reconnecting…");
        live.addEventListener("unavailable", () => {
          setBoard(null);
          setMessage("Checking access to standings…");
        });
      })
      .catch((error) => {
        if (!controller.signal.aborted) setMessage(errorText(error));
      });
    return () => {
      controller.abort();
      live?.close();
    };
  }, []);

  const aside = (
    <TerminalPanel title="ranking.info">
      <ul className="rules-list">
        <li>{formatMonthLabel(board?.month)} / provisional</li>
        <li>Exact ties share a rank.</li>
        <li>Your row is highlighted.</li>
      </ul>
    </TerminalPanel>
  );

  return (
    <PortalShell path="~/standings" title="Monthly standings" aside={aside}>
      {message && <p role="status">{message}</p>}
      <TerminalPanel title={`standings.${formatMonthSlug(board?.month)}`}>
        {board && board.rows.length > 0 ? (
          <div
            className={styles.scroll}
            role="region"
            aria-label="Monthly standings"
            tabIndex={0}
          >
            <table className="panel-table">
              <thead>
                <tr>
                  {["Rank", "Competitor", "Daily", "Contest", "Points", "Penalty"].map(
                    (label) => (
                      <th scope="col" key={label}>
                        {label}
                      </th>
                    ),
                  )}
                </tr>
              </thead>
              <tbody>
                {board.rows.map((row) => (
                  <tr
                    key={row.competitor}
                    className={row.mine ? "row-mine" : undefined}
                  >
                    <td className="rank-cell">
                      {String(row.rank).padStart(2, "0")}
                    </td>
                    <th scope="row">
                      Competitor {row.competitor}
                      {row.mine && " · You"}
                    </th>
                    <td>{row.points - row.contest_points}</td>
                    <td>{row.contest_points}</td>
                    <td>{row.points}</td>
                    <td>{row.penalty_minutes}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        ) : (
          <div className="panel-body">
            <p className="stats-note">
              {board ? "No scoring solves yet this month." : "Waiting for standings…"}
            </p>
          </div>
        )}
      </TerminalPanel>
    </PortalShell>
  );
}
