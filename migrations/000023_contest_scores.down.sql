BEGIN;
DROP VIEW contest_standings,contest_solve_scores;
DROP TRIGGER contest_acceptance ON submissions;
DROP FUNCTION award_contest_solve();
DROP INDEX contest_attempt_order;
DROP TABLE contest_awards;
COMMIT;
