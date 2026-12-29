"use client";

import { useCallback, useEffect, useRef, useState } from "react";
import PortalShell, { TerminalPanel } from "../portal-shell";
import { errorText } from "../use-report";
import styles from "../standings/standings.module.css";

type Contest = {
  id: string;
  division: string;
  state: string;
  opens_at: string;
  closes_at: string;
  policy_id: string;
  rules: string;
  registered: boolean;
  standings: {
    rank: number;
    competitor: number;
    mine: boolean;
    points: number;
    penalty: number;
  }[];
  questions: { id: string; question: string; answer: string | null }[];
  problems: { id: string; position: number; title: string; points: number }[];
};
type Payload = { server_time: string; contests: Contest[] };

export default function Contests() {
  const [data, setData] = useState<Payload | null>(null);
  const [clock, setClock] = useState(0);
  const [anchor, setAnchor] = useState(0);
  const [csrf, setCsrf] = useState("");
  const [pending, setPending] = useState<
    { id: string; division: string; local_date: string; question: string }[]
  >([]);
  const [manage, setManage] = useState(false);
  const [message, setMessage] = useState("");
  const [loadError, setLoadError] = useState("");
  const refresh = useCallback(async () => {
    const res = await fetch("/api/v1/contests", { cache: "no-store" });
    if (!res.ok)
      throw Error(
        res.status === 401
          ? "Sign in to view Sunday contests."
          : "Contests are unavailable. Retrying…",
      );
    const snapshot: Payload = await res.json();
    setAnchor(Date.parse(snapshot.server_time) - performance.now());
    setClock(Date.parse(snapshot.server_time));
    setData(snapshot);
    setLoadError("");
  }, []);
  const account = useRef(false);
  useEffect(() => {
    async function load() {
      await refresh();
      if (account.current) return;
      const me = await fetch("/api/v1/me");
      if (me.ok) setCsrf((await me.json()).csrf);
      const access = await fetch("/api/v1/me/access");
      if (access.ok)
        setManage((await access.json()).permissions.includes("event.manage"));
      account.current = me.ok && access.ok;
    }
    const attempt = () => load().catch((e) => setLoadError(errorText(e)));
    attempt();
    const timer = setInterval(attempt, 5000);
    return () => clearInterval(timer);
  }, [refresh]);
  useEffect(() => {
    const timer = setInterval(() => setClock(anchor + performance.now()), 1000);
    return () => clearInterval(timer);
  }, [anchor]);
  useEffect(() => {
    if (!manage) return;
    async function check() {
      const res = await fetch("/api/v1/admin/contests/questions");
      if (res.ok) setPending(await res.json());
    }
    check().catch(() => setMessage("Could not load questions."));
    const timer = setInterval(
      () => check().catch(() => setMessage("Could not refresh questions.")),
      5000,
    );
    return () => clearInterval(timer);
  }, [manage]);
  async function post(path: string, body: object) {
    const res = await fetch("/api/v1/" + path, {
      method: "POST",
      headers: { "Content-Type": "application/json", "X-CSRF-Token": csrf },
      body: JSON.stringify(body),
    });
    if (!res.ok)
      throw Error(
        res.status === 409
          ? "Check the Sunday slot, rules version and available problem inventory."
          : "The request could not be completed.",
      );
    // The request succeeded; a failed reload must not report it as failed.
    await refresh().catch((e) => setLoadError(errorText(e)));
  }

  const aside = (
    <TerminalPanel title="event.rules">
      <ul className="rules-list">
        <li>Starts at the scheduled time.</li>
        <li>Submit before the deadline.</li>
        <li>Results are provisional.</li>
      </ul>
    </TerminalPanel>
  );

  return (
    <PortalShell path="~/contests" title="Sunday contests" aside={aside}>
      {message && <p role="status">{message}</p>}
      {(loadError || !data) && (
        <p role="status">{loadError || "Loading contests…"}</p>
      )}
      {data?.contests.length === 0 && (
        <TerminalPanel title="upcoming.event">
          <div className="panel-body">
            <p className="status-kicker">IDLE</p>
            <h2>No contests scheduled for your division</h2>
            <p className="stats-note">
              Check back before the next Sunday window.
            </p>
          </div>
        </TerminalPanel>
      )}
      {data?.contests.map((c) => {
        const divisionTitle = c.division.charAt(0).toUpperCase() + c.division.slice(1);
        const dateLabel = new Date(c.opens_at).toLocaleDateString("en-IN", {
          timeZone: "Asia/Kolkata",
        });
        const opensLabel = new Date(c.opens_at).toLocaleTimeString("en-IN", {
          timeZone: "Asia/Kolkata",
        });
        const closesLabel = new Date(c.closes_at).toLocaleTimeString("en-IN", {
          timeZone: "Asia/Kolkata",
        });
        return (
          <TerminalPanel
            key={c.id}
            title={c.state === "upcoming" ? "upcoming.event" : "contest.event"}
          >
            <div className="panel-body">
              <p className="status-kicker">
                {!["upcoming", "open"].includes(c.state)
                  ? c.state.toUpperCase()
                  : c.registered
                    ? "REGISTERED"
                    : c.state === "open"
                      ? "CONTEST OPEN"
                      : "REGISTRATION OPEN"}
              </p>
              <h2>{divisionTitle} Sunday contest</h2>
              <p className="mono" style={{ color: "var(--link)" }}>
                {dateLabel} / {opensLabel} to {closesLabel} IST / {c.state}
                {c.state === "open" &&
                  ` · ${Math.max(0, Math.ceil((Date.parse(c.closes_at) - clock) / 60000))} min left`}
              </p>
              <hr />
              <p style={{ color: "var(--muted)" }}>{c.rules}</p>
              {!c.registered && ["upcoming", "open"].includes(c.state) && (
                <form
                  onSubmit={async (e) => {
                    e.preventDefault();
                    try {
                      await post("contests/" + c.id + "/register", {
                        policy_id: c.policy_id,
                        accepted: true,
                      });
                      setMessage("Registered.");
                    } catch (err) {
                      setMessage(errorText(err));
                    }
                  }}
                >
                  <label style={{ display: "flex", alignItems: "center", gap: "10px", color: "var(--ink)" }}>
                    <input required type="checkbox" style={{ width: "16px", minHeight: "16px" }} />{" "}
                    I accept the contest rules
                  </label>
                  <button disabled={!csrf}>Register →</button>
                </form>
              )}
              {c.problems.length > 0 && (
                <ol>
                  {c.problems.map((p) => (
                    <li key={p.id}>
                      <a href={"/contests/problems/" + p.id}>{p.title}</a> ·{" "}
                      {p.points} points
                    </li>
                  ))}
                </ol>
              )}
              {c.registered && c.state === "open" && (
                <form
                  onSubmit={async (e) => {
                    e.preventDefault();
                    const form = e.currentTarget;
                    const f = new FormData(form);
                    try {
                      await post("contests/" + c.id + "/questions", {
                        question: f.get("question"),
                      });
                      form.reset();
                      setMessage("Question sent.");
                    } catch (err) {
                      setMessage(errorText(err));
                    }
                  }}
                >
                  <label>
                    Contest question{" "}
                    <textarea name="question" required maxLength={500} />
                  </label>
                  <button>Ask coordinator</button>
                </form>
              )}
              {c.questions.map((q) => (
                <div key={q.id}>
                  <strong>{q.question}</strong>
                  <p>{q.answer ?? "Awaiting clarification"}</p>
                </div>
              ))}
              {c.standings.length > 0 && (
                <div
                  className={styles.scroll}
                  role="region"
                  aria-label={`${divisionTitle} contest standings`}
                  tabIndex={0}
                >
                  <table className="panel-table">
                    <thead>
                      <tr>
                        {["Rank", "Competitor", "Points", "Penalty"].map(
                          (label) => (
                            <th key={label} scope="col">
                              {label}
                            </th>
                          ),
                        )}
                      </tr>
                    </thead>
                    <tbody>
                      {c.standings.map((row) => (
                        <tr key={row.competitor} className={row.mine ? "row-mine" : undefined}>
                          <td className="rank-cell">{String(row.rank).padStart(2, "0")}</td>
                          <th scope="row">
                            Competitor {row.competitor}
                            {row.mine && " · You"}
                          </th>
                          <td>{row.points}</td>
                          <td>{row.penalty}</td>
                        </tr>
                      ))}
                    </tbody>
                  </table>
                </div>
              )}
            </div>
          </TerminalPanel>
        );
      })}
      {manage && (
        <TerminalPanel title="staff.schedule">
          <div className="panel-body">
            <form
              onSubmit={async (e) => {
                e.preventDefault();
                const f = new FormData(e.currentTarget);
                try {
                  await post("admin/contests", {
                    division: f.get("division"),
                    date: f.get("date"),
                  });
                  setMessage("Contest scheduled.");
                } catch (err) {
                  setMessage(errorText(err));
                }
              }}
            >
              <h2>Schedule a contest</h2>
              <label>
                Sunday <input required type="date" name="date" className="panel-input" />
              </label>
              <label>
                Division{" "}
                <select name="division" className="panel-input">
                  <option>junior</option>
                  <option>senior</option>
                </select>
              </label>
              <button>Schedule four problems</button>
            </form>
            {pending.map((q) => (
              <form
                key={q.id}
                onSubmit={async (e) => {
                  e.preventDefault();
                  const f = new FormData(e.currentTarget);
                  try {
                    await post("admin/contests/questions/" + q.id, {
                      answer: f.get("answer"),
                    });
                    setPending((rows) => rows.filter((row) => row.id !== q.id));
                  } catch (err) {
                    setMessage(errorText(err));
                  }
                }}
              >
                <h3>
                  {q.division} / {q.local_date}
                </h3>
                <p>{q.question}</p>
                <label>
                  Public clarification{" "}
                  <textarea name="answer" required maxLength={1000} />
                </label>
                <button>Publish answer</button>
              </form>
            ))}
          </div>
        </TerminalPanel>
      )}
    </PortalShell>
  );
}
