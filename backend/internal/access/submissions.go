package access

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"
)

type submissionInput struct {
	EventID  string `json:"event_id"`
	Language string `json:"language"`
	Source   string `json:"source"`
}

func (in submissionInput) valid() bool {
	return uuidPattern.MatchString(in.EventID) && (in.Language == "cpp" || in.Language == "python") &&
		len(in.Source) <= 65536 && strings.TrimSpace(in.Source) != "" && !strings.ContainsRune(in.Source, 0)
}

type receipt struct {
	ID         string    `json:"id"`
	EventID    string    `json:"event_id"`
	VersionID  string    `json:"version_id"`
	ReceivedAt time.Time `json:"received_at"`
	State      string    `json:"state"`
}

func admission(ctx context.Context, tx *sql.Tx, owner, event string, received time.Time) (string, error) {
	var version string
	err := tx.QueryRowContext(ctx, `SELECT a.version_id FROM daily_events e JOIN daily_assignments a ON a.event_id=e.id
 WHERE e.id=$1 AND e.state='open' AND e.opens_at<=$3 AND $3<e.closes_at
 AND e.division=monthly_division($2,$3) FOR SHARE OF e`, event, owner, received).Scan(&version)
	if errors.Is(err, sql.ErrNoRows) {
		return "", missing
	}
	return version, err
}

func (s Service) submissionStatus(ctx context.Context, token []byte, id string) (any, error) {
	return s.run(ctx, token, "", false, func(ctx context.Context, tx *sql.Tx, a actor) (any, error) {
		var r receipt
		err := tx.QueryRowContext(ctx, `SELECT id,event_id,version_id,received_at,state FROM submissions WHERE id=$1 AND owner_id=$2`, id, a.id).Scan(&r.ID, &r.EventID, &r.VersionID, &r.ReceivedAt, &r.State)
		if errors.Is(err, sql.ErrNoRows) {
			return nil, missing
		}
		return r, err
	})
}
