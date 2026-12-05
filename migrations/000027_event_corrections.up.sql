BEGIN;
CREATE TABLE target_corrections (
 target_id uuid NOT NULL, revision integer NOT NULL, before_version uuid NOT NULL REFERENCES problem_approvals(version_id),
 after_version uuid NOT NULL REFERENCES problem_approvals(version_id), CHECK(before_version<>after_version),
 PRIMARY KEY(target_id,revision)
);
CREATE VIEW active_event_targets AS SELECT t.*,
 coalesce((SELECT after_version FROM target_corrections WHERE target_id=t.target_id ORDER BY revision DESC LIMIT 1),t.version_id) AS active_version
 FROM event_targets t;
ALTER TABLE submissions ADD COLUMN submitted_version uuid REFERENCES problem_approvals(version_id),
 ADD COLUMN evaluation_version uuid REFERENCES problem_approvals(version_id);
COMMIT;
