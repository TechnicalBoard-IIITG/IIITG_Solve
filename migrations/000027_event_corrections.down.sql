BEGIN;
ALTER TABLE submissions DROP COLUMN evaluation_version,DROP COLUMN submitted_version;
DROP VIEW active_event_targets;
DROP TABLE target_corrections;
COMMIT;
