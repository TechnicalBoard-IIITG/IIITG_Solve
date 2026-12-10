package access

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
)

type startReplay struct {
	ID       string `json:"id"`
	EventID  string `json:"event_id"`
	Notice   int    `json:"notice_version"`
	Accepted bool   `json:"accepted"`
}

func (s Service) startReplay(r *http.Request, t []byte) (any, error) {
	var in startReplay
	if err := decode(r, &in); err != nil {
		return nil, err
	}
	if !in.Accepted || in.Notice != 1 || !uuidPattern.MatchString(in.ID) || !uuidPattern.MatchString(in.EventID) {
		return nil, invalid
	}
	return s.run(r.Context(), t, "", false, func(ctx context.Context, tx *sql.Tx, a actor) (any, error) {
		target, err := targetAt(ctx, tx, a.id, in.EventID, nil)
		if err != nil {
			return nil, err
		}
		_, err = tx.ExecContext(ctx, `INSERT INTO replay_sessions(id,owner_id,target_id,version_id,notice_version) VALUES($1,$2,$3,$4,$5) ON CONFLICT(id) DO NOTHING`, in.ID, a.id, in.EventID, target.activeVersion, in.Notice)
		if err != nil {
			return nil, err
		}
		var seq int64
		err = tx.QueryRowContext(ctx, `SELECT last_seq FROM replay_sessions WHERE id=$1 AND owner_id=$2 AND target_id=$3 AND version_id=$4 AND purge_started_at IS NULL`, in.ID, a.id, in.EventID, target.activeVersion).Scan(&seq)
		if errors.Is(err, sql.ErrNoRows) {
			return nil, conflict
		}
		return map[string]any{"id": in.ID, "last_seq": seq}, err
	})
}
