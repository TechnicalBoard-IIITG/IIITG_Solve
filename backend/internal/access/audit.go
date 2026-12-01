package access

import (
	"context"
	"database/sql"
	"encoding/json"
)

// Callers pass controlled labels and identifiers; arbitrary payloads and
// private resource content never enter the audit record.
func record(ctx context.Context, tx *sql.Tx, a actor, action, kind, id, before, after, reason string) error {
	_, err := tx.ExecContext(ctx, `INSERT INTO audit_logs(request_id,actor_id,action,target_type,target_id,before_state,after_state,reason)
 VALUES($1,$2,$3,$4,$5,$6,$7,$8)`, a.requestID, a.id, action, kind, id, before, after, reason)
	return err
}
func (s Service) audit(ctx context.Context, t []byte, before int64) (any, error) {
	return s.run(ctx, t, "audit.read", false, func(ctx context.Context, tx *sql.Tx, a actor) (any, error) {
		rows, err := tx.QueryContext(ctx, `SELECT row_to_json(entry) FROM (SELECT id,request_id,actor_id,action,target_type,target_id,
  before_state,after_state,reason,occurred_at FROM audit_logs WHERE $1::bigint=0 OR id<$1 ORDER BY id DESC LIMIT 100) entry`, before)
		if err != nil {
			return nil, err
		}
		defer rows.Close()
		entries := []json.RawMessage{}
		for rows.Next() {
			var item []byte
			if err := rows.Scan(&item); err != nil {
				return nil, err
			}
			entries = append(entries, item)
		}
		return entries, rows.Err()
	})
}
