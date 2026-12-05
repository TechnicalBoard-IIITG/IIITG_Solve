package access

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
)

func (s Service) notices(ctx context.Context, t []byte) (any, error) {
	return s.run(ctx, t, "", false, func(ctx context.Context, tx *sql.Tx, a actor) (any, error) {
		var data []byte
		err := tx.QueryRowContext(ctx, `SELECT coalesce(json_agg(row_to_json(q) ORDER BY occurred_at DESC),'[]') FROM
 (SELECT e.kind,e.division,e.local_date,i.action,i.reason,i.occurred_at,i.after_state->>'closes_at' AS closes_at
 FROM event_incidents i JOIN event_operations e ON e.id=i.event_id
 WHERE e.division=contest_division($1,e.opens_at) ORDER BY i.occurred_at DESC LIMIT 50)q`, a.id).Scan(&data)
		return json.RawMessage(data), err
	})
}
func (s Service) windowStatus(ctx context.Context, t []byte, id string) (any, error) {
	return s.run(ctx, t, "", false, func(ctx context.Context, tx *sql.Tx, a actor) (any, error) {
		var data []byte
		err := tx.QueryRowContext(ctx, `SELECT json_build_object('state',e.state,'revision',e.revision,'closes_at',e.closes_at,'server_time',clock_timestamp(),
 'notice',(SELECT i.reason FROM event_incidents i WHERE i.event_id=e.id ORDER BY revision DESC LIMIT 1))
 FROM event_targets x JOIN event_operations e ON e.id=x.event_id WHERE x.target_id=$1 AND e.division=contest_division($2,e.opens_at)
 AND (e.kind='daily' OR EXISTS(SELECT FROM contest_registrations r WHERE r.contest_id=e.id AND r.owner_id=$2))`, id, a.id).Scan(&data)
		if errors.Is(err, sql.ErrNoRows) {
			return nil, missing
		}
		return json.RawMessage(data), err
	})
}
