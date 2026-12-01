BEGIN;
CREATE TABLE student_roster (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
 email text NOT NULL UNIQUE CHECK (email = lower(email) AND email ~ '^[^@[:space:]]+@iiitg[.]ac[.]in$'),
 roll_number text NOT NULL UNIQUE CHECK (btrim(roll_number) <> ''),
 active boolean NOT NULL,
 verified_at timestamptz NOT NULL DEFAULT now()
);
CREATE TABLE roster_years (
 roster_id uuid NOT NULL REFERENCES student_roster,
 effective_month date NOT NULL CHECK (extract(day FROM effective_month)=1),
 study_year smallint NOT NULL CHECK (study_year BETWEEN 1 AND 4),
 PRIMARY KEY(roster_id,effective_month)
);
COMMIT;
