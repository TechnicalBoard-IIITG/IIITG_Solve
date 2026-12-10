CREATE TABLE finalist_reviews (
 snapshot_id uuid NOT NULL REFERENCES championship_snapshots,recipient uuid NOT NULL REFERENCES users,
 reviewer uuid NOT NULL REFERENCES users,note text NOT NULL CHECK(length(trim(note)) BETWEEN 1 AND 500),
 PRIMARY KEY(snapshot_id,recipient),CHECK(recipient<>reviewer)
);
CREATE TABLE rehearsal_approvals (
 snapshot_id uuid NOT NULL REFERENCES championship_snapshots,recipient uuid NOT NULL REFERENCES users,
 approver uuid NOT NULL REFERENCES users,amount_paise bigint NOT NULL CHECK(amount_paise>0),
 PRIMARY KEY(snapshot_id,recipient,approver),CHECK(recipient<>approver)
);
CREATE TABLE rehearsal_payouts (
 month date NOT NULL,division text NOT NULL,snapshot_id uuid NOT NULL REFERENCES championship_snapshots,
 recipient uuid NOT NULL REFERENCES users, amount_paise bigint NOT NULL CHECK(amount_paise>0),
 external_reference text NOT NULL UNIQUE CHECK(length(trim(external_reference)) BETWEEN 1 AND 100),
 recorded_by uuid NOT NULL REFERENCES users,recorded_at timestamptz NOT NULL DEFAULT now(),
 PRIMARY KEY(month,division,recipient), CHECK(recipient<>recorded_by)
);
CREATE FUNCTION lock_rehearsal_policy() RETURNS void LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog,public,pg_temp AS $$
BEGIN LOCK TABLE rehearsal_prize_policy IN SHARE MODE; END $$;
REVOKE ALL ON FUNCTION lock_rehearsal_policy() FROM PUBLIC;
