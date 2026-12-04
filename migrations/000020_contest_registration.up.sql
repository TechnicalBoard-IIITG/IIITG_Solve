BEGIN;
ALTER TABLE contests ADD UNIQUE(id,policy_id);
CREATE TABLE contest_registrations (
 contest_id uuid NOT NULL, owner_id uuid NOT NULL REFERENCES users, policy_id uuid NOT NULL,
 accepted_at timestamptz NOT NULL DEFAULT clock_timestamp(), PRIMARY KEY(contest_id,owner_id),
 FOREIGN KEY(contest_id,policy_id) REFERENCES contests(id,policy_id)
);
COMMIT;
