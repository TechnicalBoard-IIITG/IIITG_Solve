package access

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"github.com/go-chi/chi/v5"
	"net/http"
)

func (s Service) integrityRoutes(route func(string, string, endpoint)) {
	route("GET", "/admin/integrity", s.caseList)
	route("GET", "/integrity", s.caseList)
	route("POST", "/admin/integrity", s.openCase)
	route("POST", "/integrity/{id}/actions", s.caseAction)
	route("POST", "/admin/integrity/{id}/compare", s.compareCase)
	route("GET", "/admin/integrity/{id}/evidence", s.caseEvidence)
}

func (s Service) caseList(r *http.Request, t []byte) (any, error) {
	staff := r.URL.Path == "/api/v1/admin/integrity" || r.URL.Path == "/admin/integrity"
	permission := ""
	if staff {
		permission = "integrity.review"
	}
	return s.run(r.Context(), t, permission, false, func(ctx context.Context, tx *sql.Tx, a actor) (any, error) {
		var data json.RawMessage
		err := tx.QueryRowContext(ctx, `SELECT coalesce(json_agg(q ORDER BY opened_at DESC),'[]') FROM
 (SELECT c.id,c.submission_id,c.reason,c.state,c.opened_at,
 (SELECT coalesce(json_agg(json_build_object('kind',e.kind,'note',e.note) ORDER BY e.id),'[]')
 FROM integrity_entries e WHERE e.case_id=c.id AND ($1 OR e.kind NOT IN ('evidence','finalist_check'))) AS history
 FROM integrity_cases c JOIN submissions s ON s.id=c.submission_id
 WHERE ($1 AND s.owner_id<>$2) OR (NOT $1 AND s.owner_id=$2 AND c.state<>'review'))q`, staff, a.id).Scan(&data)
		if err != nil {
			return nil, err
		}
		if staff {
			err = record(ctx, tx, a, "integrity.queue", "reviewer", a.id, "", "", "case_review")
		}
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

func (s Service) caseEvidence(r *http.Request, t []byte) (any, error) {
	id := chi.URLParam(r, "id")
	return s.run(r.Context(), t, "integrity.review", false, func(ctx context.Context, tx *sql.Tx, a actor) (any, error) {
		var source, language, session string
		err := tx.QueryRowContext(ctx, `SELECT x.source_code,s.language,coalesce(rc.session_id::text,'') FROM integrity_cases c
 JOIN submissions s ON s.id=c.submission_id JOIN submission_sources x ON x.id=s.id
 LEFT JOIN replay_checks rc ON rc.submission_id=s.id WHERE c.id=$1 AND s.owner_id<>$2`, id, a.id).Scan(&source, &language, &session)
		if errors.Is(err, sql.ErrNoRows) {
			return nil, missing
		}
		if err != nil {
			return nil, err
		}
		return map[string]string{"source": source, "language": language, "session_id": session}, record(ctx, tx, a, "integrity.evidence.read", "integrity_case", id, "", "", "case_review")
	})
}
