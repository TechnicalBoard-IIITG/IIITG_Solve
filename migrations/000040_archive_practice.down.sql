BEGIN;
DELETE FROM submission_outbox WHERE practice_id IS NOT NULL;
ALTER TABLE submission_outbox DROP COLUMN ranked_id,DROP COLUMN practice_id,
 ADD FOREIGN KEY(submission_id) REFERENCES submissions(id);
DROP TABLE practice_submissions;
DROP VIEW archived_targets;
COMMIT;
