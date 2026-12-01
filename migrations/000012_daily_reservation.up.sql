BEGIN;
CREATE TABLE daily_alerts (
 event_id uuid NOT NULL REFERENCES daily_events, kind text NOT NULL CHECK(kind IN ('pool_empty','missed_window')),
 raised_at timestamptz NOT NULL DEFAULT clock_timestamp(), resolved_at timestamptz, PRIMARY KEY(event_id,kind)
);
CREATE INDEX daily_open_alerts ON daily_alerts(raised_at) WHERE resolved_at IS NULL;

-- Callers serialise planning, release and manual actions using this transaction lock.
-- The explicit instant allows the database integration suite to exercise exact boundaries.
CREATE FUNCTION daily_plan_at(at_time timestamptz) RETURNS integer LANGUAGE plpgsql AS $$
DECLARE today date := (at_time AT TIME ZONE 'Asia/Kolkata')::date; slot record; picked uuid;
 changes integer:=0; req uuid:=gen_random_uuid();
BEGIN
 PERFORM pg_advisory_xact_lock(240601);
 INSERT INTO daily_events(division,local_date,policy_id,opens_at,closes_at)
 SELECT d.code,days.day,p.id,w.opens_at,w.closes_at FROM divisions d
 CROSS JOIN LATERAL (SELECT least(today,coalesce(max(local_date)+1,today)) AS first_day
   FROM daily_events WHERE division=d.code) start
 CROSS JOIN LATERAL (SELECT start.first_day+i AS day FROM generate_series(0,today+1-start.first_day) i) days
 CROSS JOIN LATERAL (SELECT id,duration_minutes FROM daily_policies WHERE division=d.code
   AND effective_date<=days.day ORDER BY effective_date DESC LIMIT 1) p
 CROSS JOIN LATERAL daily_window(days.day,p.duration_minutes) w
 ON CONFLICT(division,local_date) DO NOTHING;

 FOR slot IN SELECT e.id,e.division FROM daily_events e WHERE e.state='scheduled'
  AND e.closes_at>at_time AND e.local_date<=today+1 AND NOT EXISTS(SELECT FROM daily_assignments a WHERE a.event_id=e.id)
  ORDER BY e.local_date,e.division LOOP
  INSERT INTO daily_assignments(event_id,division,draft_id,version_id,method,algorithm,candidate_count)
  SELECT slot.id,c.division,c.draft_id,c.version_id,'weighted_random','topic-balance-v1',count(*) OVER()
  FROM daily_candidates(slot.id,false) c
  ORDER BY -ln(1-random())/c.weight LIMIT 1 RETURNING version_id INTO picked;
  IF FOUND THEN
   UPDATE daily_alerts SET resolved_at=clock_timestamp() WHERE event_id=slot.id AND resolved_at IS NULL;
   INSERT INTO audit_logs(request_id,action,target_type,target_id,before_state,after_state,reason)
   VALUES(req,'daily.reserve','daily_event',slot.id,'unassigned','reserved','weighted_draw');
   changes:=changes+1;
  ELSE
   INSERT INTO daily_alerts(event_id,kind) VALUES(slot.id,'pool_empty') ON CONFLICT DO NOTHING;
  END IF;
 END LOOP;
 RETURN changes;
END $$;
REVOKE ALL ON FUNCTION daily_plan_at(timestamptz) FROM PUBLIC;
CREATE FUNCTION daily_plan() RETURNS integer LANGUAGE plpgsql SECURITY DEFINER
 SET search_path=pg_catalog,public,pg_temp AS $$
BEGIN
 PERFORM pg_advisory_xact_lock(240601);
 RETURN daily_plan_at(clock_timestamp());
END $$;
REVOKE ALL ON FUNCTION daily_plan() FROM PUBLIC;
COMMIT;
