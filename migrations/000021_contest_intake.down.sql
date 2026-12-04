BEGIN;
ALTER TABLE submissions ADD FOREIGN KEY(event_id,version_id) REFERENCES daily_assignments(event_id,version_id);
ALTER TABLE submissions DROP COLUMN daily_target,DROP COLUMN contest_slot_id;
COMMIT;
