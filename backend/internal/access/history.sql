WITH awards AS (
 SELECT n.points,e.local_date,n.month FROM championship_net n JOIN event_targets t ON t.target_id=n.target_id
 JOIN event_operations e ON e.id=t.event_id WHERE n.owner_id=$1 AND n.points>0
 AND NOT EXISTS (SELECT FROM integrity_cases c JOIN submissions s ON s.id=c.submission_id
 WHERE s.owner_id=n.owner_id AND s.event_id=n.target_id AND c.state IN ('disqualified','upheld'))
), days AS (SELECT DISTINCT local_date FROM awards),
streaks AS (SELECT max(local_date) AS last_day,count(*) AS length FROM
 (SELECT local_date,local_date-(row_number() OVER (ORDER BY local_date))::integer AS grp FROM days) d GROUP BY grp),
attempts AS (
 SELECT id,event_id AS target_id,coalesce(submitted_version,version_id) AS version_id,received_at,language,state,'ranked' AS mode
 FROM submissions WHERE owner_id=$1
 UNION ALL SELECT id,target_id,version_id,received_at,language,state,'practice' FROM practice_submissions WHERE owner_id=$1
), history AS (
 SELECT a.id,a.target_id,v.title,a.received_at,a.language,a.state,a.mode FROM attempts a JOIN problem_versions v ON v.id=a.version_id
 WHERE a.received_at >= $2::date::timestamp AT TIME ZONE 'Asia/Kolkata'
 AND a.received_at < ($2::date+interval '1 month') AT TIME ZONE 'Asia/Kolkata'
)
SELECT json_build_object('points',coalesce((SELECT sum(points) FROM awards WHERE month=$2::date),0),
 'current_streak',coalesce((SELECT max(length) FROM streaks WHERE last_day>=(now() AT TIME ZONE 'Asia/Kolkata')::date-1),0),
 'best_streak',coalesce((SELECT max(length) FROM streaks),0),
 'attempts',coalesce((SELECT json_agg(h ORDER BY received_at DESC,id) FROM history h),'[]'))
