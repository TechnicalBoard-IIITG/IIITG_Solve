package replay

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

// Expire removes one eligible recording. Claiming first fences out readers,
// holds and uploads before any object is deleted. Failed deletions can be
// retried after the claim cools down.
func Expire(ctx context.Context, db *sql.DB, days int, remove func(context.Context, string) error) (bool, error) {
	id, err := claimExpired(ctx, db, days)
	if err != nil || id == "" {
		return false, err
	}
	if err := remove(ctx, id); err != nil {
		return false, fmt.Errorf("remove replay objects for %s: %w", id, err)
	}

	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return false, err
	}
	defer tx.Rollback()
	err = tx.QueryRowContext(ctx, `UPDATE replay_sessions SET purged_at=clock_timestamp(),
 models=convert_to('{}','UTF8'),stored_bytes=0 WHERE id=$1 AND purged_at IS NULL RETURNING id`, id).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if _, err := tx.ExecContext(ctx, "DELETE FROM replay_batches WHERE session_id=$1", id); err != nil {
		return false, err
	}
	if _, err := tx.ExecContext(ctx, "DELETE FROM replay_markers WHERE session_id=$1", id); err != nil {
		return false, err
	}
	if _, err := tx.ExecContext(ctx, "DELETE FROM replay_checkpoints WHERE session_id=$1", id); err != nil {
		return false, err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO audit_logs(request_id,action,target_type,target_id,before_state,after_state,reason)
 VALUES(gen_random_uuid(),'replay.purge','replay_session',$1,'purging','expired','retention_expiry')`, id)
	if err != nil {
		return false, err
	}
	return true, tx.Commit()
}

func claimExpired(ctx context.Context, db *sql.DB, days int) (string, error) {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return "", err
	}
	defer tx.Rollback()

	var id string
	err = tx.QueryRowContext(ctx, `SELECT r.id FROM replay_sessions r
 WHERE r.purged_at IS NULL AND (
  r.purge_started_at < clock_timestamp()-interval '1 minute' OR (
   r.purge_started_at IS NULL AND EXISTS (
    SELECT FROM event_targets x JOIN event_operations e ON e.id=x.event_id
    WHERE x.target_id=r.target_id AND greatest(e.closes_at,r.started_at) <= now()-make_interval(days=>$1)
   )
  )
 ) AND NOT EXISTS(SELECT FROM replay_holds h WHERE h.session_id=r.id)
 ORDER BY r.purge_started_at NULLS LAST,r.started_at,r.id LIMIT 1 FOR NO KEY UPDATE OF r SKIP LOCKED`, days).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", err
	}

	// Recheck with a fresh snapshot after locking, in case a hold committed
	// between the candidate query's snapshot and its acquisition of the lock.
	err = tx.QueryRowContext(ctx, `UPDATE replay_sessions r SET purge_started_at=clock_timestamp()
 WHERE id=$1 AND NOT EXISTS(SELECT FROM replay_holds h WHERE h.session_id=r.id)
 RETURNING id`, id).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	return id, tx.Commit()
}
