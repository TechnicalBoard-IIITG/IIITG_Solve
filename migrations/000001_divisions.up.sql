BEGIN;
CREATE TABLE divisions (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    code text NOT NULL UNIQUE,
    name text NOT NULL
);

INSERT INTO divisions (code, name) VALUES ('junior', 'Junior'), ('senior', 'Senior');
COMMIT;
