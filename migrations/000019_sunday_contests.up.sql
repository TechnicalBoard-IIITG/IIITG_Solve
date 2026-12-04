BEGIN;
CREATE TABLE contest_policies (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(), effective_date date UNIQUE NOT NULL,
 start_time time NOT NULL, duration_minutes integer NOT NULL CHECK(duration_minutes>0),
 slot_points integer[] NOT NULL CHECK(cardinality(slot_points)=4 AND 0<ALL(slot_points)),
 wrong_minutes integer NOT NULL CHECK(wrong_minutes>=0), rules text NOT NULL
);
INSERT INTO contest_policies(effective_date,start_time,duration_minutes,slot_points,wrong_minutes,rules)
 VALUES('2000-01-01','20:00',90,ARRAY[100,200,300,400],20,
 'Solve independently. AI assistance and sharing solutions are prohibited. Only submissions received before close count. Each problem scores once. Penalty includes elapsed minutes to the first accepted submission and 20 minutes per earlier wrong attempt. Compilation and judge errors are excluded.');
CREATE TABLE contests (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(), division text NOT NULL REFERENCES divisions(code),
 local_date date NOT NULL CHECK(extract(isodow FROM local_date)=7),
 policy_id uuid NOT NULL REFERENCES contest_policies, opens_at timestamptz NOT NULL, closes_at timestamptz NOT NULL,
 CHECK(closes_at>opens_at), UNIQUE(division,local_date), UNIQUE(id,division)
);
CREATE TABLE contest_slots (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(), contest_id uuid NOT NULL, division text NOT NULL,
 position integer NOT NULL CHECK(position BETWEEN 1 AND 4), points integer NOT NULL CHECK(points>0),
 draft_id uuid NOT NULL UNIQUE, version_id uuid NOT NULL REFERENCES problem_approvals(version_id),
 UNIQUE(contest_id,position), UNIQUE(id,version_id),
 FOREIGN KEY(contest_id,division) REFERENCES contests(id,division),
 FOREIGN KEY(version_id,draft_id,division) REFERENCES problem_versions(id,draft_id,division)
);
CREATE OR REPLACE VIEW approved_problem_pool AS
 SELECT DISTINCT ON (v.draft_id) v.* FROM problem_versions v JOIN problem_approvals a ON a.version_id=v.id
 WHERE NOT EXISTS(SELECT FROM contest_slots x WHERE x.draft_id=v.draft_id)
 ORDER BY v.draft_id,v.revision DESC;
COMMIT;
