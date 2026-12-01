CREATE TABLE audit_logs (
 id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
 request_id uuid NOT NULL, actor_id uuid REFERENCES users, action text NOT NULL,
 target_type text NOT NULL, target_id uuid NOT NULL, before_state text NOT NULL,
 after_state text NOT NULL, reason text NOT NULL, occurred_at timestamptz NOT NULL DEFAULT clock_timestamp()
);
