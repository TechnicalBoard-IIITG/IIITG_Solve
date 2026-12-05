BEGIN;
ALTER TABLE daily_events ADD COLUMN incident_state text NOT NULL DEFAULT 'normal' CHECK(incident_state IN ('normal','paused','cancelled')),
 ADD COLUMN revision integer NOT NULL DEFAULT 0;
ALTER TABLE contests ADD COLUMN incident_state text NOT NULL DEFAULT 'normal' CHECK(incident_state IN ('normal','paused','cancelled')),
 ADD COLUMN revision integer NOT NULL DEFAULT 0;
CREATE VIEW event_operations AS
 SELECT id,'daily'::text AS kind,division,local_date,opens_at,closes_at,revision,
 CASE WHEN state IN ('missed','cancelled') THEN state WHEN incident_state<>'normal' THEN incident_state
 WHEN state='open' AND now()>=closes_at THEN 'closed' ELSE state END AS state FROM daily_events
 UNION ALL SELECT id,'contest',division,local_date,opens_at,closes_at,revision,
 CASE WHEN incident_state<>'normal' THEN incident_state WHEN now()<opens_at THEN 'scheduled'
 WHEN now()>=closes_at THEN 'closed' ELSE 'open' END FROM contests;
CREATE VIEW event_targets AS
 SELECT e.id AS event_id,e.id AS target_id,a.draft_id,a.version_id,1 AS position FROM daily_events e JOIN daily_assignments a ON a.event_id=e.id
 UNION ALL SELECT contest_id,id,draft_id,version_id,position FROM contest_slots;
CREATE TABLE event_incidents (
 event_id uuid NOT NULL, revision integer NOT NULL, actor_id uuid NOT NULL REFERENCES users,
 action text NOT NULL, target_id uuid, reason text NOT NULL CHECK(length(trim(reason)) BETWEEN 1 AND 500),
 before_state jsonb NOT NULL, after_state jsonb NOT NULL, occurred_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 PRIMARY KEY(event_id,revision)
);
COMMIT;
