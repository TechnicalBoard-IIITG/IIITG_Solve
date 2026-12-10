package access

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"
)

type championshipRequest struct {
	Month     string
	Division  string
	Version   int
	Recipient string
	Note      string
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
	err := tx.QueryRowContext(ctx, `SELECT coalesce(json_agg(reason),'[]') FROM
 (SELECT reason FROM championship_blockers($1,$2)
 UNION ALL SELECT 'ledger_mismatch' WHERE NOT championship_balanced($1,$2)) blockers`, in.Month, in.Division).Scan(&data)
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

func rehearsalAction(action string) championshipOp {
	return func(ctx context.Context, tx *sql.Tx, a actor, in championshipRequest) (any, error) {
		if !uuidPattern.MatchString(in.Recipient) || in.Version < 1 {
			return nil, invalid
		}
		if in.Recipient == a.id {
			return nil, forbidden
		}
		if err := lockMonth(ctx, tx, in); err != nil {
			return nil, err
		}
		if _, err := tx.ExecContext(ctx, "SELECT lock_rehearsal_policy()"); err != nil {
			return nil, err
		}
		var snapshot string
		var amount int64
		err := tx.QueryRowContext(ctx, `SELECT s.id,p.amount_paise FROM championship_snapshots s JOIN rehearsal_allocations p ON p.snapshot_id=s.id
 WHERE s.month=$1 AND s.division=$2 AND s.version=$3 AND p.owner_id=$4 AND p.amount_paise>0 AND NOT championship_conflict($1,$2,$5)
 AND s.rows=championship_rows($1,$2) AND NOT EXISTS(SELECT FROM championship_snapshots n WHERE n.month=s.month AND n.division=s.division AND n.version>s.version)`,
			in.Month, in.Division, in.Version, in.Recipient, a.id).Scan(&snapshot, &amount)
		if errors.Is(err, sql.ErrNoRows) {
			return nil, conflict
		}
		if err != nil {
			return nil, err
		}
		var res sql.Result
		switch action {
		case "verify":
			if !validReason(in.Note) {
				return nil, invalid
			}
			res, err = tx.ExecContext(ctx, `INSERT INTO finalist_reviews VALUES($1,$2,$3,$4) ON CONFLICT DO NOTHING`, snapshot, in.Recipient, a.id, in.Note)
		case "approve":
			res, err = tx.ExecContext(ctx, `INSERT INTO rehearsal_approvals SELECT $1,$2,$3,$4 WHERE EXISTS(SELECT FROM finalist_reviews
 WHERE snapshot_id=$1 AND recipient=$2) ON CONFLICT DO NOTHING`, snapshot, in.Recipient, a.id, amount)
		case "record":
			if strings.TrimSpace(in.Reference) == "" || len(in.Reference) > 100 {
				return nil, invalid
			}
			res, err = tx.ExecContext(ctx, `INSERT INTO rehearsal_payouts(month,division,snapshot_id,recipient,amount_paise,external_reference,recorded_by)
 SELECT $1,$2,$3,$4,$5,$6,$7 WHERE (SELECT count(*) FROM rehearsal_approvals p WHERE p.snapshot_id=$3 AND p.recipient=$4
 AND p.amount_paise=$5 AND NOT championship_conflict($1,$2,p.approver)
 AND EXISTS(SELECT FROM user_roles u JOIN role_permissions rp USING(role) WHERE u.user_id=p.approver AND rp.permission='prize.approve'))>=2
 ON CONFLICT DO NOTHING`, in.Month, in.Division, snapshot, in.Recipient, amount, in.Reference, a.id)
		}
		if err != nil {
			return nil, err
		}
		if n, err := res.RowsAffected(); err != nil {
			return nil, err
		} else if n != 1 {
			return nil, conflict
		}
		return map[string]any{"simulation": true, "amount_paise": amount}, record(ctx, tx, a, "rehearsal."+action, "snapshot", snapshot, "", in.Recipient, "prize_rehearsal")
	}
}

func rehearsalList(ctx context.Context, tx *sql.Tx, a actor, in championshipRequest) (any, error) {
	var data json.RawMessage
	err := tx.QueryRowContext(ctx, `SELECT coalesce(json_agg(q ORDER BY rank,owner_id),'[]') FROM
 (SELECT p.*,s.version,EXISTS(SELECT FROM finalist_reviews f WHERE f.snapshot_id=s.id AND f.recipient=p.owner_id) AS verified,
 (SELECT count(*) FROM rehearsal_approvals a WHERE a.snapshot_id=s.id AND a.recipient=p.owner_id AND a.amount_paise=p.amount_paise) AS approvals,
 (SELECT external_reference FROM rehearsal_payouts r WHERE r.snapshot_id=s.id AND r.recipient=p.owner_id) AS rehearsal_reference
 FROM rehearsal_allocations p JOIN championship_snapshots s ON s.id=p.snapshot_id WHERE s.month=$1 AND s.division=$2 AND s.version=$3)q`, in.Month, in.Division, in.Version).Scan(&data)
	return data, err
}
