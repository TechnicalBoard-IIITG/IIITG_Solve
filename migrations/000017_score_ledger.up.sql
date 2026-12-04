BEGIN;
ALTER TABLE users ADD COLUMN competitor_number bigint GENERATED ALWAYS AS IDENTITY UNIQUE;
ALTER TABLE submissions ADD UNIQUE (id, owner_id, event_id);
CREATE TABLE daily_solves (
 owner_id uuid NOT NULL, event_id uuid NOT NULL, first_submission_id uuid NOT NULL,
 first_received_at timestamptz NOT NULL, PRIMARY KEY(owner_id,event_id),
 FOREIGN KEY(first_submission_id,owner_id,event_id) REFERENCES submissions(id,owner_id,event_id)
);
CREATE TABLE score_ledger (
 id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
 owner_id uuid NOT NULL, event_id uuid NOT NULL, division text NOT NULL,
 month date NOT NULL CHECK(extract(day FROM month)=1),
 points integer NOT NULL CHECK(points>0), recorded_at timestamptz NOT NULL DEFAULT now(),
 UNIQUE(owner_id,event_id),
 FOREIGN KEY(owner_id,event_id) REFERENCES daily_solves,
 FOREIGN KEY(event_id,division) REFERENCES daily_events(id,division)
);
CREATE INDEX score_month_division ON score_ledger(month,division,owner_id);
COMMIT;
