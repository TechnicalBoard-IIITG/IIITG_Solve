package access

import (
	"context"
	"database/sql"
)

func changeEvent(ctx context.Context, tx *sql.Tx, table, id, state string, in incidentInput) error {
	if state == "cancelled" || state == "missed" {
		return conflict
	}
	if in.Target != "" && !uuidPattern.MatchString(in.Target) {
		return invalid
	}
	var result sql.Result
	var err error
	switch in.Action {
	case "rejudge":
		var found bool
		err = tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT FROM event_targets WHERE event_id=$1 AND ($2='' OR target_id=nullif($2,'')::uuid))`, id, in.Target).Scan(&found)
		if err != nil {
			return err
		}
		if !found {
			return conflict
		}
		_, err = tx.ExecContext(ctx, "SELECT queue_event_rejudge($1,nullif($2,'')::uuid)", id, in.Target)
		return err
	case "correct":
		if !uuidPattern.MatchString(in.Target) || !uuidPattern.MatchString(in.Version) {
			return invalid
		}
		result, err = tx.ExecContext(ctx, `INSERT INTO target_corrections(target_id,revision,before_version,after_version)
 SELECT x.target_id,$4,x.active_version,v.id FROM active_event_targets x JOIN event_operations e ON e.id=x.event_id
 JOIN problem_versions v ON v.draft_id=x.draft_id AND v.division=e.division JOIN problem_approvals p ON p.version_id=v.id
 WHERE x.event_id=$1 AND x.target_id=$2 AND v.id=$3 AND v.id<>x.active_version`, id, in.Target, in.Version, *in.Revision+1)
	case "cancel":
		if table == "daily_events" && state == "scheduled" {
			if _, err = tx.ExecContext(ctx, "UPDATE daily_events SET state='cancelled' WHERE id=$1", id); err != nil {
				return err
			}
		}
		if _, err = tx.ExecContext(ctx, "UPDATE "+table+" SET incident_state='cancelled' WHERE id=$1", id); err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, "SELECT cancel_event_awards($1)", id)
		return err
	case "pause":
		if state != "open" {
			return conflict
		}
		result, err = tx.ExecContext(ctx, "UPDATE "+table+" SET incident_state='paused' WHERE id=$1 AND closes_at>clock_timestamp()", id)
	case "resume":
		if state != "paused" {
			return conflict
		}
		result, err = tx.ExecContext(ctx, "UPDATE "+table+" SET incident_state='normal' WHERE id=$1 AND closes_at>clock_timestamp()", id)
	case "extend":
		if in.Deadline == nil {
			return invalid
		}
		if state != "open" && state != "paused" && state != "scheduled" {
			return conflict
		}
		result, err = tx.ExecContext(ctx, "UPDATE "+table+" SET closes_at=$2 WHERE id=$1 AND closes_at<$2 AND closes_at>clock_timestamp()", id, in.Deadline)
	default:
		return invalid
	}
	if err != nil {
		return err
	}
	if n, _ := result.RowsAffected(); n != 1 {
		return conflict
	}
	if in.Action == "correct" {
		_, err = tx.ExecContext(ctx, "SELECT queue_event_rejudge($1,$2)", id, in.Target)
		return err
	}
	return nil
}
