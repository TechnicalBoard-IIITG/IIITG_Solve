package access

import (
	"context"
	"database/sql"
	"errors"
	"strings"
)

func (s Service) source(ctx context.Context, token []byte, id string) (any, error) {
	return s.run(ctx, token, "", false, func(ctx context.Context, tx *sql.Tx, a actor) (any, error) {
		var code string
		err := tx.QueryRowContext(ctx, "SELECT source_code FROM submission_sources WHERE id=$1 AND owner_id=$2", id, a.id).Scan(&code)
		if errors.Is(err, sql.ErrNoRows) {
			return nil, missing
		}
		return map[string]string{"source": code}, err
	})
}

func (s Service) createDraft(ctx context.Context, token []byte, statement string) (any, error) {
	return s.run(ctx, token, "problem.author", false, func(ctx context.Context, tx *sql.Tx, a actor) (any, error) {
		if strings.TrimSpace(statement) == "" || len(statement) > 3000 {
			return nil, invalid
		}
		var id string
		err := tx.QueryRowContext(ctx, "INSERT INTO problem_drafts(author_id,statement) VALUES($1,$2) RETURNING id", a.id, statement).Scan(&id)
		if err != nil {
			return nil, err
		}
		return map[string]string{"id": id}, record(ctx, tx, a, "draft.create", "draft", id, "absent", "draft", "authoring")
	})
}

// Each draft is immutable. A review records independent content sign-off only;
// publication also needs validation of the complete problem version in step 5.
func (s Service) draft(ctx context.Context, token []byte, id string, review bool) (any, error) {
	permission := ""
	if review {
		permission = "problem.review"
	}
	return s.run(ctx, token, permission, false, func(ctx context.Context, tx *sql.Tx, a actor) (any, error) {
		var owner, statement string
		err := tx.QueryRowContext(ctx, "SELECT author_id,statement FROM problem_drafts WHERE id=$1", id).Scan(&owner, &statement)
		if errors.Is(err, sql.ErrNoRows) {
			return nil, missing
		}
		if err != nil {
			return nil, err
		}
		if review {
			if owner == a.id {
				return nil, forbidden
			}
			res, err := tx.ExecContext(ctx, "INSERT INTO draft_reviews(draft_id,reviewer_id) VALUES($1,$2) ON CONFLICT DO NOTHING", id, a.id)
			if err != nil {
				return nil, err
			}
			n, err := res.RowsAffected()
			if err != nil {
				return nil, err
			}
			if n == 0 {
				return nil, conflict
			}
			return map[string]string{"status": "reviewed"}, record(ctx, tx, a, "draft.review", "draft", id, "draft", "reviewed", "independent_review")
		}
		grant := "problem.review"
		if owner == a.id {
			grant = "problem.author"
		}
		allowed, err := has(ctx, tx, a.id, grant)
		if err != nil {
			return nil, err
		}
		if !allowed {
			return nil, missing
		}
		return map[string]string{"id": id, "statement": statement}, record(ctx, tx, a, "draft.read", "draft", id, "private", "private", "content_review")
	})
}
