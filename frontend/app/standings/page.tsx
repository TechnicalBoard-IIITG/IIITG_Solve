"use client";

import { useEffect, useState } from "react";

import styles from "./standings.module.css";

type Entry = { rank: number; competitor: number; mine: boolean; points: number; solves: number; contest_points: number; penalty_minutes: number };
type Board = { month: string; division: string; rows: Entry[] };

export default function Standings() {
  const [board, setBoard] = useState<Board | null>(null);
  const [message, setMessage] = useState("Loading standings…");
  useEffect(() => {
    const controller = new AbortController();
    let live: EventSource | undefined;
    fetch("/api/v1/standings", {cache: "no-store", signal: controller.signal})
      .then(async response => {
        if (!response.ok) throw new Error(response.status === 401 ? "Sign in to view your division." : "Could not load standings.");
        const snapshot = await response.json();
        if (controller.signal.aborted) return;
        setBoard(snapshot); setMessage("");
        live = new EventSource("/api/v1/standings/live");
        live.onmessage = event => {setBoard(JSON.parse(event.data)); setMessage("");};
        live.onerror = () => setMessage("Live updates interrupted. Reconnecting?");
        live.addEventListener("unavailable", () => {
          setBoard(null); setMessage("Checking access to standings?");
        });
      }).catch(error => {if (!controller.signal.aborted) setMessage(error.message);});
    return () => {controller.abort(); live?.close();};
  }, []);
  return <main><a href="/">Student account</a><h1>Monthly standings</h1>
    <p role="status">{message}</p>
    {board && <><h2>{board.division === "junior" ? "Junior" : "Senior"} division · {board.month}</h2>
      <p>Provisional standings. Students with equal points, contest points and penalty share a rank.</p>
      {board.rows.length === 0 ? <p>No scoring solves yet this month.</p> :
        <div className={styles.scroll}><table><caption>Students with scoring solves</caption>
          <thead><tr>{["Rank","Student","Points","Solves","Contest points","Penalty (min)"].map(label => <th scope="col" key={label}>{label}</th>)}</tr></thead>
          <tbody>{board.rows.map(row => <tr key={row.competitor}><td>{row.rank}</td>
            <th scope="row">Competitor {row.competitor}{row.mine && " (you)"}</th>
            <td>{row.points}</td><td>{row.solves}</td><td>{row.contest_points}</td><td>{row.penalty_minutes}</td></tr>)}</tbody>
        </table></div>}
    </>}
  </main>;
}
