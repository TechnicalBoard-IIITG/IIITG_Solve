-- Compare every accepted owner/target pair with its adjusted award in one snapshot.
WITH event AS (SELECT * FROM event_operations WHERE id=$1),
targets AS (
 SELECT x.target_id,coalesce(slot.points,p.points) AS points
 FROM event_targets x LEFT JOIN contest_slots slot ON slot.id=x.target_id
 LEFT JOIN daily_events d ON d.id=x.target_id LEFT JOIN daily_policies p ON p.id=d.policy_id
 WHERE x.event_id=$1
), receipts AS (
 SELECT s.id,s.owner_id,t.target_id,t.points,s.state FROM submissions s JOIN targets t ON t.target_id=s.event_id
), expected AS (
 SELECT DISTINCT owner_id,target_id,points FROM receipts
 WHERE state='AC' AND (SELECT state FROM event)<>'cancelled'
), awards AS (
 SELECT n.owner_id,n.target_id,n.points FROM championship_net n JOIN targets t USING(target_id)
), cases AS (
 SELECT c.state,r.owner_id,r.target_id FROM receipts r JOIN integrity_cases c ON c.submission_id=r.id
), totals AS (
 SELECT count(*) FILTER (WHERE coalesce(a.points,0)<>coalesce(e.points,0)) AS mismatches,
 coalesce(sum(a.points),0) AS ledger_points,
 coalesce(sum(a.points) FILTER (WHERE NOT EXISTS (
 SELECT FROM cases c WHERE c.owner_id=a.owner_id AND c.target_id=a.target_id
 AND c.state IN ('disqualified','upheld'))),0) AS eligible_points
 FROM expected e FULL JOIN awards a USING(owner_id,target_id)
), report AS (
 SELECT e.id,e.kind,e.division,e.local_date,e.state,e.revision,now() AS checked_at,
 (SELECT count(*) FROM targets) AS problems,
 (SELECT count(*) FROM receipts) AS receipts,
 (SELECT count(*) FROM receipts WHERE state='queued') AS queued,
 (SELECT count(*) FROM receipts WHERE state='IE') AS judge_errors,
 (SELECT count(*) FROM cases WHERE state NOT IN ('cleared','upheld','overturned','disqualified')) AS open_cases,
 (SELECT count(*) FROM expected) AS solves,t.*
 FROM event e CROSS JOIN totals t
)
SELECT to_jsonb(r) || jsonb_build_object('reconciled',
 state='closed' AND problems=CASE kind WHEN 'contest' THEN 4 ELSE 1 END
 AND queued=0 AND judge_errors=0 AND open_cases=0 AND mismatches=0)
FROM report r
