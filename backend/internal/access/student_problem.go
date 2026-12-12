package access

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"iiitgsolve/backend/internal/problems"
	"time"
)

type sample struct {
	Input    string `json:"input"`
	Expected string `json:"expected"`
}
type studentProblem struct {
	Editorial   string            `json:"editorial,omitempty"`
	EventID     string            `json:"event_id"`
	Title       string            `json:"title"`
	Statement   string            `json:"statement"`
	Constraints string            `json:"constraints"`
	Division    string            `json:"division"`
	Difficulty  string            `json:"difficulty"`
	Topics      []string          `json:"topics"`
	Limits      problems.Limits   `json:"limits"`
	ClosesAt    time.Time         `json:"closes_at"`
	Examples    []sample          `json:"examples"`
	Starters    map[string]string `json:"starters"`
}

func (s Service) releasedProblem(ctx context.Context, token []byte, id string) (studentProblem, error) {
	return s.problem(ctx, token, id, false)
}

func (s Service) problem(ctx context.Context, token []byte, id string, archived bool) (studentProblem, error) {
	var result studentProblem
	var digest string
	_, err := s.run(ctx, token, "", false, func(ctx context.Context, tx *sql.Tx, a actor) (any, error) {
		if archived {
			result.EventID = id
			err := tx.QueryRowContext(ctx, `SELECT division,closes_at,digest FROM archived_targets
 WHERE target_id=$1 AND division=monthly_division($2,opens_at)`, id, a.id).Scan(&result.Division, &result.ClosesAt, &digest)
			if errors.Is(err, sql.ErrNoRows) {
				err = missing
			}
			return nil, err
		}
		target, err := targetAt(ctx, tx, a.id, id, nil)
		result.EventID, result.Division, result.ClosesAt, digest = id, target.division, target.closes, target.digest
		return nil, err
	})
	if err != nil {
		return result, err
	}
	data, err := s.Store.Get(ctx, digest)
	if err != nil {
		return result, err
	}
	// Decode the student fields explicitly. Neither the package nor its private template objects leave this service.
	var p struct {
		Title, Statement, Constraints, Difficulty, Editorial string
		Topics                                               []string
		Limits                                               problems.Limits
		Cases                                                []problems.Case
		Templates                                            map[string]struct{ Starter string }
	}
	if err = json.Unmarshal(data, &p); err != nil {
		return result, err
	}
	result.Title, result.Statement, result.Constraints, result.Difficulty = p.Title, p.Statement, p.Constraints, p.Difficulty
	if archived {
		result.Editorial = p.Editorial
	}
	result.Topics, result.Limits = p.Topics, p.Limits
	result.Starters = map[string]string{}
	for lang, t := range p.Templates {
		result.Starters[lang] = t.Starter
	}
	for _, c := range p.Cases {
		if c.Kind == "example" {
			result.Examples = append(result.Examples, sample{c.Input, c.Expected})
		}
	}
	return result, nil
}
