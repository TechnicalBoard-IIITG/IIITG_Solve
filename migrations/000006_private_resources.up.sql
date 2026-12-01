BEGIN;
CREATE TABLE problem_drafts (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(), author_id uuid NOT NULL REFERENCES users,
 statement text NOT NULL CHECK (length(statement) BETWEEN 1 AND 3000)
);
CREATE TABLE draft_reviews (
 draft_id uuid PRIMARY KEY REFERENCES problem_drafts, reviewer_id uuid NOT NULL REFERENCES users,
 reviewed_at timestamptz NOT NULL DEFAULT now()
);
CREATE TABLE submission_sources (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(), owner_id uuid NOT NULL REFERENCES users,
 source_code text NOT NULL
);
COMMIT;
