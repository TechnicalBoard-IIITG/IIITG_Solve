BEGIN;
CREATE TABLE memberships (
 user_id uuid NOT NULL REFERENCES users,
 month date NOT NULL CHECK (extract(day FROM month)=1),
 roster_id uuid NOT NULL REFERENCES student_roster,
 division_id uuid NOT NULL REFERENCES divisions,
 PRIMARY KEY(user_id,month)
);

-- Resolve the latest verified year effective at the start of the IST month.
-- The unique key preserves the first assignment across retries and promotions.
CREATE FUNCTION monthly_division(student uuid, instant timestamptz)
RETURNS text LANGUAGE plpgsql AS $$
DECLARE
 period date := date_trunc('month', instant AT TIME ZONE 'Asia/Kolkata')::date;
 roster uuid;
 assigned text;
BEGIN
 SELECT r.id INTO roster FROM student_roster r JOIN users u USING(email)
 WHERE u.id=student AND r.active FOR SHARE OF r;
 IF NOT FOUND THEN RETURN NULL; END IF;

 SELECT d.code INTO assigned FROM memberships m JOIN divisions d ON d.id=m.division_id
 WHERE m.user_id=student AND m.month=period;
 IF FOUND THEN RETURN assigned; END IF;

 INSERT INTO memberships(user_id,month,roster_id,division_id)
 SELECT student,period,roster,d.id FROM roster_years y JOIN divisions d
 ON d.code=CASE WHEN y.study_year=1 THEN 'junior' ELSE 'senior' END
 WHERE y.roster_id=roster AND y.effective_month<=period
 ORDER BY y.effective_month DESC LIMIT 1
 ON CONFLICT(user_id,month) DO NOTHING;

 SELECT d.code INTO assigned FROM memberships m JOIN divisions d ON d.id=m.division_id
 WHERE m.user_id=student AND m.month=period;
 RETURN assigned;
END;
$$;
COMMIT;
