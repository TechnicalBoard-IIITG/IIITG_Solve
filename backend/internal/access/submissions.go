package access

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"
)

type replayLink struct {
	Session string `json:"session_id"`
	Ack     int64  `json:"last_ack"`
	Digest  string `json:"source_sha256"`
}
type submissionInput struct {
	Replay   *replayLink `json:"replay,omitempty"`
	EventID  string      `json:"event_id"`
	Language string      `json:"language"`
	Source   string      `json:"source"`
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

func (s Service) submissionStatus(ctx context.Context, token []byte, id string) (any, error) {
	return s.run(ctx, token, "", false, func(ctx context.Context, tx *sql.Tx, a actor) (any, error) {
		var r receipt
		err := tx.QueryRowContext(ctx, `SELECT id,event_id,coalesce(submitted_version,version_id),received_at,state FROM submissions WHERE id=$1 AND owner_id=$2`, id, a.id).Scan(&r.ID, &r.EventID, &r.VersionID, &r.ReceivedAt, &r.State)
		if errors.Is(err, sql.ErrNoRows) {
			return nil, missing
		}
		return r, err
	})
}
