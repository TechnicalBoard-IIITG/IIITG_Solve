BEGIN;
-- The unique solve row serializes verdicts even when no earlier solve exists.
CREATE FUNCTION record_daily_acceptance(s submissions) RETURNS void
 LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog,public,pg_temp AS $$
DECLARE slot record;
BEGIN
 SELECT e.division,e.local_date,p.points INTO slot FROM daily_events e
 JOIN daily_policies p ON p.id=e.policy_id
 WHERE e.id=s.event_id AND e.state IN ('open','closed') FOR SHARE OF e;
 IF NOT FOUND THEN RETURN; END IF;
 INSERT INTO daily_solves(owner_id,event_id,first_submission_id,first_received_at)
 VALUES(s.owner_id,s.event_id,s.id,s.received_at)
 ON CONFLICT(owner_id,event_id) DO UPDATE SET first_submission_id=excluded.first_submission_id,
 first_received_at=excluded.first_received_at WHERE (excluded.first_received_at,excluded.first_submission_id)
 < (daily_solves.first_received_at,daily_solves.first_submission_id);
 INSERT INTO score_ledger(owner_id,event_id,division,month,points)
 VALUES(s.owner_id,s.event_id,slot.division,date_trunc('month',slot.local_date)::date,slot.points)
 ON CONFLICT(owner_id,event_id) DO NOTHING;
END $$;
REVOKE ALL ON FUNCTION record_daily_acceptance(submissions) FROM PUBLIC;
CREATE FUNCTION score_daily_verdict() RETURNS trigger
 LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog,public,pg_temp AS $$
BEGIN
 PERFORM record_daily_acceptance(NEW);
 RETURN NEW;
END $$;
REVOKE ALL ON FUNCTION score_daily_verdict() FROM PUBLIC;
CREATE TRIGGER daily_acceptance AFTER UPDATE OF state ON submissions
 FOR EACH ROW WHEN (NEW.state='AC' AND OLD.state IS DISTINCT FROM NEW.state)
 EXECUTE FUNCTION score_daily_verdict();
-- Installing the trigger takes a write lock until commit, so this also covers
-- accepted submissions from workers running before the migration.
SELECT record_daily_acceptance(s) FROM submissions s WHERE state='AC';
COMMIT;
