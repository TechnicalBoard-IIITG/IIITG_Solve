BEGIN;
CREATE TABLE contest_awards (
 owner_id uuid NOT NULL REFERENCES users, slot_id uuid NOT NULL REFERENCES contest_slots,
 points integer NOT NULL CHECK(points>0), awarded_at timestamptz NOT NULL DEFAULT now(),
 PRIMARY KEY(owner_id,slot_id)
);
CREATE FUNCTION award_contest_solve() RETURNS trigger LANGUAGE plpgsql SECURITY DEFINER
 SET search_path=pg_catalog,public,pg_temp AS $$
BEGIN
 INSERT INTO contest_awards(owner_id,slot_id,points)
 SELECT NEW.owner_id,id,points FROM contest_slots WHERE id=NEW.contest_slot_id
 ON CONFLICT DO NOTHING;
 RETURN NEW;
END $$;
REVOKE ALL ON FUNCTION award_contest_solve() FROM PUBLIC;
CREATE TRIGGER contest_acceptance AFTER UPDATE OF state ON submissions
 FOR EACH ROW WHEN(NEW.contest_slot_id IS NOT NULL AND NEW.state='AC' AND OLD.state<>NEW.state)
 EXECUTE FUNCTION award_contest_solve();
INSERT INTO contest_awards(owner_id,slot_id,points)
 SELECT DISTINCT s.owner_id,x.id,x.points FROM submissions s JOIN contest_slots x ON x.id=s.contest_slot_id WHERE s.state='AC';
CREATE INDEX contest_attempt_order ON submissions(owner_id,contest_slot_id,received_at,id) WHERE contest_slot_id IS NOT NULL;
CREATE VIEW contest_solve_scores AS
 SELECT a.owner_id,c.id AS contest_id,c.division,date_trunc('month',c.local_date)::date AS month,a.points,
 floor(extract(epoch FROM first_ac.received_at-c.opens_at)/60)::bigint +
 p.wrong_minutes*(SELECT count(*) FROM submissions w WHERE w.owner_id=a.owner_id AND w.contest_slot_id=a.slot_id
 AND w.state IN ('WA','RE','TLE','MLE','OLE') AND (w.received_at,w.id)<(first_ac.received_at,first_ac.id)) AS penalty
 FROM contest_awards a JOIN contest_slots x ON x.id=a.slot_id JOIN contests c ON c.id=x.contest_id
 JOIN contest_policies p ON p.id=c.policy_id
 CROSS JOIN LATERAL(SELECT s.received_at,s.id FROM submissions s WHERE s.owner_id=a.owner_id
 AND s.contest_slot_id=a.slot_id AND s.state='AC' ORDER BY received_at,id LIMIT 1)first_ac;
CREATE VIEW contest_standings AS
 WITH totals AS (SELECT r.contest_id,r.owner_id,coalesce(sum(s.points),0) AS points,
 coalesce(sum(s.penalty),0) AS penalty FROM contest_registrations r LEFT JOIN contest_solve_scores s
 USING(contest_id,owner_id) GROUP BY r.contest_id,r.owner_id)
 SELECT totals.*,rank() OVER(PARTITION BY contest_id ORDER BY points DESC,penalty) AS rank FROM totals;
COMMIT;
