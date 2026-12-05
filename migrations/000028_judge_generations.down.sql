BEGIN;
DROP FUNCTION queue_event_rejudge(uuid,uuid);
DROP TRIGGER save_verdict ON submissions;
DROP FUNCTION save_verdict_generation();
DROP TABLE judged_generations;
ALTER TABLE submission_outbox DROP COLUMN generation;
ALTER TABLE submissions DROP COLUMN generation;
COMMIT;
