CREATE TABLE operational_health (
 singleton boolean PRIMARY KEY DEFAULT true CHECK(singleton),
 worker_seen timestamptz, worker_mode text CHECK(worker_mode IN ('enabled','disabled')),
 scheduler_seen timestamptz, scheduler_ok boolean,
 replay_failures bigint NOT NULL DEFAULT 0, last_replay_failure timestamptz
);
INSERT INTO operational_health DEFAULT VALUES;
