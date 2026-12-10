CREATE VIEW championship_awards AS
 SELECT l.owner_id,l.event_id AS target_id,l.month,l.division,l.points AS original,0::bigint AS penalty,false AS contest
 FROM score_ledger l
 UNION ALL SELECT a.owner_id,a.slot_id,date_trunc('month',c.local_date)::date,c.division,a.points,
 coalesce((SELECT floor(extract(epoch FROM s.received_at-c.opens_at)/60)::bigint+p.wrong_minutes*
 (SELECT count(*) FROM submissions w WHERE w.owner_id=a.owner_id AND w.event_id=a.slot_id
 AND w.state IN ('WA','RE','TLE','MLE','OLE') AND (w.received_at,w.id)<(s.received_at,s.id))
 FROM submissions s WHERE s.owner_id=a.owner_id AND s.event_id=a.slot_id AND s.state='AC'
 ORDER BY s.received_at,s.id LIMIT 1),0),true
 FROM contest_awards a JOIN contest_slots x ON x.id=a.slot_id JOIN contests c ON c.id=x.contest_id
 JOIN contest_policies p ON p.id=c.policy_id;

CREATE VIEW championship_net AS
 SELECT a.*,a.original+coalesce((SELECT sum(delta) FROM score_adjustments
 WHERE owner_id=a.owner_id AND target_id=a.target_id),0) AS points,
 EXISTS(SELECT FROM submissions s JOIN event_targets x ON x.target_id=s.event_id JOIN event_operations e ON e.id=x.event_id
 WHERE s.owner_id=a.owner_id AND s.event_id=a.target_id AND s.state='AC' AND e.state<>'cancelled') AS accepted
 FROM championship_awards a;

CREATE FUNCTION championship_rows(period date, division_code text) RETURNS jsonb LANGUAGE sql STABLE AS $$
 WITH totals AS (SELECT n.owner_id,sum(points) AS points,sum(CASE WHEN contest THEN points ELSE 0 END) AS contest_points,
 sum(penalty) AS penalty_minutes,count(*) AS solves FROM championship_net n
 WHERE month=period AND division=division_code AND points>0
 AND NOT EXISTS(SELECT FROM integrity_cases c JOIN submissions s ON s.id=c.submission_id
 WHERE s.owner_id=n.owner_id AND s.event_id=n.target_id AND c.state IN ('disqualified','upheld'))
 GROUP BY n.owner_id), ranked AS (SELECT *,rank() OVER(ORDER BY points DESC,contest_points DESC,penalty_minutes) AS rank FROM totals)
 SELECT coalesce(jsonb_agg(to_jsonb(ranked) ORDER BY rank,owner_id),'[]') FROM ranked
$$;
