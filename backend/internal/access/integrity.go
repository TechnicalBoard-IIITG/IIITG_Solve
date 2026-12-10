package access

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
)

func (s Service) integrityRoutes(route func(string, string, endpoint)) {
	route("GET", "/admin/integrity", s.caseList)
	route("POST", "/admin/integrity", s.openCase)
	route("POST", "/integrity/{id}/actions", s.caseAction)
	route("POST", "/admin/integrity/{id}/compare", s.compareCase)
}

func (s Service) caseList(r *http.Request, t []byte) (any, error) {
	return s.run(r.Context(), t, "integrity.review", false, func(ctx context.Context, tx *sql.Tx, a actor) (any, error) {
		var data json.RawMessage
		err := tx.QueryRowContext(ctx, `SELECT coalesce(json_agg(q ORDER BY opened_at DESC),'[]') FROM
 (SELECT id,submission_id,reason,state,opened_at FROM integrity_cases)q`).Scan(&data)
		return data, err
	})
}

func (s Service) openCase(r *http.Request, t []byte) (any, error) {
	var in struct {
		SubmissionID string `json:"submission_id"`
		Reason       string
	}
	if decode(r, &in) != nil || !uuidPattern.MatchString(in.SubmissionID) || !validReason(in.Reason) {
		return nil, invalid
	}
	return s.run(r.Context(), t, "integrity.review", false, func(ctx context.Context, tx *sql.Tx, a actor) (any, error) {
		var id string
		err := tx.QueryRowContext(ctx, `INSERT INTO integrity_cases(submission_id,opened_by,reason)
 SELECT id,$2,$3 FROM submissions WHERE id=$1 AND owner_id<>$2 ON CONFLICT DO NOTHING RETURNING id`, in.SubmissionID, a.id, in.Reason).Scan(&id)
		if errors.Is(err, sql.ErrNoRows) {
			return nil, conflict
		}
		if err != nil {
			return nil, err
		}
		return map[string]string{"id": id}, record(ctx, tx, a, "integrity.open", "integrity_case", id, "", "review", "case_review")
	})
}
