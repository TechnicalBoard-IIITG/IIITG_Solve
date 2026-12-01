BEGIN;
DROP FUNCTION daily_plan(),daily_plan_at(timestamptz);
DROP TABLE daily_alerts;
COMMIT;
