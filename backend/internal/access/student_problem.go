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
	var result studentProblem
	var digest string
	_, err := s.run(ctx, token, "", false, func(ctx context.Context, tx *sql.Tx, a actor) (any, error) {
		err := tx.QueryRowContext(ctx, `SELECT e.id,e.division,e.closes_at,v.digest FROM daily_events e
  JOIN daily_assignments x ON x.event_id=e.id JOIN problem_versions v ON v.id=x.version_id
  WHERE e.id=$1 AND e.state='open' AND e.opens_at<=clock_timestamp() AND clock_timestamp()<e.closes_at
  AND e.division=monthly_division($2,now())`, id, a.id).Scan(&result.EventID, &result.Division, &result.ClosesAt, &digest)
		if errors.Is(err, sql.ErrNoRows) {
			return nil, missing
		}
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
		Title, Statement, Constraints, Difficulty string
		Topics                                    []string
		Limits                                    problems.Limits
		Cases                                     []problems.Case
		Templates                                 map[string]struct{ Starter string }
	}
	if err = json.Unmarshal(data, &p); err != nil {
		return result, err
	}
	result.Title, result.Statement, result.Constraints, result.Difficulty = p.Title, p.Statement, p.Constraints, p.Difficulty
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
