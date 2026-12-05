package access

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

type rankedTarget struct {
	version, digest, division string
	closes, membershipAt      time.Time
	contestSlot               *string
}

func targetAt(ctx context.Context, tx *sql.Tx, owner, id string, received *time.Time) (rankedTarget, error) {
	var t rankedTarget
	err := tx.QueryRowContext(ctx, `SELECT a.version_id,v.digest,e.division,e.closes_at,e.opens_at FROM daily_events e
 JOIN daily_assignments a ON a.event_id=e.id JOIN problem_versions v ON v.id=a.version_id
 WHERE e.id=$1 AND e.state='open' AND e.incident_state='normal' AND e.opens_at<=coalesce($3,statement_timestamp()) AND coalesce($3,statement_timestamp())<e.closes_at
 AND e.division=monthly_division($2,e.opens_at) FOR SHARE OF e`, id, owner, received).Scan(&t.version, &t.digest, &t.division, &t.closes, &t.membershipAt)
	if !errors.Is(err, sql.ErrNoRows) {
		return t, err
	}
	err = tx.QueryRowContext(ctx, `SELECT s.version_id,v.digest,c.division,c.closes_at,c.opens_at FROM contest_slots s
 JOIN contests c ON c.id=s.contest_id JOIN contest_registrations r ON r.contest_id=c.id
 JOIN problem_versions v ON v.id=s.version_id WHERE s.id=$1 AND c.incident_state='normal' AND r.owner_id=$2 AND r.accepted_at<=coalesce($3,statement_timestamp())
 AND c.opens_at<=coalesce($3,statement_timestamp()) AND coalesce($3,statement_timestamp())<c.closes_at
 AND c.division=monthly_division($2,c.opens_at) FOR SHARE OF c`, id, owner, received).Scan(&t.version, &t.digest, &t.division, &t.closes, &t.membershipAt)
	if errors.Is(err, sql.ErrNoRows) {
		return t, missing
	}
	t.contestSlot = &id
	return t, err
}
