"""Verify application readiness, scheduler catch-up and drained rejudging after interruption.sql."""

import os
import time
from urllib.error import URLError
from urllib.request import urlopen

import psycopg


def verify(db):
    if not db.info.dbname.startswith("iiitgsolve_restore_"):
        raise ValueError("Expected a disposable restore database")
    (required,) = db.execute("SELECT count(*) FROM submissions WHERE generation=2").fetchone()
    if required == 0:
        raise ValueError("Missing rejudge fixture")
    deadline = time.monotonic() + 180
    while time.monotonic() < deadline:
        (ok,) = db.execute(
            """SELECT
          (SELECT scheduler_ok AND scheduler_seen>now()-interval '60 seconds'
              AND worker_mode='enabled' AND worker_seen>now()-interval '60 seconds' FROM operational_health)
          AND EXISTS(SELECT FROM daily_events e JOIN daily_alerts a ON a.event_id=e.id
              WHERE e.state='missed' AND a.kind='missed_window' AND e.division='junior')
          AND NOT EXISTS(SELECT FROM submission_outbox)
          AND NOT EXISTS(SELECT FROM submissions WHERE state<>'AC')
          AND (SELECT count(*) FROM judged_generations WHERE generation=2 AND verdict='AC')=%s
          AND (SELECT count(*) FROM submissions)=(SELECT count(*) FROM replay_checks WHERE status='match')
          AND (SELECT count(DISTINCT (owner_id,event_id)) FROM submissions)=(SELECT count(*) FROM contest_awards)
          AND NOT EXISTS(SELECT FROM championship_net WHERE points<>original OR NOT accepted)""",
            (required,),
        ).fetchone()
        if ok:
            try:
                with urlopen(os.environ["BENCH_API"] + "/readyz", timeout=3) as response:
                    if response.status == 200:
                        print(f"Ready. Scheduler caught up and {required} rejudges reconciled.")
                        return
            except URLError:
                pass
        time.sleep(1)
    raise TimeoutError(
        "Review readiness, worker and scheduler heartbeats, pending jobs and score reconciliation"
    )


if __name__ == "__main__":
    with psycopg.connect(autocommit=True) as connection:
        verify(connection)
