BEGIN;
ALTER TABLE submissions ADD COLUMN generation integer NOT NULL DEFAULT 1 CHECK(generation>0);
ALTER TABLE submission_outbox ADD COLUMN generation integer NOT NULL DEFAULT 1 CHECK(generation>0);
CREATE TABLE judged_generations (
 submission_id uuid NOT NULL REFERENCES submissions,generation integer NOT NULL,version_id uuid NOT NULL REFERENCES problem_approvals(version_id),
 verdict text NOT NULL,recorded_at timestamptz NOT NULL DEFAULT clock_timestamp(),PRIMARY KEY(submission_id,generation)
);
INSERT INTO judged_generations(submission_id,generation,version_id,verdict)
 SELECT id,generation,coalesce(evaluation_version,version_id),state FROM submissions WHERE state<>'queued';
CREATE FUNCTION save_verdict_generation() RETURNS trigger LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog,public,pg_temp AS $$
BEGIN
 INSERT INTO judged_generations(submission_id,generation,version_id,verdict)
 VALUES(NEW.id,NEW.generation,coalesce(NEW.evaluation_version,NEW.version_id),NEW.state);
 RETURN NEW;
END $$;
CREATE TRIGGER save_verdict AFTER UPDATE OF state ON submissions FOR EACH ROW
 WHEN(NEW.state<>'queued' AND OLD.state IS DISTINCT FROM NEW.state) EXECUTE FUNCTION save_verdict_generation();
CREATE FUNCTION queue_event_rejudge(event uuid,target uuid) RETURNS void LANGUAGE plpgsql SECURITY DEFINER
 SET search_path=pg_catalog,public,pg_temp AS $$
BEGIN
 WITH updated AS (UPDATE submissions s SET generation=generation+1,evaluation_version=x.active_version,state='queued'
 FROM active_event_targets x WHERE x.event_id=event AND (target IS NULL OR target=x.target_id) AND s.event_id=x.target_id
 RETURNING s.id,s.generation)
 INSERT INTO submission_outbox(submission_id,generation) SELECT id,generation FROM updated
 ON CONFLICT(submission_id) DO UPDATE SET generation=excluded.generation,available_at=now(),attempts=0,case_index=0,
 lease=NULL,lease_until=NULL,judge_token=NULL;
END $$;
REVOKE ALL ON FUNCTION queue_event_rejudge(uuid,uuid) FROM PUBLIC;
COMMIT;
