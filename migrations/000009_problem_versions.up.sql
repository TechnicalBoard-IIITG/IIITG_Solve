BEGIN;
CREATE TABLE problem_versions (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
 draft_id uuid NOT NULL REFERENCES problem_drafts,
 revision integer NOT NULL CHECK(revision>0), digest text NOT NULL CHECK(digest ~ '^[0-9a-f]{64}$'),
 title text NOT NULL, division text NOT NULL REFERENCES divisions(code), difficulty text NOT NULL,
 topics text[] NOT NULL, author_id uuid NOT NULL REFERENCES users, created_at timestamptz NOT NULL DEFAULT now(),
 UNIQUE(draft_id,revision), UNIQUE(draft_id,digest), UNIQUE(id,author_id)
);
CREATE TABLE problem_validations (
 version_id uuid PRIMARY KEY REFERENCES problem_versions, passed boolean NOT NULL,
 report jsonb NOT NULL, checked_at timestamptz NOT NULL DEFAULT now(), UNIQUE(version_id,passed)
);
CREATE TABLE problem_approvals (
 version_id uuid PRIMARY KEY, author_id uuid NOT NULL, reviewer_id uuid NOT NULL REFERENCES users,
 passed boolean NOT NULL DEFAULT true CHECK(passed), approved_at timestamptz NOT NULL DEFAULT now(),
 FOREIGN KEY(version_id,author_id) REFERENCES problem_versions(id,author_id),
 FOREIGN KEY(version_id,passed) REFERENCES problem_validations(version_id,passed),
 CHECK(author_id<>reviewer_id)
);
CREATE VIEW approved_problem_pool AS
 SELECT DISTINCT ON (v.draft_id) v.* FROM problem_versions v JOIN problem_approvals a ON a.version_id=v.id
 ORDER BY v.draft_id,v.revision DESC;
COMMIT;
