package access

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strings"
	"time"
	"unicode/utf8"
)

type incidentInput struct {
	Action   string     `json:"action"`
	Revision *int       `json:"revision"`
	Reason   string     `json:"reason"`
	Deadline *time.Time `json:"deadline"`
	Target   string     `json:"target_id"`
	Version  string     `json:"version_id"`
}

func (s Service) eventBoard(ctx context.Context, t []byte) (any, error) {
	return s.run(ctx, t, "event.manage", false, func(ctx context.Context, tx *sql.Tx, a actor) (any, error) {
		var data []byte
		err := tx.QueryRowContext(ctx, `SELECT coalesce(json_agg(row_to_json(q) ORDER BY q.local_date DESC,q.division,q.kind),'[]') FROM
 (SELECT e.*,coalesce((SELECT json_agg(json_build_object('id',x.target_id,'position',x.position,'version',x.active_version,
 'versions',(SELECT json_agg(v.id ORDER BY v.revision DESC) FROM problem_versions v JOIN problem_approvals p ON p.version_id=v.id WHERE v.draft_id=x.draft_id AND v.division=e.division))
 ORDER BY x.position) FROM active_event_targets x WHERE x.event_id=e.id),'[]') AS targets FROM event_operations e)q`).Scan(&data)
		return json.RawMessage(data), err
	})
}

func validReason(s string) bool {
	return strings.TrimSpace(s) != "" && utf8.RuneCountInString(s) <= 500
}
func (s Service) incident(ctx context.Context, t []byte, id string, in incidentInput) (any, error) {
	in.Reason = strings.TrimSpace(in.Reason)
	if in.Revision == nil || !validReason(in.Reason) {
		return nil, invalid
	}
	return s.run(ctx, t, "event.manage", false, func(ctx context.Context, tx *sql.Tx, a actor) (any, error) {
		var kind string
		err := tx.QueryRowContext(ctx, "SELECT kind FROM event_operations WHERE id=$1", id).Scan(&kind)
		if errors.Is(err, sql.ErrNoRows) {
			return nil, missing
		}
		if err != nil {
			return nil, err
		}
		table := "contests"
		if kind == "daily" {
			table = "daily_events"
		}
		var revision int
		err = tx.QueryRowContext(ctx, "SELECT revision FROM "+table+" WHERE id=$1 FOR UPDATE", id).Scan(&revision)
		if err != nil {
			return nil, err
		}
		if revision != *in.Revision {
			return nil, conflict
		}
		var before []byte
		var state string
		err = tx.QueryRowContext(ctx, "SELECT row_to_json(e),state FROM event_operations e WHERE id=$1", id).Scan(&before, &state)
		if err != nil {
			return nil, err
		}
		if err = changeEvent(ctx, tx, table, id, state, in); err != nil {
			return nil, err
		}
		_, err = tx.ExecContext(ctx, "UPDATE "+table+" SET revision=revision+1 WHERE id=$1", id)
		if err != nil {
			return nil, err
		}
		_, err = tx.ExecContext(ctx, `INSERT INTO event_incidents(event_id,revision,actor_id,action,target_id,reason,before_state,after_state)
 SELECT id,revision,$2,$3,nullif($4,'')::uuid,$5,$6::jsonb,to_jsonb(e)||jsonb_build_object('version',$7::text) FROM event_operations e WHERE id=$1`, id, a.id, in.Action, in.Target, in.Reason, string(before), in.Version)
		if err != nil {
			return nil, err
		}
		return map[string]int{"revision": revision + 1}, record(ctx, tx, a, "event."+in.Action, kind, id, state, in.Action, "event_incident")
	})
}
