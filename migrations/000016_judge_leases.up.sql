BEGIN;
ALTER TABLE submissions DROP CONSTRAINT submissions_state_check,
 ADD CHECK (state IN ('queued','AC','WA','CE','RE','TLE','MLE','OLE','IE'));
ALTER TABLE submission_outbox
 ADD COLUMN lease uuid,
 ADD COLUMN lease_until timestamptz,
 ADD COLUMN attempts integer NOT NULL DEFAULT 0,
 ADD COLUMN case_index integer NOT NULL DEFAULT 0,
 ADD COLUMN judge_token text;
CREATE INDEX judge_queue_ready ON submission_outbox(available_at,submission_id);
COMMIT;
