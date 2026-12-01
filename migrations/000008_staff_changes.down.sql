BEGIN;
DROP FUNCTION bootstrap_staff(text,text);
DROP VIEW draft_conflicts;
DROP INDEX draft_exposure_audit;
DROP TABLE role_changes;
COMMIT;
