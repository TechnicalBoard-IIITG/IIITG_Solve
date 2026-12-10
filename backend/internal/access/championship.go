package access

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"time"
)

type championshipRequest struct {
	Month     string
	Division  string
	Version   int
	Recipient string
	Reference string
}

type championshipOp func(context.Context, *sql.Tx, actor, championshipRequest) (any, error)

func (s Service) championshipRoute(permission string, op championshipOp) endpoint {
	return func(r *http.Request, token []byte) (any, error) {
		var in championshipRequest
		if decode(r, &in) != nil {
			return nil, invalid
		}
		if _, err := time.Parse("2006-01", in.Month); err != nil || (in.Division != "junior" && in.Division != "senior") {
			return nil, invalid
		}
		in.Month += "-01"
		return s.run(r.Context(), token, permission, false, func(ctx context.Context, tx *sql.Tx, a actor) (any, error) {
			return op(ctx, tx, a, in)
		})
	}
}

func monthCheck(ctx context.Context, tx *sql.Tx, a actor, in championshipRequest) (any, error) {
	var data json.RawMessage
	err := tx.QueryRowContext(ctx, "SELECT coalesce(json_agg(reason),'[]') FROM championship_blockers($1,$2)", in.Month, in.Division).Scan(&data)
	return data, err
}

func lockMonth(ctx context.Context, tx *sql.Tx, in championshipRequest) error {
	if _, err := tx.ExecContext(ctx, "SELECT pg_advisory_xact_lock(hashtextextended($1,16))", in.Month+in.Division); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, "SELECT lock_championship_inputs()"); err != nil {
		return err
	}
	var ready bool
	err := tx.QueryRowContext(ctx, "SELECT NOT EXISTS(SELECT FROM championship_blockers($1,$2)) AND championship_balanced($1,$2)", in.Month, in.Division).Scan(&ready)
	if err == nil && !ready {
		return conflict
	}
	return err
}

func freezeMonth(ctx context.Context, tx *sql.Tx, a actor, in championshipRequest) (any, error) {
	if err := lockMonth(ctx, tx, in); err != nil {
		return nil, err
	}
	var current int
	var unchanged bool
	err := tx.QueryRowContext(ctx, `SELECT coalesce(max(version),0),coalesce((array_agg(rows ORDER BY version DESC))[1]=championship_rows($1,$2),false)
 FROM championship_snapshots WHERE month=$1 AND division=$2`, in.Month, in.Division).Scan(&current, &unchanged)
	if err != nil {
		return nil, err
	}
	if unchanged {
		return map[string]int{"version": current}, nil
	}
	if current != in.Version {
		return nil, conflict
	}
	var id string
	err = tx.QueryRowContext(ctx, `INSERT INTO championship_snapshots(month,division,version,rows,created_by)
 VALUES($1,$2,$3,championship_rows($1,$2),$4) RETURNING id`, in.Month, in.Division, current+1, a.id).Scan(&id)
	if err != nil {
		return nil, err
	}
	return map[string]int{"version": current + 1}, record(ctx, tx, a, "championship.freeze", "snapshot", id, "", "frozen", "month_close")
}

func readMonth(ctx context.Context, tx *sql.Tx, a actor, in championshipRequest) (any, error) {
	var data json.RawMessage
	err := tx.QueryRowContext(ctx, `SELECT coalesce(json_agg(q ORDER BY version DESC),'[]') FROM
 (SELECT id,version,created_at,rows FROM championship_snapshots WHERE month=$1 AND division=$2 AND ($3=0 OR version=$3))q`, in.Month, in.Division, in.Version).Scan(&data)
	return data, err
}
