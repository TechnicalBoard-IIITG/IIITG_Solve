package access

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
)

func (s Service) dailyBoard(ctx context.Context, t []byte) (any, error) {
	return s.run(ctx, t, "event.manage", false, func(ctx context.Context, tx *sql.Tx, a actor) (any, error) {
		var board []byte
		err := tx.QueryRowContext(ctx, `SELECT json_build_object(
   'events',coalesce((SELECT json_agg(row_to_json(q) ORDER BY q.local_date,q.division) FROM (
    SELECT e.id,e.division,e.local_date,e.state,x.method,
     (SELECT kind FROM daily_alerts WHERE event_id=e.id AND resolved_at IS NULL LIMIT 1) AS alert,
     ARRAY(SELECT version_id FROM daily_candidates(e.id,true) ORDER BY version_id) AS reserves
    FROM daily_events e LEFT JOIN daily_assignments x ON x.event_id=e.id
    WHERE e.local_date>=(now() AT TIME ZONE 'Asia/Kolkata')::date-1 OR
     EXISTS(SELECT FROM daily_alerts WHERE event_id=e.id AND resolved_at IS NULL)) q),'[]'),
   'available',coalesce((SELECT json_agg(row_to_json(q)) FROM (SELECT v.id,v.division FROM approved_problem_pool v
    WHERE NOT EXISTS(SELECT FROM daily_reserves r WHERE r.draft_id=v.draft_id)
    AND NOT EXISTS(SELECT FROM daily_assignments x WHERE x.draft_id=v.draft_id) ORDER BY v.division,v.id) q),'[]'))`).Scan(&board)
		return json.RawMessage(board), err
	})
}

func dailyLock(ctx context.Context, tx *sql.Tx) error {
	_, err := tx.ExecContext(ctx, "SELECT pg_advisory_xact_lock(240601)")
	return err
}
func (s Service) designateReserve(ctx context.Context, t []byte, id string) (any, error) {
	return s.run(ctx, t, "event.manage", false, func(ctx context.Context, tx *sql.Tx, a actor) (any, error) {
		if err := dailyLock(ctx, tx); err != nil {
			return nil, err
		}
		var selected string
		err := tx.QueryRowContext(ctx, `INSERT INTO daily_reserves(draft_id,version_id,division,designated_by)
   SELECT v.draft_id,v.id,v.division,$2 FROM approved_problem_pool v WHERE v.id=$1
   AND NOT EXISTS(SELECT FROM daily_assignments x WHERE x.draft_id=v.draft_id)
   ON CONFLICT DO NOTHING RETURNING version_id`, id, a.id).Scan(&selected)
		if errors.Is(err, sql.ErrNoRows) {
			return nil, conflict
		}
		if err != nil {
			return nil, err
		}
		return map[string]string{"version_id": selected}, record(ctx, tx, a, "daily.designate", "version", selected, "available", "reserve", "emergency_inventory")
	})
}

type dailyResolution struct {
	Action    string
	VersionID string `json:"version_id"`
}

func (s Service) resolveDaily(ctx context.Context, t []byte, event string, in dailyResolution) (any, error) {
	return s.run(ctx, t, "event.manage", false, func(ctx context.Context, tx *sql.Tx, a actor) (any, error) {
		if err := dailyLock(ctx, tx); err != nil {
			return nil, err
		}
		var allowed bool
		err := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT FROM daily_events e JOIN daily_alerts l ON l.event_id=e.id
   WHERE e.id=$1 AND e.state='scheduled' AND e.closes_at>clock_timestamp() AND l.kind='pool_empty' AND l.resolved_at IS NULL
   AND NOT EXISTS(SELECT FROM daily_assignments x WHERE x.event_id=e.id)
   AND NOT EXISTS(SELECT FROM daily_candidates(e.id,false)))`, event).Scan(&allowed)
		if err != nil {
			return nil, err
		}
		if !allowed {
			return nil, conflict
		}
		var after string
		switch in.Action {
		case "cancel":
			if in.VersionID != "" {
				return nil, invalid
			}
			_, err = tx.ExecContext(ctx, "UPDATE daily_events SET state='cancelled' WHERE id=$1", event)
			after = "cancelled"
		case "reserve":
			if !uuidPattern.MatchString(in.VersionID) {
				return nil, invalid
			}
			var res sql.Result
			res, err = tx.ExecContext(ctx, `INSERT INTO daily_assignments(event_id,division,draft_id,version_id,method,algorithm,candidate_count,actor_id)
   SELECT $1,c.division,c.draft_id,c.version_id,'approved_reserve','coordinator-v1',c.n,$3 FROM
    (SELECT p.*,count(*) OVER() AS n FROM daily_candidates($1,true) p)c WHERE c.version_id=$2`, event, in.VersionID, a.id)
			if err == nil {
				n, e := res.RowsAffected()
				if e != nil {
					return nil, e
				}
				if n != 1 {
					return nil, conflict
				}
			}
			after = "reserved"
		default:
			return nil, invalid
		}
		if err != nil {
			return nil, err
		}
		if _, err = tx.ExecContext(ctx, "UPDATE daily_alerts SET resolved_at=clock_timestamp() WHERE event_id=$1 AND resolved_at IS NULL", event); err != nil {
			return nil, err
		}
		return map[string]string{"state": after}, record(ctx, tx, a, "daily."+in.Action, "daily_event", event, "unassigned", after, "pool_exhausted")
	})
}
