BEGIN;
DROP TABLE score_ledger,daily_solves;
ALTER TABLE submissions DROP CONSTRAINT submissions_id_owner_id_event_id_key;
ALTER TABLE users DROP COLUMN competitor_number;
COMMIT;
