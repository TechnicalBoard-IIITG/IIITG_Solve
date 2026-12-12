// Package access enforces staff permissions and resource ownership in PostgreSQL transactions.
package access

import (
	"context"
	"database/sql"
	"errors"
	"iiitgsolve/backend/internal/problems"
)

var (
	unavailable = errors.New("session unavailable")
	forbidden   = errors.New("permission denied")
	missing     = errors.New("resource unavailable")
	invalid     = errors.New("invalid request")
	conflict    = errors.New("change conflicts with current state")
)

type Service struct {
	ClosedBeta   bool
	MockRunURL   string
	ValidatorURL string
	DB           *sql.DB
	Store        *problems.Store
}
type actor struct{ id, requestID string }
type operation func(context.Context, *sql.Tx, actor) (any, error)

// Role changes hold the exclusive form of this lock until commit. Other
// operations therefore see one consistent set of grants through their writes.
func (s Service) run(ctx context.Context, session []byte, permission string, roleChange bool, op operation) (any, error) {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	lock := "SELECT pg_advisory_xact_lock_shared(240401)"
	if roleChange {
		lock = "SELECT pg_advisory_xact_lock(240401)"
	}
	if _, err = tx.ExecContext(ctx, lock); err != nil {
		return nil, err
	}
	var a actor
	err = tx.QueryRowContext(ctx, `SELECT u.id,gen_random_uuid() FROM sessions s JOIN users u ON u.id=s.user_id
 JOIN student_roster r ON r.email=u.email AND r.active
 WHERE s.token_digest=$1 AND s.expires_at>clock_timestamp() FOR SHARE OF s,r`, session).Scan(&a.id, &a.requestID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, unavailable
	}
	if err != nil {
		return nil, err
	}
	if permission != "" {
		allowed, err := has(ctx, tx, a.id, permission)
		if err != nil {
			return nil, err
		}
		if !allowed {
			return nil, forbidden
		}
	}
	result, err := op(ctx, tx, a)
	if err != nil {
		return nil, err
	}
	return result, tx.Commit()
}
func has(ctx context.Context, tx *sql.Tx, id, permission string) (bool, error) {
	var ok bool
	err := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM user_roles u JOIN role_permissions p USING(role)
 WHERE u.user_id=$1 AND p.permission=$2)`, id, permission).Scan(&ok)
	return ok, err
}
func (s Service) capabilities(ctx context.Context, session []byte) (any, error) {
	return s.run(ctx, session, "", false, func(ctx context.Context, tx *sql.Tx, a actor) (any, error) {
		rows, err := tx.QueryContext(ctx, `SELECT DISTINCT permission FROM user_roles JOIN role_permissions USING(role)
  WHERE user_id=$1 ORDER BY permission`, a.id)
		if err != nil {
			return nil, err
		}
		defer rows.Close()
		grants := []string{}
		for rows.Next() {
			var p string
			if err := rows.Scan(&p); err != nil {
				return nil, err
			}
			grants = append(grants, p)
		}
		return map[string]any{"id": a.id, "permissions": grants, "closed_beta": s.ClosedBeta}, rows.Err()
	})
}
