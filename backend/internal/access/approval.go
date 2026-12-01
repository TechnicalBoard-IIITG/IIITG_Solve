package access

import (
	"context"
	"database/sql"
	"errors"
)

// Verify the artifact before approval. Version metadata and validation reports
// are append-only, so this decision remains bound to the exact checked bytes.
func (s Service) approve(ctx context.Context, t []byte, id string) (any, error) {
	v, err := s.version(ctx, t, id)
	if err != nil {
		return nil, err
	}
	return s.run(ctx, t, "problem.review", false, func(ctx context.Context, tx *sql.Tx, a actor) (any, error) {
		var author string
		err := tx.QueryRowContext(ctx, "SELECT author_id FROM problem_versions WHERE id=$1 AND digest=$2", id, v.digest).Scan(&author)
		if errors.Is(err, sql.ErrNoRows) {
			return nil, missing
		}
		if err != nil {
			return nil, err
		}
		if author == a.id {
			return nil, forbidden
		}
		if v.State != "validated" && v.State != "approved" {
			return nil, conflict
		}
		res, err := tx.ExecContext(ctx, `INSERT INTO problem_approvals(version_id,author_id,reviewer_id)
  VALUES($1,$2,$3) ON CONFLICT(version_id) DO NOTHING`, id, author, a.id)
		if err != nil {
			return nil, err
		}
		n, err := res.RowsAffected()
		if err != nil {
			return nil, err
		}
		if n == 1 {
			err = record(ctx, tx, a, "version.approve", "version", id, "validated", "approved", "independent_review")
		}
		return map[string]string{"state": "approved"}, err
	})
}

func (s Service) ownDrafts(ctx context.Context, t []byte) (any, error) {
	return s.run(ctx, t, "problem.author", false, func(ctx context.Context, tx *sql.Tx, a actor) (any, error) {
		rows, err := tx.QueryContext(ctx, "SELECT id FROM problem_drafts WHERE author_id=$1 ORDER BY id", a.id)
		if err != nil {
			return nil, err
		}
		defer rows.Close()
		ids := []string{}
		for rows.Next() {
			var id string
			if err = rows.Scan(&id); err != nil {
				return nil, err
			}
			ids = append(ids, id)
		}
		return ids, rows.Err()
	})
}
