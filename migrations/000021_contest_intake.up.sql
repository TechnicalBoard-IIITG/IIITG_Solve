BEGIN;
ALTER TABLE submissions DROP CONSTRAINT submissions_event_id_version_id_fkey,
 ADD COLUMN contest_slot_id uuid,
 ADD COLUMN daily_target uuid GENERATED ALWAYS AS (CASE WHEN contest_slot_id IS NULL THEN event_id END) STORED,
 ADD CHECK(contest_slot_id IS NULL OR contest_slot_id=event_id),
 ADD FOREIGN KEY(daily_target,version_id) REFERENCES daily_assignments(event_id,version_id),
 ADD FOREIGN KEY(contest_slot_id,version_id) REFERENCES contest_slots(id,version_id);
COMMIT;
