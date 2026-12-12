-- Stop the fixture scheduler and workers before running this exercise.
BEGIN;
DO $$
BEGIN
 IF current_database() !~ '^iiitgsolve_bench_' OR
    EXISTS(SELECT FROM users WHERE email !~ '^bench-[0-9]+@iiitg[.]ac[.]in$') OR
    NOT EXISTS(SELECT FROM contest_awards) OR EXISTS(SELECT FROM submission_outbox)
 THEN RAISE EXCEPTION 'Requires a drained synthetic contest benchmark'; END IF;
END $$;
SELECT queue_event_rejudge(contest_id,id) FROM contest_slots
 WHERE division='junior' AND position=1;
INSERT INTO daily_events(division,local_date,policy_id,opens_at,closes_at)
 SELECT 'junior',(now() AT TIME ZONE 'Asia/Kolkata')::date-1,id,now()-interval '25 hours',now()-interval '1 hour'
 FROM daily_policies WHERE division='junior' ORDER BY effective_date LIMIT 1;
COMMIT;
