CREATE FUNCTION championship_blockers(period date, division_code text)
RETURNS TABLE(reason text) LANGUAGE sql STABLE AS $$
 WITH events AS (SELECT * FROM event_operations WHERE division=division_code AND
 local_date>=period AND local_date<period+interval '1 month'),
 receipts AS (SELECT s.id,s.state FROM submissions s JOIN event_targets x ON x.target_id=s.event_id
 JOIN events e ON e.id=x.event_id)
 SELECT 'month_open' WHERE period+interval '1 month'>now() AT TIME ZONE 'Asia/Kolkata'
 UNION ALL SELECT 'event_open' WHERE EXISTS(SELECT FROM events WHERE closes_at>now() AND state<>'cancelled')
 UNION ALL SELECT 'pending_judging' WHERE EXISTS(SELECT FROM receipts WHERE state='queued')
 UNION ALL SELECT 'unresolved_case' WHERE EXISTS(SELECT FROM integrity_cases c JOIN receipts r ON r.id=c.submission_id
 WHERE c.state NOT IN ('cleared','upheld','overturned','disqualified'))
$$;
