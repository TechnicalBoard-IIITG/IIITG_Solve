package access

import (
	"context"
	"database/sql"
	_ "embed"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
)

//go:embed history.sql
var historyQuery string

//go:embed health.sql
var healthQuery string

const archiveList = `SELECT coalesce(json_agg(q ORDER BY local_date DESC,kind,position),'[]') FROM
 (SELECT target_id,kind,division,local_date,position,title FROM archived_targets WHERE division=monthly_division($1,opens_at)
 AND local_date >= $2::date AND local_date < $2::date+interval '1 month') q`

const historicalWinners = `WITH latest AS (SELECT DISTINCT ON(month,division) month,division,version,rows
 FROM championship_snapshots WHERE division=monthly_division($1,month::timestamp AT TIME ZONE 'Asia/Kolkata')
 ORDER BY month,division,version DESC)
 SELECT coalesce(json_agg(w ORDER BY month DESC,competitor),'[]') FROM
 (SELECT s.month,s.division,s.version,r.points,u.competitor_number AS competitor FROM latest s
 CROSS JOIN LATERAL jsonb_to_recordset(s.rows) r(owner_id uuid,rank bigint,points bigint)
 JOIN users u ON u.id=r.owner_id WHERE r.rank=1) w`

func (s Service) studentReport(query string, monthly bool) endpoint {
	return func(r *http.Request, t []byte) (any, error) {
		return s.run(r.Context(), t, "", false, func(ctx context.Context, tx *sql.Tx, a actor) (any, error) {
			args := []any{a.id}
			if monthly {
				month, err := time.Parse("2006-01", r.URL.Query().Get("month"))
				if err != nil || month.Year() < 1 {
					return nil, invalid
				}
				args = append(args, month.Format("2006-01-02"))
			}
			var data json.RawMessage
			err := tx.QueryRowContext(ctx, query, args...).Scan(&data)
			return data, err
		})
	}
}

func (s Service) portalRoutes(route func(string, string, endpoint)) {
	route("GET", "/me/history", s.studentReport(historyQuery, true))
	route("GET", "/archive", s.studentReport(archiveList, true))
	route("GET", "/winners", s.studentReport(historicalWinners, false))
	route("GET", "/admin/health", func(r *http.Request, t []byte) (any, error) {
		return s.run(r.Context(), t, "event.manage", false, func(ctx context.Context, tx *sql.Tx, _ actor) (any, error) {
			var data json.RawMessage
			err := tx.QueryRowContext(ctx, healthQuery).Scan(&data)
			return data, err
		})
	})
	route("GET", "/archive/{id}", func(r *http.Request, t []byte) (any, error) {
		return s.problem(r.Context(), t, chi.URLParam(r, "id"), true)
	})
	route("POST", "/practice", s.practice)
	route("GET", "/practice/{id}", func(r *http.Request, t []byte) (any, error) {
		return s.run(r.Context(), t, "", false, func(ctx context.Context, tx *sql.Tx, a actor) (any, error) {
			return practiceReceipt(ctx, tx, a.id, chi.URLParam(r, "id"))
		})
	})
}

func practiceReceipt(ctx context.Context, tx *sql.Tx, owner, id string) (receipt, error) {
	var result receipt
	err := tx.QueryRowContext(ctx, `SELECT id,target_id,version_id,received_at,state FROM practice_submissions
 WHERE owner_id=$1 AND id=$2`, owner, id).Scan(&result.ID, &result.EventID, &result.VersionID, &result.ReceivedAt, &result.State)
	if errors.Is(err, sql.ErrNoRows) {
		err = missing
	}
	return result, err
}

func (s Service) practice(r *http.Request, t []byte) (any, error) {
	var in submissionInput
	if err := decode(r, &in); err != nil {
		return nil, err
	}
	key := strings.ToLower(r.Header.Get("Idempotency-Key"))
	if !in.valid() || in.Replay != nil || !uuidPattern.MatchString(key) {
		return nil, invalid
	}
	in.EventID = strings.ToLower(in.EventID)
	return s.run(r.Context(), t, "", false, func(ctx context.Context, tx *sql.Tx, a actor) (any, error) {
		if _, err := tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1,0))`, a.id+":practice:"+key); err != nil {
			return nil, err
		}
		var id string
		var same bool
		err := tx.QueryRowContext(ctx, `SELECT id,target_id=$3 AND language=$4 AND source_code=$5
 FROM practice_submissions WHERE owner_id=$1 AND idempotency_key=$2`, a.id, key, in.EventID, in.Language, in.Source).Scan(&id, &same)
		if err == nil {
			if !same {
				return nil, conflict
			}
			return practiceReceipt(ctx, tx, a.id, id)
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return nil, err
		}
		err = tx.QueryRowContext(ctx, `INSERT INTO practice_submissions(owner_id,idempotency_key,target_id,version_id,language,source_code)
 SELECT $1,$2,target_id,active_version,$4,$5 FROM archived_targets WHERE target_id=$3 AND division=monthly_division($1,opens_at)
 RETURNING id`, a.id, key, in.EventID, in.Language, in.Source).Scan(&id)
		if errors.Is(err, sql.ErrNoRows) {
			return nil, missing
		}
		if err != nil {
			return nil, err
		}
		if _, err = tx.ExecContext(ctx, `INSERT INTO submission_outbox(submission_id,practice_id) VALUES($1,$1)`, id); err != nil {
			return nil, err
		}
		return practiceReceipt(ctx, tx, a.id, id)
	})
}
