package access

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"iiitgsolve/backend/internal/problems"
)

var validatorUnavailable = errors.New("validation worker unavailable")

func (s Service) validateVersion(ctx context.Context, t []byte, id string) (any, error) {
	v, err := s.version(ctx, t, id)
	if err != nil {
		return nil, err
	}
	if len(v.Report) > 0 {
		return v.Report, nil
	}
	ctx, cancel := context.WithTimeout(ctx, 35*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, "POST", s.ValidatorURL, bytes.NewReader(v.Package))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, validatorUnavailable
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return nil, validatorUnavailable
	}
	var report problems.Report
	if err = json.NewDecoder(resp.Body).Decode(&report); err != nil || report.Message == "" {
		return nil, validatorUnavailable
	}
	data, err := json.Marshal(report)
	if err != nil {
		return nil, err
	}
	return s.run(ctx, t, "", false, func(ctx context.Context, tx *sql.Tx, a actor) (any, error) {
		allowed, err := has(ctx, tx, a.id, "problem.review")
		if err != nil {
			return nil, err
		}
		if !allowed {
			setter, err := has(ctx, tx, a.id, "problem.author")
			if err != nil {
				return nil, err
			}
			if !setter {
				return nil, forbidden
			}
			if err = draftOwner(ctx, tx, v.Draft, a.id); err != nil {
				return nil, err
			}
		}
		res, err := tx.ExecContext(ctx, "INSERT INTO problem_validations(version_id,passed,report) VALUES($1,$2,$3) ON CONFLICT DO NOTHING", id, report.Passed, string(data))
		if err != nil {
			return nil, err
		}
		n, err := res.RowsAffected()
		if err != nil {
			return nil, err
		}
		if n == 0 {
			var stored []byte
			err := tx.QueryRowContext(ctx, "SELECT report FROM problem_validations WHERE version_id=$1", id).Scan(&stored)
			return json.RawMessage(stored), err
		}
		outcome := "failed"
		if report.Passed {
			outcome = "validated"
		}
		return report, record(ctx, tx, a, "version.validate", "version", id, "draft", outcome, "differential_check")
	})
}
