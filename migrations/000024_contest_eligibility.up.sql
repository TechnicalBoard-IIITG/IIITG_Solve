BEGIN;
-- Browsing next month's schedule must not freeze a future monthly membership.
CREATE FUNCTION contest_division(student uuid, starts timestamptz) RETURNS text LANGUAGE plpgsql AS $$
DECLARE period date:=date_trunc('month',starts AT TIME ZONE 'Asia/Kolkata')::date;
BEGIN
 IF period<=date_trunc('month',now() AT TIME ZONE 'Asia/Kolkata')::date THEN
  RETURN monthly_division(student,starts);
 END IF;
 RETURN (SELECT coalesce(d.code,CASE WHEN y.study_year=1 THEN 'junior' WHEN y.study_year IS NOT NULL THEN 'senior' END)
 FROM users u JOIN student_roster r ON r.email=u.email AND r.active
 LEFT JOIN memberships m ON m.user_id=u.id AND m.month=period LEFT JOIN divisions d ON d.id=m.division_id
 LEFT JOIN LATERAL(SELECT study_year FROM roster_years WHERE roster_id=r.id AND effective_month<=period
 ORDER BY effective_month DESC LIMIT 1)y ON true WHERE u.id=student);
END $$;
CREATE FUNCTION freeze_contest_policy() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
 IF EXISTS(SELECT FROM contests WHERE policy_id=OLD.id) THEN RAISE EXCEPTION 'Scheduled contest policy is immutable'; END IF;
 IF TG_OP='DELETE' THEN RETURN OLD; END IF;
 RETURN NEW;
END $$;
CREATE TRIGGER freeze_contest_policy BEFORE UPDATE OR DELETE ON contest_policies FOR EACH ROW EXECUTE FUNCTION freeze_contest_policy();
COMMIT;
