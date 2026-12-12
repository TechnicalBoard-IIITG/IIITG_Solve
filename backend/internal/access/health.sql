WITH jobs AS (
 SELECT submission_id AS id,CASE WHEN practice_id IS NULL THEN 'ranked' ELSE 'practice' END AS mode,
 attempts,CASE WHEN lease_until<=now() THEN 'expired lease'
 WHEN lease_until IS NULL AND available_at<=now()-interval '5 minutes' THEN 'waiting over five minutes' END AS issue,
 coalesce(lease_until,available_at) AS since FROM submission_outbox
), releases AS (
 SELECT e.division,e.local_date,CASE WHEN e.state='missed' THEN 'missed window' ELSE 'release overdue' END AS issue
 FROM daily_events e WHERE e.incident_state='normal' AND (e.state='missed' OR (e.state='scheduled' AND e.opens_at<=now()))
 UNION ALL SELECT d.code,(now() AT TIME ZONE 'Asia/Kolkata')::date,'missing daily slot' FROM divisions d
 WHERE NOT EXISTS(SELECT FROM daily_events e WHERE e.division=d.code AND e.local_date=(now() AT TIME ZONE 'Asia/Kolkata')::date)
), latency AS (
 SELECT percentile_disc(0.95) WITHIN GROUP (ORDER BY wait_ms) AS p95_ms
 FROM judge_queue_wait WHERE claimed_at >= now()-interval '15 minutes'
), failed AS (
 SELECT id,'ranked' AS mode,received_at FROM submissions WHERE state='IE'
 UNION ALL SELECT id,'practice',received_at FROM practice_submissions WHERE state='IE'
 ORDER BY received_at DESC,id LIMIT 50
)
SELECT json_build_object('queue_p95_ms',p95_ms,'queue_alert',
 coalesce(p95_ms>=30000,false) OR EXISTS(
 SELECT FROM submission_outbox WHERE available_at<=now()-interval '30 seconds' AND lease_until IS NULL),
 'worker',CASE WHEN worker_seen IS NULL THEN 'unknown' WHEN worker_seen<now()-interval '1 minute' THEN 'stale' ELSE worker_mode END,
 'worker_seen',worker_seen,'scheduler',CASE WHEN scheduler_seen IS NULL THEN 'unknown' WHEN scheduler_seen<now()-interval '1 minute' THEN 'stale'
 WHEN scheduler_ok THEN 'healthy' ELSE 'failed' END,'scheduler_seen',scheduler_seen,'replay_failures',replay_failures,'last_replay_failure',last_replay_failure,
 'failed_jobs',coalesce((SELECT json_agg(f ORDER BY received_at DESC,id) FROM failed f),'[]'),'checked_at',now(),'queued',(SELECT count(*) FROM jobs),
 'jobs',coalesce((SELECT json_agg(j ORDER BY since,id) FROM jobs j WHERE issue IS NOT NULL),'[]'),
 'releases',coalesce((SELECT json_agg(r ORDER BY local_date DESC,division) FROM releases r),'[]')) FROM operational_health CROSS JOIN latency
