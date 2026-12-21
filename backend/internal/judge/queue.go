package judge

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"iiitgsolve/backend/internal/problems"
	"time"
)

type Worker struct {
	DB     *sql.DB
	Client *Client
	Store  *problems.Store
}
type job struct {
	practice                    bool
	id, lease, token            string
	index, attempts, generation int
}

var lostLease = errors.New("judge lease expired")

func (w Worker) claim(ctx context.Context) (job, error) {
	var j job
	err := w.DB.QueryRowContext(ctx, `WITH next AS (
 SELECT submission_id FROM submission_outbox WHERE available_at<=now() AND (lease_until IS NULL OR lease_until<=now())
 ORDER BY (practice_id IS NOT NULL),available_at,submission_id FOR UPDATE SKIP LOCKED LIMIT 1)
 UPDATE submission_outbox o SET lease=gen_random_uuid(),lease_until=now()+interval '90 seconds',attempts=attempts+1
 FROM next WHERE o.submission_id=next.submission_id RETURNING o.submission_id,lease,coalesce(judge_token,''),case_index,attempts,generation,practice_id IS NOT NULL`).Scan(&j.id, &j.lease, &j.token, &j.index, &j.attempts, &j.generation, &j.practice)
	return j, err
}

func (w Worker) finish(ctx context.Context, j job, state string) error {
	tx, err := w.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if !j.practice {
		if _, err = tx.ExecContext(ctx, "SELECT lock_judging_event($1)", j.id); err != nil {
			return err
		}
	}
	result, err := tx.ExecContext(ctx, `DELETE FROM submission_outbox WHERE submission_id=$1 AND lease=$2 AND generation=$3 AND lease_until>now()`, j.id, j.lease, j.generation)
	if err != nil {
		return err
	}
	if n, _ := result.RowsAffected(); n != 1 {
		return lostLease
	}
	if j.practice {
		_, err = tx.ExecContext(ctx, "UPDATE practice_submissions SET state=$2 WHERE id=$1", j.id, state)
	} else {
		_, err = tx.ExecContext(ctx, "UPDATE submissions SET state=$2 WHERE id=$1 AND generation=$3", j.id, state, j.generation)
	}
	if err != nil {
		return err
	}
	return tx.Commit()
}

func (w Worker) evaluate(ctx context.Context, j job) (string, error) {
	var lang, source, digest string
	query := `SELECT s.language,c.source_code,v.digest FROM submissions s
 JOIN submission_sources c ON c.id=s.id JOIN problem_versions v ON v.id=coalesce(s.evaluation_version,s.version_id) WHERE s.id=$1`
	if j.practice {
		query = `SELECT s.language,s.source_code,v.digest FROM practice_submissions s JOIN problem_versions v ON v.id=s.version_id WHERE s.id=$1`
	}
	err := w.DB.QueryRowContext(ctx, query, j.id).Scan(&lang, &source, &digest)
	if err != nil {
		return "", err
	}
	data, err := w.Store.Get(ctx, digest)
	if err != nil {
		return "", err
	}
	var p problems.Package
	if err = json.Unmarshal(data, &p); err != nil {
		return "", err
	}
	req, err := prepare(&p, j.index, lang, source)
	if err != nil {
		return "", err
	}
	if j.token == "" {
		j.token, err = w.Client.create(ctx, req)
		if err != nil {
			return "", err
		}
		result, err := w.DB.ExecContext(ctx, `UPDATE submission_outbox SET judge_token=$3 WHERE submission_id=$1 AND lease=$2 AND lease_until>now()`, j.id, j.lease, j.token)
		if err != nil {
			return "", err
		}
		if n, _ := result.RowsAffected(); n != 1 {
			return "", lostLease
		}
	}
	for {
		r, err := w.Client.poll(ctx, j.token)
		if err != nil {
			return "", err
		}
		if r.Status.ID != 1 && r.Status.ID != 2 {
			state := verdict(r, p.Cases[j.index].Expected, p.Limits)
			if state == "IE" {
				return "", errJudgeInternal
			}
			if state != "AC" || j.index+1 == len(p.Cases) {
				return state, nil
			}
			result, err := w.DB.ExecContext(ctx, `UPDATE submission_outbox SET case_index=case_index+1,judge_token=NULL,attempts=0,lease=NULL,lease_until=NULL,available_at=now() WHERE submission_id=$1 AND lease=$2 AND lease_until>now()`, j.id, j.lease)
			if err != nil {
				return "", err
			}
			if n, _ := result.RowsAffected(); n != 1 {
				return "", lostLease
			}
			return "", nil
		}
		select {
		case <-ctx.Done():
			return "", ctx.Err()
		case <-time.After(time.Second):
		}
	}
}

var errJudgeInternal = errors.New("judge internal error")

func (w Worker) Step(ctx context.Context) (bool, error) {
	j, err := w.claim(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if j.attempts > 3 {
		return true, w.finish(ctx, j, "IE")
	}
	pass, cancel := context.WithTimeout(ctx, 50*time.Second)
	state, err := w.evaluate(pass, j)
	cancel()
	if ctx.Err() != nil {
		return true, ctx.Err()
	}
	if err == nil && state == "" {
		return true, nil
	}
	if err == nil {
		return true, w.finish(ctx, j, state)
	}
	if errors.Is(err, lostLease) {
		return true, err
	}
	if j.attempts >= 3 {
		return true, w.finish(ctx, j, "IE")
	}
	// A known terminal internal error needs a new execution. On transport errors
	// keep the existing token so recovery resumes polling the same execution.
	result, err := w.DB.ExecContext(ctx, `UPDATE submission_outbox SET lease=NULL,lease_until=NULL,
 available_at=now()+interval '2 seconds' * attempts,judge_token=CASE WHEN $3 THEN NULL ELSE judge_token END
 WHERE submission_id=$1 AND lease=$2 AND lease_until>now()`, j.id, j.lease, errors.Is(err, errJudgeInternal))
	if err != nil {
		return true, err
	}
	if n, _ := result.RowsAffected(); n != 1 {
		return true, lostLease
	}
	return true, nil
}
