BEGIN;
DROP TRIGGER judge_first_lease ON submission_outbox;
DROP FUNCTION record_queue_wait();
DROP TABLE judge_queue_wait;
COMMIT;
