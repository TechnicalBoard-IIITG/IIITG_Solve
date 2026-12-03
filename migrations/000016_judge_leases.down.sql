BEGIN;
-- Refuse to discard completed verdicts or active execution checkpoints.
DO $$ BEGIN
 IF EXISTS (SELECT FROM submissions WHERE state <> 'queued') OR
    EXISTS (SELECT FROM submission_outbox WHERE attempts>0 OR case_index>0)
 THEN RAISE EXCEPTION 'Restore a pre-judging backup before downgrading active evaluations'; END IF;
END $$;
DROP INDEX judge_queue_ready;
ALTER TABLE submission_outbox DROP COLUMN lease, DROP COLUMN lease_until, DROP COLUMN attempts,
 DROP COLUMN case_index, DROP COLUMN judge_token;
ALTER TABLE submissions DROP CONSTRAINT submissions_state_check, ADD CHECK (state='queued');
COMMIT;
