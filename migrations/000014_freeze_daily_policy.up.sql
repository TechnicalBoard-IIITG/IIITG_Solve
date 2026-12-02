BEGIN;
CREATE FUNCTION protect_daily_policy() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
 IF OLD.effective_date <= (clock_timestamp() AT TIME ZONE 'Asia/Kolkata')::date
    OR EXISTS(SELECT FROM daily_events WHERE policy_id=OLD.id) THEN
  RAISE EXCEPTION 'Active or scheduled daily policies are immutable; insert a new version';
 END IF;
 IF TG_OP='DELETE' THEN RETURN OLD; END IF;
 RETURN NEW;
END $$;
CREATE TRIGGER freeze_daily_policy BEFORE UPDATE OR DELETE ON daily_policies
 FOR EACH ROW EXECUTE FUNCTION protect_daily_policy();
COMMIT;
