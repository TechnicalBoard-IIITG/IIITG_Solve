BEGIN;
CREATE TABLE score_adjustments (
 id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY, owner_id uuid NOT NULL REFERENCES users,
 target_id uuid NOT NULL, delta integer NOT NULL CHECK(delta<>0), reason text NOT NULL,
 recorded_at timestamptz NOT NULL DEFAULT clock_timestamp()
);
CREATE INDEX score_adjustments_target ON score_adjustments(target_id,owner_id);
CREATE FUNCTION reconcile_award(student uuid,target uuid,why text) RETURNS void
 LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog,public,pg_temp AS $$
DECLARE original integer; current_points integer; desired integer:=0; first_ac submissions;
BEGIN
 PERFORM pg_advisory_xact_lock(hashtextextended(student::text||target::text,12));
 SELECT points INTO original FROM score_ledger WHERE owner_id=student AND event_id=target
 UNION ALL SELECT points FROM contest_awards WHERE owner_id=student AND slot_id=target;
 IF original IS NULL THEN RETURN; END IF;
 SELECT s.* INTO first_ac FROM submissions s JOIN event_targets x ON x.target_id=s.event_id
 JOIN event_operations e ON e.id=x.event_id WHERE s.owner_id=student AND s.event_id=target
 AND s.state='AC' AND e.state<>'cancelled' ORDER BY s.received_at,s.id LIMIT 1;
 IF FOUND THEN
  desired:=original;
  UPDATE daily_solves SET first_submission_id=first_ac.id,first_received_at=first_ac.received_at
  WHERE owner_id=student AND event_id=target AND first_submission_id<>first_ac.id;
 END IF;
 SELECT original+coalesce(sum(delta),0) INTO current_points FROM score_adjustments WHERE owner_id=student AND target_id=target;
 IF desired<>current_points THEN INSERT INTO score_adjustments(owner_id,target_id,delta,reason)
 VALUES(student,target,desired-current_points,why); END IF;
END $$;
REVOKE ALL ON FUNCTION reconcile_award(uuid,uuid,text) FROM PUBLIC;
CREATE FUNCTION reconcile_verdict() RETURNS trigger LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog,public,pg_temp AS $$
BEGIN PERFORM reconcile_award(NEW.owner_id,NEW.event_id,'verdict'); RETURN NEW; END $$;
CREATE TRIGGER z_reconcile_verdict AFTER UPDATE OF state ON submissions FOR EACH ROW
 WHEN (OLD.state IS DISTINCT FROM NEW.state AND (OLD.state='AC' OR NEW.state='AC')) EXECUTE FUNCTION reconcile_verdict();
CREATE VIEW daily_net_scores AS SELECT l.owner_id,l.event_id,l.month,l.division,l.points+adj.delta AS points
 FROM score_ledger l CROSS JOIN LATERAL(SELECT coalesce(sum(delta),0) AS delta FROM score_adjustments
 WHERE owner_id=l.owner_id AND target_id=l.event_id)adj WHERE l.points+adj.delta>0;
CREATE FUNCTION cancel_event_awards(event uuid) RETURNS void LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog,public,pg_temp AS $$
DECLARE item record;
BEGIN
 IF NOT EXISTS(SELECT FROM event_operations WHERE id=event AND state='cancelled') THEN RAISE EXCEPTION 'event must be cancelled'; END IF;
 FOR item IN SELECT DISTINCT s.owner_id,s.event_id FROM submissions s JOIN event_targets x ON x.target_id=s.event_id WHERE x.event_id=event
 ORDER BY s.owner_id,s.event_id LOOP PERFORM reconcile_award(item.owner_id,item.event_id,'cancel'); END LOOP;
 DELETE FROM submission_outbox o USING submissions s,event_targets x WHERE o.submission_id=s.id AND s.event_id=x.target_id AND x.event_id=event;
 UPDATE submissions s SET state='void' FROM event_targets x WHERE x.event_id=event AND s.event_id=x.target_id AND s.state='queued';
END $$;
REVOKE ALL ON FUNCTION cancel_event_awards(uuid) FROM PUBLIC;
ALTER TABLE submissions DROP CONSTRAINT submissions_state_check,
 ADD CHECK(state IN ('queued','AC','WA','CE','RE','TLE','MLE','OLE','IE','void'));
CREATE FUNCTION lock_judging_event(sid uuid) RETURNS void LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog,public,pg_temp AS $$
BEGIN
 PERFORM e.id FROM submissions s JOIN daily_events e ON e.id=s.event_id WHERE s.id=sid FOR SHARE OF e;
 IF NOT FOUND THEN PERFORM c.id FROM submissions s JOIN contest_slots x ON x.id=s.contest_slot_id
 JOIN contests c ON c.id=x.contest_id WHERE s.id=sid FOR SHARE OF c; END IF;
END $$;
REVOKE ALL ON FUNCTION lock_judging_event(uuid) FROM PUBLIC;
CREATE OR REPLACE VIEW contest_solve_scores AS
 SELECT a.owner_id,c.id AS contest_id,c.division,date_trunc('month',c.local_date)::date AS month,a.points,
 floor(extract(epoch FROM first_ac.received_at-c.opens_at)/60)::bigint +
 p.wrong_minutes*(SELECT count(*) FROM submissions w WHERE w.owner_id=a.owner_id AND w.contest_slot_id=a.slot_id
 AND w.state IN ('WA','RE','TLE','MLE','OLE') AND (w.received_at,w.id)<(first_ac.received_at,first_ac.id)) AS penalty
 FROM contest_awards a JOIN contest_slots x ON x.id=a.slot_id JOIN contests c ON c.id=x.contest_id
 JOIN contest_policies p ON p.id=c.policy_id
 CROSS JOIN LATERAL(SELECT s.received_at,s.id FROM submissions s WHERE s.owner_id=a.owner_id
 AND s.contest_slot_id=a.slot_id AND s.state='AC' ORDER BY received_at,id LIMIT 1)first_ac WHERE c.incident_state<>'cancelled';
COMMIT;
