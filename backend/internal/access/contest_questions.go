package access

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"github.com/go-chi/chi/v5"
	"net/http"
	"strings"
	"unicode/utf8"
)

func (s Service) questionRoutes(route func(string, string, endpoint)) {
	route("POST", "/contests/{id}/questions", func(r *http.Request, t []byte) (any, error) {
		var in struct{ Question string }
		if err := decode(r, &in); err != nil {
			return nil, err
		}
		q := strings.TrimSpace(in.Question)
		if q == "" || utf8.RuneCountInString(q) > 500 {
			return nil, invalid
		}
		return s.run(r.Context(), t, "", false, func(ctx context.Context, tx *sql.Tx, a actor) (any, error) {
			var id string
			err := tx.QueryRowContext(ctx, `INSERT INTO contest_questions(contest_id,owner_id,question)
 SELECT c.id,r.owner_id,$3 FROM contests c JOIN contest_registrations r ON r.contest_id=c.id
 WHERE c.id=$1 AND r.owner_id=$2 AND c.division=monthly_division($2,c.opens_at)
 AND c.incident_state='normal' AND c.opens_at<=clock_timestamp() AND clock_timestamp()<c.closes_at FOR SHARE OF c RETURNING id`, chi.URLParam(r, "id"), a.id, q).Scan(&id)
			if errors.Is(err, sql.ErrNoRows) {
				return nil, missing
			}
			return map[string]string{"id": id}, err
		})
	})
	route("GET", "/admin/contests/questions", func(r *http.Request, t []byte) (any, error) {
		return s.run(r.Context(), t, "event.manage", false, func(ctx context.Context, tx *sql.Tx, a actor) (any, error) {
			var data []byte
			err := tx.QueryRowContext(ctx, `SELECT coalesce(json_agg(row_to_json(q) ORDER BY q.created_at),'[]') FROM
 (SELECT x.id,c.division,c.local_date,x.question,x.created_at FROM contest_questions x JOIN contests c ON c.id=x.contest_id
 WHERE x.answer IS NULL AND c.incident_state<>'cancelled' AND now()<c.closes_at)q`).Scan(&data)
			return json.RawMessage(data), err
		})
	})
	route("POST", "/admin/contests/questions/{id}", func(r *http.Request, t []byte) (any, error) {
		var in struct{ Answer string }
		if err := decode(r, &in); err != nil {
			return nil, err
		}
		answer := strings.TrimSpace(in.Answer)
		if answer == "" || utf8.RuneCountInString(answer) > 1000 {
			return nil, invalid
		}
		id := chi.URLParam(r, "id")
		return s.run(r.Context(), t, "event.manage", false, func(ctx context.Context, tx *sql.Tx, a actor) (any, error) {
			res, err := tx.ExecContext(ctx, `UPDATE contest_questions q SET answer=$2,answered_by=$3
 WHERE q.id=$1 AND q.answer IS NULL AND EXISTS (
 SELECT FROM contests c WHERE c.id=q.contest_id AND c.incident_state<>'cancelled'
 AND clock_timestamp()<c.closes_at FOR SHARE OF c)`, id, answer, a.id)
			if err != nil {
				return nil, err
			}
			if n, _ := res.RowsAffected(); n != 1 {
				return nil, conflict
			}
			return map[string]bool{"published": true}, record(ctx, tx, a, "contest.answer", "question", id, "pending", "published", "clarification")
		})
	})
}
