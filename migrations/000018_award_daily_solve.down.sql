BEGIN;
DROP TRIGGER daily_acceptance ON submissions;
DROP FUNCTION score_daily_verdict(),record_daily_acceptance(submissions);
COMMIT;
