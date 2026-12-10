CREATE TABLE integrity_cases (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
 submission_id uuid NOT NULL UNIQUE REFERENCES submissions,
 opened_by uuid NOT NULL REFERENCES users,
 reason text NOT NULL CHECK(length(trim(reason)) BETWEEN 1 AND 500),
 state text NOT NULL DEFAULT 'review',
 opened_at timestamptz NOT NULL DEFAULT now()
);
CREATE TABLE integrity_entries (
 id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
 case_id uuid NOT NULL REFERENCES integrity_cases,
 actor_id uuid NOT NULL REFERENCES users,
 kind text NOT NULL,
 note text NOT NULL CHECK(length(trim(note)) BETWEEN 1 AND 500),
 created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX integrity_entries_case ON integrity_entries(case_id,id);
