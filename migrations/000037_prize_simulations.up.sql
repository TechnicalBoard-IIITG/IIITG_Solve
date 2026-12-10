-- Operator-provisioned rehearsal amounts only. The beta has no funded awards.
CREATE TABLE rehearsal_prize_policy (
 month date NOT NULL CHECK(extract(day FROM month)=1), division text NOT NULL REFERENCES divisions(code),
 place integer NOT NULL CHECK(place>0),paise integer NOT NULL CHECK(paise>0),
 PRIMARY KEY(month,division,place)
);
CREATE FUNCTION championship_conflict(period date, division_code text, person uuid) RETURNS boolean LANGUAGE sql STABLE AS $$
 SELECT EXISTS(SELECT FROM event_operations e JOIN event_targets x ON x.event_id=e.id
 JOIN draft_conflicts d ON d.draft_id=x.draft_id WHERE e.division=division_code
 AND date_trunc('month',e.local_date)::date=period AND d.user_id=person AND d.first_access<e.opens_at)
$$;
CREATE VIEW rehearsal_allocations AS
 WITH candidates AS (SELECT s.id AS snapshot_id,s.month,s.division,r.*,
 championship_conflict(s.month,s.division,r.owner_id) AS conflicted FROM championship_snapshots s
 CROSS JOIN LATERAL jsonb_to_recordset(s.rows) r(owner_id uuid,rank bigint)),
 ties AS (SELECT *,count(*) OVER(PARTITION BY snapshot_id,rank) AS tied FROM candidates)
 SELECT t.*,CASE WHEN NOT conflicted AND pool%tied=0 THEN pool/tied END AS amount_paise,pool%tied<>0 AS requires_tie_decision
 FROM ties t CROSS JOIN LATERAL(SELECT sum(paise) AS pool FROM rehearsal_prize_policy p
 WHERE p.month=t.month AND p.division=t.division AND p.place>=t.rank AND p.place<t.rank+t.tied) policy
 WHERE pool>0;
