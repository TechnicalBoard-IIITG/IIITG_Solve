package access

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/lib/pq"
	"iiitgsolve/backend/internal/problems"
)

type versionInfo struct {
	ID       string `json:"id"`
	Draft    string `json:"draft_id"`
	Revision int    `json:"revision"`
	State    string `json:"state"`
}

func draftOwner(ctx context.Context, tx *sql.Tx, id, user string) error {
	var mine bool
	err := tx.QueryRowContext(ctx, "SELECT author_id=$2 FROM problem_drafts WHERE id=$1", id, user).Scan(&mine)
	if errors.Is(err, sql.ErrNoRows) || err == nil && !mine {
		return missing
	}
	return err
}
func (s Service) saveVersion(ctx context.Context, t []byte, draft string, p problems.Package) (any, error) {
	check := func(ctx context.Context, tx *sql.Tx, a actor) (any, error) {
		return nil, draftOwner(ctx, tx, draft, a.id)
	}
	if _, err := s.run(ctx, t, "problem.author", false, check); err != nil {
		return nil, err
	}
	if err := p.Check(); err != nil {
		return nil, fmt.Errorf("%w: %s", invalid, err)
	}
	data, err := json.Marshal(p)
	if err != nil {
		return nil, err
	}
	if len(data) > problems.MaxPackage {
		return nil, invalid
	}
	digest, err := s.Store.Put(ctx, data)
	if err != nil {
		return nil, err
	}
	return s.run(ctx, t, "problem.author", false, func(ctx context.Context, tx *sql.Tx, a actor) (any, error) {
		if err := draftOwner(ctx, tx, draft, a.id); err != nil {
			return nil, err
		}
		if _, err := tx.ExecContext(ctx, "SELECT pg_advisory_xact_lock(hashtextextended($1,5))", draft); err != nil {
			return nil, err
		}
		var id string
		var revision int
		err := tx.QueryRowContext(ctx, "SELECT id,revision FROM problem_versions WHERE draft_id=$1 AND digest=$2", draft, digest).Scan(&id, &revision)
		if err == nil {
			return map[string]any{"id": id, "revision": revision}, nil
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return nil, err
		}
		err = tx.QueryRowContext(ctx, `INSERT INTO problem_versions(draft_id,revision,digest,title,division,difficulty,topics,author_id)
  SELECT $1,COALESCE(MAX(revision),0)+1,$2,$3,$4,$5,$6,$7 FROM problem_versions WHERE draft_id=$1 RETURNING id,revision`,
			draft, digest, p.Title, p.Division, p.Difficulty, pq.Array(p.Topics), a.id).Scan(&id, &revision)
		if err != nil {
			return nil, err
		}
		return map[string]any{"id": id, "revision": revision}, record(ctx, tx, a, "version.create", "version", id, "absent", "draft", "authoring")
	})
}

const statusSQL = `CASE WHEN a.version_id IS NOT NULL THEN 'approved' WHEN c.passed THEN 'validated'
 WHEN c.version_id IS NOT NULL THEN 'failed' ELSE 'draft' END`

func (s Service) versions(ctx context.Context, t []byte) (any, error) {
	return s.run(ctx, t, "", false, func(ctx context.Context, tx *sql.Tx, a actor) (any, error) {
		reviewer, err := has(ctx, tx, a.id, "problem.review")
		if err != nil {
			return nil, err
		}
		setter, err := has(ctx, tx, a.id, "problem.author")
		if err != nil {
			return nil, err
		}
		if !reviewer && !setter {
			return nil, forbidden
		}
		rows, err := tx.QueryContext(ctx, `SELECT v.id,v.draft_id,v.revision,`+statusSQL+` FROM problem_versions v
  LEFT JOIN problem_validations c ON c.version_id=v.id LEFT JOIN problem_approvals a ON a.version_id=v.id
  WHERE $1 OR v.author_id=$2 ORDER BY v.created_at DESC,v.id`, reviewer, a.id)
		if err != nil {
			return nil, err
		}
		defer rows.Close()
		list := []versionInfo{}
		for rows.Next() {
			var v versionInfo
			if err := rows.Scan(&v.ID, &v.Draft, &v.Revision, &v.State); err != nil {
				return nil, err
			}
			list = append(list, v)
		}
		return list, rows.Err()
	})
}

type versionDetail struct {
	versionInfo
	digest  string
	Report  json.RawMessage `json:"report,omitempty"`
	Package json.RawMessage `json:"package"`
}

func (s Service) version(ctx context.Context, t []byte, id string) (versionDetail, error) {
	var v versionDetail
	_, err := s.run(ctx, t, "", false, func(ctx context.Context, tx *sql.Tx, a actor) (any, error) {
		var owner string
		var report []byte
		err := tx.QueryRowContext(ctx, `SELECT v.id,v.draft_id,v.revision,v.digest,v.author_id,c.report,`+statusSQL+`
  FROM problem_versions v LEFT JOIN problem_validations c ON c.version_id=v.id
  LEFT JOIN problem_approvals a ON a.version_id=v.id WHERE v.id=$1`, id).Scan(&v.ID, &v.Draft, &v.Revision, &v.digest, &owner, &report, &v.State)
		if errors.Is(err, sql.ErrNoRows) {
			return nil, missing
		}
		if err != nil {
			return nil, err
		}
		review, err := has(ctx, tx, a.id, "problem.review")
		if err != nil {
			return nil, err
		}
		if !review {
			author, err := has(ctx, tx, a.id, "problem.author")
			if err != nil {
				return nil, err
			}
			if owner != a.id || !author {
				return nil, missing
			}
		}
		v.Report = report
		return nil, record(ctx, tx, a, "draft.read", "draft", v.Draft, "private", "private", "content_review")
	})
	if err != nil {
		return v, err
	}
	v.Package, err = s.Store.Get(ctx, v.digest)
	return v, err
}
