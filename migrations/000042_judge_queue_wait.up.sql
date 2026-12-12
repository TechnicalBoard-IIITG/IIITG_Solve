BEGIN;
-- Only the first lease of each evaluation starts its queue clock measurement.
-- Later leases can be retries or subsequent cases in the same evaluation.
CREATE TABLE judge_queue_wait (
 submission_id uuid NOT NULL,
 generation integer NOT NULL,
 claimed_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 wait_ms bigint NOT NULL CHECK(wait_ms>=0),
 PRIMARY KEY(submission_id,generation)
);
CREATE INDEX recent_judge_claims ON judge_queue_wait(claimed_at);

CREATE FUNCTION record_queue_wait() RETURNS trigger LANGUAGE plpgsql
 SECURITY DEFINER SET search_path=pg_catalog,public,pg_temp AS $$
BEGIN
 INSERT INTO judge_queue_wait(submission_id,generation,wait_ms)
 VALUES(NEW.submission_id,NEW.generation,
        greatest(0,round(extract(epoch FROM clock_timestamp()-OLD.available_at)*1000)));
 RETURN NEW;
END $$;
REVOKE ALL ON FUNCTION record_queue_wait() FROM PUBLIC;
CREATE TRIGGER judge_first_lease AFTER UPDATE OF lease ON submission_outbox
 FOR EACH ROW WHEN (NEW.lease IS NOT NULL AND NEW.case_index=0 AND NEW.attempts=1 AND OLD.attempts=0)
 EXECUTE FUNCTION record_queue_wait();
COMMIT;
