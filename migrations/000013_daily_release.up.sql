BEGIN;
CREATE FUNCTION daily_release_at(at_time timestamptz) RETURNS integer LANGUAGE plpgsql AS $$
DECLARE changed record; total integer:=0; req uuid:=gen_random_uuid();
BEGIN
 PERFORM pg_advisory_xact_lock(240601);
 FOR changed IN
  UPDATE daily_events e SET
   state=CASE WHEN closes_at<=at_time THEN CASE WHEN published_at IS NULL THEN 'missed' ELSE 'closed' END ELSE 'open' END,
   published_at=CASE WHEN closes_at>at_time THEN at_time ELSE published_at END
  WHERE (state IN ('scheduled','open') AND closes_at<=at_time)
    OR (state='scheduled' AND opens_at<=at_time AND closes_at>at_time
        AND EXISTS(SELECT FROM daily_assignments a WHERE a.event_id=e.id))
  RETURNING id,state
 LOOP
  IF changed.state='missed' THEN
   UPDATE daily_alerts SET resolved_at=at_time WHERE event_id=changed.id AND resolved_at IS NULL;
   INSERT INTO daily_alerts(event_id,kind) VALUES(changed.id,'missed_window') ON CONFLICT DO NOTHING;
  END IF;
  INSERT INTO audit_logs(request_id,action,target_type,target_id,before_state,after_state,reason)
   VALUES(req,'daily.transition','daily_event',changed.id,CASE WHEN changed.state='closed' THEN 'open' ELSE 'scheduled' END,changed.state,'event_window');
  total:=total+1;
 END LOOP;
 RETURN total;
END $$;
REVOKE ALL ON FUNCTION daily_release_at(timestamptz) FROM PUBLIC;
CREATE FUNCTION daily_release() RETURNS integer LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog,public,pg_temp AS $$
BEGIN
 PERFORM pg_advisory_xact_lock(240601);
 RETURN daily_release_at(clock_timestamp());
END $$;
REVOKE ALL ON FUNCTION daily_release() FROM PUBLIC;
COMMIT;
