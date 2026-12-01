BEGIN;
CREATE TABLE role_changes (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(), proposer_id uuid NOT NULL REFERENCES users,
 target_id uuid NOT NULL REFERENCES users, role text NOT NULL REFERENCES roles,
 grant_role boolean NOT NULL, reason text NOT NULL CHECK(reason IN ('staff_assignment','rotation','access_review')),
 state text NOT NULL DEFAULT 'pending' CHECK(state IN ('pending','approved','rejected','cancelled')),
 reviewer_id uuid REFERENCES users, created_at timestamptz NOT NULL DEFAULT now(),
 CHECK(proposer_id<>target_id),
 CHECK(reviewer_id<>proposer_id AND reviewer_id<>target_id),
 CHECK((state IN ('approved','rejected'))=(reviewer_id IS NOT NULL))
);
CREATE UNIQUE INDEX one_pending_change ON role_changes(target_id,role) WHERE state='pending';
CREATE INDEX draft_exposure_audit ON audit_logs(target_id,actor_id) WHERE target_type='draft';
CREATE VIEW draft_conflicts AS SELECT target_id AS draft_id, actor_id AS user_id,
 min(occurred_at) AS first_access FROM audit_logs WHERE target_type='draft'
 AND action IN ('draft.create','draft.read','draft.review') GROUP BY target_id,actor_id;

-- Operator-only, once per installation. The application login cannot run this function.
CREATE FUNCTION bootstrap_staff(first_email text, second_email text) RETURNS void
LANGUAGE plpgsql AS $$
DECLARE ids uuid[]; person uuid; req uuid:=gen_random_uuid();
BEGIN
 PERFORM pg_advisory_xact_lock(240401);
 IF EXISTS(SELECT FROM user_roles) OR EXISTS(SELECT FROM audit_logs WHERE action='role.bootstrap')
 THEN RAISE EXCEPTION 'staff already initialised'; END IF;
 SELECT array_agg(u.id) INTO ids FROM users u JOIN student_roster r USING(email)
 WHERE r.active AND u.email IN (lower(first_email),lower(second_email));
 IF cardinality(ids) IS DISTINCT FROM 2 THEN RAISE EXCEPTION 'two distinct active verified accounts required'; END IF;
 FOREACH person IN ARRAY ids LOOP
  INSERT INTO user_roles VALUES(person,'super_admin');
  DELETE FROM sessions WHERE user_id=person;
  INSERT INTO audit_logs(request_id,action,target_type,target_id,before_state,after_state,reason)
  VALUES(req,'role.bootstrap','user',person,'absent','super_admin','operator_bootstrap');
 END LOOP;
END; $$;
REVOKE ALL ON FUNCTION bootstrap_staff(text,text) FROM PUBLIC;
COMMIT;
