package access

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
)

// Only return title and event metadata while the caller's own division is open.
func (s Service) today(ctx context.Context, t []byte) (any, error) {
	return s.run(ctx, t, "", false, func(ctx context.Context, tx *sql.Tx, a actor) (any, error) {
		var data []byte
		err := tx.QueryRowContext(ctx, `SELECT json_build_object('event_id',e.id,'division',e.division,'title',v.title,
  'opens_at',e.opens_at,'closes_at',e.closes_at,'points',p.points,'state','open')
  FROM daily_events e JOIN daily_policies p ON p.id=e.policy_id JOIN active_event_targets x ON x.target_id=e.id
  JOIN problem_versions v ON v.id=x.active_version WHERE e.incident_state='normal' AND e.state='open' AND e.opens_at<=now() AND now()<e.closes_at
  AND e.division=monthly_division($1,e.opens_at) ORDER BY e.local_date DESC LIMIT 1`, a.id).Scan(&data)
		if errors.Is(err, sql.ErrNoRows) {
			return map[string]string{"state": "unavailable"}, nil
		}
		return json.RawMessage(data), err
	})
}
