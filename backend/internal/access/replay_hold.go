package access

import (
	"context"
	"database/sql"
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"
)

func (s Service) replayHold(r *http.Request, session []byte) (any, error) {
	var in struct {
		Action string `json:"action"`
		Reason string `json:"reason"`
	}
	if err := decode(r, &in); err != nil {
		return nil, err
	}
	switch in.Action {
	case "place":
		if in.Reason != "integrity_review" && in.Reason != "appeal" && in.Reason != "legal" {
			return nil, invalid
		}
	case "release":
		if in.Reason != "" {
			return nil, invalid
		}
	default:
		return nil, invalid
	}

	id := chi.URLParam(r, "id")
	return s.run(r.Context(), session, "integrity.review", false, func(ctx context.Context, tx *sql.Tx, a actor) (any, error) {
		var current string
		var locked string
		// Serialize with the retention claim before inspecting the hold.
		err := tx.QueryRowContext(ctx, `SELECT id FROM replay_sessions
 WHERE id=$1 AND purge_started_at IS NULL FOR NO KEY UPDATE`, id).Scan(&locked)
		if errors.Is(err, sql.ErrNoRows) {
			return nil, missing
		}
		if err != nil {
			return nil, err
		}
		err = tx.QueryRowContext(ctx, "SELECT reason FROM replay_holds WHERE session_id=$1", locked).Scan(&current)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return nil, err
		}
		if current == in.Reason {
			return map[string]string{"hold": current}, nil
		}

		if in.Action == "place" {
			if current != "" {
				return nil, conflict
			}
			_, err = tx.ExecContext(ctx, "INSERT INTO replay_holds(session_id,placed_by,reason) VALUES($1,$2,$3)", locked, a.id, in.Reason)
		} else {
			_, err = tx.ExecContext(ctx, "DELETE FROM replay_holds WHERE session_id=$1", locked)
		}
		if err != nil {
			return nil, err
		}
		if err := record(ctx, tx, a, "replay.hold."+in.Action, "replay_session", locked, current, in.Reason, "integrity_review"); err != nil {
			return nil, err
		}
		return map[string]string{"hold": in.Reason}, nil
	})
}
