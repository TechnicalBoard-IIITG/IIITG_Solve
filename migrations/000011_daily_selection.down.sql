BEGIN;
DROP FUNCTION daily_candidates(uuid,boolean);
DROP TABLE daily_assignments,daily_reserves;
ALTER TABLE problem_versions DROP CONSTRAINT version_draft_division;
COMMIT;
