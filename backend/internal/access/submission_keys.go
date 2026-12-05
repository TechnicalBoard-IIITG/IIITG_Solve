package access

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"errors"
)

// Event IDs and keys have already been normalized; source cannot contain NUL.
func (in submissionInput) digest() []byte {
	sum := sha256.Sum256([]byte(in.EventID + "\x00" + in.Language + "\x00" + in.Source))
	return sum[:]
}

func priorReceipt(ctx context.Context, tx *sql.Tx, owner, key string, digest []byte) (*receipt, error) {
	// Serialize even the first pair of requests, before a unique row exists.
	if _, err := tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1,0))`, owner+":"+key); err != nil {
		return nil, err
	}
	var r receipt
	var prior []byte
	err := tx.QueryRowContext(ctx, `SELECT id,event_id,coalesce(submitted_version,version_id),received_at,state,request_digest FROM submissions
 WHERE owner_id=$1 AND idempotency_key=$2`, owner, key).Scan(&r.ID, &r.EventID, &r.VersionID, &r.ReceivedAt, &r.State, &prior)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if !bytes.Equal(prior, digest) {
		return nil, conflict
	}
	return &r, nil
}
