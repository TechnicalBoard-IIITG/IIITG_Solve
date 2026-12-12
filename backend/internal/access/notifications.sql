WITH visible_contests AS MATERIALIZED (
 SELECT c.id, c.local_date, c.opens_at, c.closes_at
 FROM contests c
 WHERE c.incident_state='normal' AND c.opens_at <= now()+interval '7 days'
 AND c.closes_at > now()-interval '7 days' AND c.division=contest_division($1,c.opens_at)
), feed(id,kind,title,body,link,at) AS (
 SELECT id,'announcement',title,body,NULL::text,publish_at FROM announcements
 WHERE publish_at <= now() AND now() < expires_at
 AND (division IS NULL OR division=monthly_division($1,now()))
 UNION ALL
 SELECT id,'daily','Daily problem is open','Submit before the deadline.','/daily/'||id,closes_at
 FROM daily_events WHERE state='open' AND incident_state='normal' AND opens_at<=now() AND now()<closes_at
 AND division=monthly_division($1,opens_at)
 UNION ALL
 SELECT id,CASE WHEN now()<opens_at THEN 'upcoming' ELSE 'contest' END,
 CASE WHEN now()<opens_at THEN 'Upcoming Sunday contest' ELSE 'Sunday contest is open' END,
 CASE WHEN now()<opens_at THEN 'Registration is open.' ELSE 'The contest is in progress.' END,
 '/contests',CASE WHEN now()<opens_at THEN opens_at ELSE closes_at END
 FROM visible_contests WHERE now()<closes_at
 UNION ALL
 SELECT q.id,'clarification',q.question,q.answer,'/contests',q.created_at
 FROM visible_contests c JOIN contest_questions q ON q.contest_id=c.id
 JOIN contest_registrations r ON r.contest_id=c.id AND r.owner_id=$1
 WHERE q.answer IS NOT NULL AND now()>=c.opens_at
 UNION ALL
 SELECT id,'result','Sunday contest results','View the provisional standings for '||local_date||'.','/contests',closes_at
 FROM visible_contests WHERE closes_at<=now()
)
SELECT coalesce(json_agg(row_to_json(item) ORDER BY at DESC,kind,id),'[]')
FROM (SELECT * FROM feed ORDER BY at DESC,kind,id LIMIT 100) item
