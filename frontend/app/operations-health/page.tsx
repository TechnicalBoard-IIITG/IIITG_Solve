"use client";

import { istTime, useReport } from "../use-report";

type Health = {
  checked_at: string;
  queued: number;
  queue_p95_ms: number | null;
  queue_alert: boolean;
  worker: string;
  worker_seen: string | null;
  scheduler: string;
  scheduler_seen: string | null;
  replay_failures: number;
  last_replay_failure: string | null;
  failed_jobs: { id: string; mode: string; received_at: string }[];
  jobs: { id: string; mode: string; issue: string; attempts: number; since: string }[];
  releases: { division: string; local_date: string; issue: string }[];
};
export default function OperationsHealth() {
  const report = useReport<Health>("admin/health", 10000);
  const h = report?.data;
  return (
    <main>
      <a href="/">Student account</a>
      <h1>Operational health</h1>
      {h ? (
        <>
          <p>
            Checked {istTime(h.checked_at)} · {h.queued} queued judge jobs
          </p>
          {h.queue_alert && (
            <p role="alert">Judge queue wait reached 30 seconds. Check worker capacity and pending jobs.</p>
          )}
          <dl>
            <dt>Queue wait p95 over the last 15 minutes</dt>
            <dd>{h.queue_p95_ms === null ? "No recent claims" : (h.queue_p95_ms / 1000).toFixed(2) + " s"}</dd>
            <dt>Judge worker</dt>
            <dd>
              {h.worker}
              {h.worker_seen && " · " + istTime(h.worker_seen)}
            </dd>
            <dt>Scheduler</dt>
            <dd>
              {h.scheduler}
              {h.scheduler_seen && " · " + istTime(h.scheduler_seen)}
            </dd>
            <dt>Replay batch conflicts and write failures</dt>
            <dd>
              {h.replay_failures} total
              {h.last_replay_failure && " · last at " + istTime(h.last_replay_failure)}
            </dd>
          </dl>
          <h2>Stalled judge jobs</h2>
          {h.jobs.length ? (
            <ul>
              {h.jobs.map((j) => (
                <li key={j.id}>
                  {j.mode} · {j.id} · {j.issue} ·{j.attempts} attempts · {istTime(j.since)}
                </li>
              ))}
            </ul>
          ) : (
            <p>No stalled jobs.</p>
          )}
          <h2>Recent internal judge errors</h2>
          {h.failed_jobs.length ? (
            <ul>
              {h.failed_jobs.map((j) => (
                <li key={j.id}>
                  {j.mode} · {j.id} · submitted {istTime(j.received_at)}
                </li>
              ))}
            </ul>
          ) : (
            <p>No failed judge jobs.</p>
          )}
          <h2>Daily releases</h2>
          {h.releases.length ? (
            <ul>
              {h.releases.map((r) => (
                <li key={r.local_date + r.division}>
                  {r.local_date} · {r.division} · {r.issue}
                </li>
              ))}
            </ul>
          ) : (
            <p>No missed or overdue releases.</p>
          )}
          <a href="/daily-schedule">Manage daily schedule</a>
        </>
      ) : (
        <p role="status">{report?.error ?? "Loading operational health…"}</p>
      )}
    </main>
  );
}
