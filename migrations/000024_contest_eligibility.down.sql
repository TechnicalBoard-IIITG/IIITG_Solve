BEGIN;
DROP TRIGGER freeze_contest_policy ON contest_policies;
DROP FUNCTION freeze_contest_policy(),contest_division(uuid,timestamptz);
COMMIT;
