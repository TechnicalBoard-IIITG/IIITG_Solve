BEGIN;
DROP TABLE submission_outbox, submissions;
ALTER TABLE submission_sources DROP CONSTRAINT submission_sources_id_owner_id_key;
ALTER TABLE daily_assignments DROP CONSTRAINT daily_assignments_event_id_version_id_key;
COMMIT;
