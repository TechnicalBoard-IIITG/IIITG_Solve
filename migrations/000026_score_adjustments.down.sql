BEGIN;
DROP FUNCTION lock_judging_event(uuid),cancel_event_awards(uuid);
DROP TRIGGER z_reconcile_verdict ON submissions;
DROP FUNCTION reconcile_verdict(),reconcile_award(uuid,uuid,text);
DROP VIEW daily_net_scores;
DROP TABLE score_adjustments;
ALTER TABLE submissions DROP CONSTRAINT submissions_state_check,ADD CHECK(state IN ('queued','AC','WA','CE','RE','TLE','MLE','OLE','IE'));
CREATE OR REPLACE VIEW contest_solve_scores AS
 SELECT a.owner_id,c.id AS contest_id,c.division,date_trunc('month',c.local_date)::date AS month,a.points,
 floor(extract(epoch FROM first_ac.received_at-c.opens_at)/60)::bigint +
 p.wrong_minutes*(SELECT count(*) FROM submissions w WHERE w.owner_id=a.owner_id AND w.contest_slot_id=a.slot_id
 AND w.state IN ('WA','RE','TLE','MLE','OLE') AND (w.received_at,w.id)<(first_ac.received_at,first_ac.id)) AS penalty
 FROM contest_awards a JOIN contest_slots x ON x.id=a.slot_id JOIN contests c ON c.id=x.contest_id
 JOIN contest_policies p ON p.id=c.policy_id
 CROSS JOIN LATERAL(SELECT s.received_at,s.id FROM submissions s WHERE s.owner_id=a.owner_id
 AND s.contest_slot_id=a.slot_id AND s.state='AC' ORDER BY received_at,id LIMIT 1)first_ac;
COMMIT;
