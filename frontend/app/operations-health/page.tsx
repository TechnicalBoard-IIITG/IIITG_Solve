"use client";

import { istTime, useReport } from "../use-report";
import PortalShell, { TerminalPanel } from "../portal-shell";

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
    <PortalShell
      path="~/staff/operations-health"
      title="Operational health"
      aside={
        <>
          <TerminalPanel title="staff.links">
            <ul className="rules-list">
              <li><a className="link-cell" href="/daily-schedule">Manage daily schedule</a></li>
              <li><a className="link-cell" href="/event-operations">Event operations</a></li>
              <li><a className="link-cell" href="/championship">Championship closure</a></li>
              <li><a className="link-cell" href="/">Overview</a></li>
            </ul>
          </TerminalPanel>
          <TerminalPanel title="health.metrics">
            {h ? (
              <dl className="stats-list">
                <div className="stats-row"><dt>Queued jobs</dt><dd>{h.queued}</dd></div>
                <div className="stats-row"><dt>Queue p95 (15m)</dt><dd>{h.queue_p95_ms === null ? "No recent claims" : (h.queue_p95_ms / 1000).toFixed(2) + " s"}</dd></div>
                <div className="stats-row"><dt>Judge worker</dt><dd>{h.worker}{h.worker_seen ? " · " + istTime(h.worker_seen) : ""}</dd></div>
                <div className="stats-row"><dt>Scheduler</dt><dd>{h.scheduler}{h.scheduler_seen ? " · " + istTime(h.scheduler_seen) : ""}</dd></div>
                <div className="stats-row"><dt>Replay failures</dt><dd>{h.replay_failures} total{h.last_replay_failure ? " · last at " + istTime(h.last_replay_failure) : ""}</dd></div>
              </dl>
            ) : (
              <div className="panel-body"><p className="stats-note">{report?.error ?? "Loading operational health…"}</p></div>
            )}
          </TerminalPanel>
        </>
      }
    >
      {h ? (
        <>
          <TerminalPanel title="health.summary" tag={istTime(h.checked_at)}>
            <div className="panel-body">
              <p style={{ margin: 0 }}>
                Checked {istTime(h.checked_at)} · {h.queued} queued judge jobs
              </p>
              {h.queue_alert && (
                <p role="alert" className="verdict-bad" style={{ marginBottom: 0 }}>
                  Judge queue wait reached 30 seconds. Check worker capacity and pending jobs.
                </p>
              )}
            </div>
          </TerminalPanel>
          <TerminalPanel title="judge.stalled" tag={String(h.jobs.length).padStart(2, "0")}>
            <div className="panel-body">
              {h.jobs.length ? (
                <ul className="rules-list" style={{ padding: 0 }}>
                  {h.jobs.map((j) => (
                    <li key={j.id}>
                      {j.mode} · {j.id} · {j.issue} · {j.attempts} attempts · {istTime(j.since)}
                    </li>
                  ))}
                </ul>
              ) : (
                <p className="stats-note">No stalled jobs.</p>
              )}
            </div>
          </TerminalPanel>
          <TerminalPanel title="judge.errors" tag={String(h.failed_jobs.length).padStart(2, "0")}>
            <div className="panel-body">
              {h.failed_jobs.length ? (
                <ul className="rules-list" style={{ padding: 0 }}>
                  {h.failed_jobs.map((j) => (
                    <li key={j.id}>
                      {j.mode} · {j.id} · submitted {istTime(j.received_at)}
                    </li>
                  ))}
                </ul>
              ) : (
                <p className="stats-note">No failed judge jobs.</p>
              )}
            </div>
          </TerminalPanel>
          <TerminalPanel title="daily.releases" tag={String(h.releases.length).padStart(2, "0")}>
            <div className="panel-body">
              {h.releases.length ? (
                <ul className="rules-list" style={{ padding: 0 }}>
                  {h.releases.map((r) => (
                    <li key={r.local_date + r.division}>
                      {r.local_date} · {r.division} · {r.issue}
                    </li>
                  ))}
                </ul>
              ) : (
                <p className="stats-note">No missed or overdue releases.</p>
              )}
            </div>
          </TerminalPanel>
        </>
      ) : (
        <TerminalPanel title="health.summary">
          <div className="panel-body">
            <p role="status">{report?.error ?? "Loading operational health…"}</p>
          </div>
        </TerminalPanel>
      )}
    </PortalShell>
  );
}
