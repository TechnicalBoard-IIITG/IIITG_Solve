BEGIN;
CREATE TABLE daily_policies (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(), division text NOT NULL REFERENCES divisions(code),
 effective_date date NOT NULL, duration_minutes integer NOT NULL CHECK(duration_minutes BETWEEN 1 AND 1440),
 points integer NOT NULL CHECK(points>0), allowed_topics text[] NOT NULL DEFAULT '{}',
 easy_weight integer NOT NULL CHECK(easy_weight BETWEEN 0 AND 100),
 medium_weight integer NOT NULL CHECK(medium_weight BETWEEN 0 AND 100),
 hard_weight integer NOT NULL CHECK(hard_weight BETWEEN 0 AND 100),
 CHECK(easy_weight+medium_weight+hard_weight>0), UNIQUE(division,effective_date), UNIQUE(id,division)
);
-- Initial beta defaults. Future policies get new IDs; existing slots retain their policy.
INSERT INTO daily_policies(division,effective_date,duration_minutes,points,easy_weight,medium_weight,hard_weight)
 SELECT code,DATE '2000-01-01',1440,100,1,1,1 FROM divisions;
CREATE FUNCTION daily_window(day date, minutes integer)
RETURNS TABLE(opens_at timestamptz,closes_at timestamptz) LANGUAGE sql STABLE STRICT AS $$
 SELECT start_at,start_at+make_interval(mins=>minutes)
 FROM (SELECT day::timestamp AT TIME ZONE 'Asia/Kolkata' AS start_at) w
$$;
CREATE TABLE daily_events (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(), division text NOT NULL, local_date date NOT NULL,
 policy_id uuid NOT NULL, opens_at timestamptz NOT NULL, closes_at timestamptz NOT NULL,
 state text NOT NULL DEFAULT 'scheduled' CHECK(state IN ('scheduled','open','closed','cancelled','missed')),
 published_at timestamptz, CHECK(closes_at>opens_at),
 CHECK((state IN ('open','closed'))=(published_at IS NOT NULL)),
 UNIQUE(division,local_date), UNIQUE(id,division), FOREIGN KEY(policy_id,division) REFERENCES daily_policies(id,division)
);
CREATE INDEX daily_event_windows ON daily_events(state,opens_at,closes_at);
COMMIT;
