package access

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"slices"

	"github.com/go-chi/chi/v5"
)

type caseTransition struct {
	from    []string
	to      string
	student bool
}

var caseActions = map[string]caseTransition{
	"notify":   {[]string{"review"}, "notified", false},
	"respond":  {[]string{"notified"}, "responded", true},
	"clear":    {[]string{"notified", "responded"}, "cleared", false},
	"evidence": {[]string{"review", "notified", "responded"}, "", false},
}

func (s Service) caseAction(r *http.Request, t []byte) (any, error) {
	var in struct{ Action, Note string }
	if decode(r, &in) != nil || !validReason(in.Note) {
		return nil, invalid
	}
	rule, ok := caseActions[in.Action]
	if !ok {
		return nil, invalid
	}
	permission := "integrity.review"
	if rule.student {
		permission = ""
	}
	id := chi.URLParam(r, "id")
	return s.run(r.Context(), t, permission, false, func(ctx context.Context, tx *sql.Tx, a actor) (any, error) {
		var state, owner, opener string
		err := tx.QueryRowContext(ctx, `SELECT c.state,s.owner_id,c.opened_by FROM integrity_cases c JOIN submissions s ON s.id=c.submission_id WHERE c.id=$1 FOR UPDATE OF c`, id).Scan(&state, &owner, &opener)
		if errors.Is(err, sql.ErrNoRows) {
			return nil, missing
		}
		if err != nil {
			return nil, err
		}
		if rule.student != (owner == a.id) {
			return nil, forbidden
		}
		if !slices.Contains(rule.from, state) {
			return nil, conflict
		}
		next := rule.to
		if next == "" {
			next = state
		}
		if _, err = tx.ExecContext(ctx, "INSERT INTO integrity_entries(case_id,actor_id,kind,note) VALUES($1,$2,$3,$4)", id, a.id, in.Action, in.Note); err != nil {
			return nil, err
		}
		if _, err = tx.ExecContext(ctx, "UPDATE integrity_cases SET state=$2 WHERE id=$1", id, next); err != nil {
			return nil, err
		}
		return map[string]string{"state": next}, record(ctx, tx, a, "integrity."+in.Action, "integrity_case", id, state, next, "case_review")
	})
}
