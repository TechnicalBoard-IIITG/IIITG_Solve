CREATE TABLE contest_questions (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(), contest_id uuid NOT NULL, owner_id uuid NOT NULL,
 question text NOT NULL CHECK(length(trim(question)) BETWEEN 1 AND 500),
 created_at timestamptz NOT NULL DEFAULT now(), answer text CHECK(length(trim(answer)) BETWEEN 1 AND 1000),
 answered_by uuid REFERENCES users, CHECK((answer IS NULL)=(answered_by IS NULL)),
 FOREIGN KEY(contest_id,owner_id) REFERENCES contest_registrations
);
