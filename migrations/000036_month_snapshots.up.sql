CREATE TABLE championship_snapshots (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(), month date NOT NULL CHECK(extract(day FROM month)=1),
 division text NOT NULL REFERENCES divisions(code), version integer NOT NULL CHECK(version>0),
 rows jsonb NOT NULL, created_by uuid NOT NULL REFERENCES users, created_at timestamptz NOT NULL DEFAULT now(),
 UNIQUE(month,division,version)
);
CREATE FUNCTION lock_championship_inputs() RETURNS void LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog,public,pg_temp AS $$
BEGIN
 LOCK TABLE daily_events,contests,submissions,integrity_cases,integrity_entries,score_ledger,contest_awards,score_adjustments IN SHARE MODE;
END $$;
REVOKE ALL ON FUNCTION lock_championship_inputs() FROM PUBLIC;

CREATE FUNCTION championship_balanced(period date,division_code text) RETURNS boolean LANGUAGE sql STABLE AS $$
 SELECT NOT EXISTS(SELECT FROM championship_net WHERE month=period AND division=division_code
 AND points<>CASE WHEN accepted THEN original ELSE 0 END)
 AND NOT EXISTS(SELECT FROM submissions s JOIN event_targets x ON x.target_id=s.event_id
 JOIN event_operations e ON e.id=x.event_id WHERE s.state='AC' AND e.state<>'cancelled'
 AND e.division=division_code AND date_trunc('month',e.local_date)::date=period
 AND NOT EXISTS(SELECT FROM championship_awards a WHERE a.target_id=s.event_id AND a.owner_id=s.owner_id))
$$;
