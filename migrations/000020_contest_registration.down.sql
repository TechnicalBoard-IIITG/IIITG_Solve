BEGIN;
DROP TABLE contest_registrations;
ALTER TABLE contests DROP CONSTRAINT contests_id_policy_id_key;
COMMIT;
