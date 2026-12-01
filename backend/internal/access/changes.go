package access

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strings"
)

type proposal struct {
	Target string `json:"target_id"`
	Role   string `json:"role"`
	Action string `json:"action"`
	Reason string `json:"reason"`
}

func (s Service) propose(ctx context.Context, t []byte, p proposal) (any, error) {
	return s.run(ctx, t, "role.manage", true, func(ctx context.Context, tx *sql.Tx, a actor) (any, error) {
		if !uuidPattern.MatchString(p.Target) || (p.Action != "grant" && p.Action != "revoke") {
			return nil, invalid
		}
		switch p.Reason {
		case "staff_assignment", "rotation", "access_review":
		default:
			return nil, invalid
		}
		if strings.EqualFold(p.Target, a.id) {
			return nil, forbidden
		}
		var targetOK, roleOK, assigned bool
		err := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT FROM users u JOIN student_roster r USING(email) WHERE u.id=$1 AND (r.active OR NOT $3)),
  EXISTS(SELECT FROM roles WHERE name=$2),EXISTS(SELECT FROM user_roles WHERE user_id=$1 AND role=$2)`, p.Target, p.Role, p.Action == "grant").Scan(&targetOK, &roleOK, &assigned)
		if err != nil {
			return nil, err
		}
		if !targetOK || !roleOK {
			return nil, invalid
		}
		if assigned == (p.Action == "grant") {
			return nil, conflict
		}
		var id string
		err = tx.QueryRowContext(ctx, `INSERT INTO role_changes(proposer_id,target_id,role,grant_role,reason) VALUES($1,$2,$3,$4,$5)
  ON CONFLICT DO NOTHING RETURNING id`, a.id, p.Target, p.Role, p.Action == "grant", p.Reason).Scan(&id)
		if errors.Is(err, sql.ErrNoRows) {
			return nil, conflict
		}
		if err != nil {
			return nil, err
		}
		return map[string]string{"id": id}, record(ctx, tx, a, "role.propose", "role_change", id, "absent", "pending", p.Reason)
	})
}

func (s Service) decide(ctx context.Context, t []byte, id, decision string) (any, error) {
	return s.run(ctx, t, "role.manage", true, func(ctx context.Context, tx *sql.Tx, a actor) (any, error) {
		if decision != "approve" && decision != "reject" {
			return nil, invalid
		}
		var proposer, target, role, state, reason string
		var grant bool
		err := tx.QueryRowContext(ctx, `SELECT proposer_id,target_id,role,grant_role,state,reason FROM role_changes WHERE id=$1 FOR UPDATE`, id).Scan(&proposer, &target, &role, &grant, &state, &reason)
		if errors.Is(err, sql.ErrNoRows) {
			return nil, missing
		}
		if err != nil {
			return nil, err
		}
		if a.id == proposer || a.id == target {
			return nil, forbidden
		}
		if state != "pending" {
			return nil, conflict
		}
		next := "rejected"
		if decision == "approve" {
			// Check the original proposer's live authority again before applying their request.
			var eligible bool
			err = tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT FROM users u JOIN student_roster r USING(email) JOIN user_roles ur ON ur.user_id=u.id
   JOIN role_permissions p USING(role) WHERE u.id=$1 AND r.active AND p.permission='role.manage' FOR SHARE OF r)`, proposer).Scan(&eligible)
			if err != nil {
				return nil, err
			}
			if !eligible {
				return nil, conflict
			}
			var result sql.Result
			before, after := role, "absent"
			if grant {
				before, after = after, before
				result, err = tx.ExecContext(ctx, `INSERT INTO user_roles(user_id,role) SELECT u.id,$2 FROM users u JOIN student_roster r USING(email)
    WHERE u.id=$1 AND r.active FOR SHARE OF r ON CONFLICT DO NOTHING`, target, role)
			} else {
				result, err = tx.ExecContext(ctx, "DELETE FROM user_roles WHERE user_id=$1 AND role=$2", target, role)
			}
			if err != nil {
				return nil, err
			}
			n, err := result.RowsAffected()
			if err != nil {
				return nil, err
			}
			if n != 1 {
				return nil, conflict
			}
			if _, err = tx.ExecContext(ctx, "DELETE FROM sessions WHERE user_id=$1", target); err != nil {
				return nil, err
			}
			if err = record(ctx, tx, a, "role.apply", "user", target, before, after, reason); err != nil {
				return nil, err
			}
			if !grant && role == "super_admin" {
				// A future re-grant must not revive proposals from an earlier appointment.
				_, err = tx.ExecContext(ctx, `WITH cancelled AS (UPDATE role_changes SET state='cancelled' WHERE proposer_id=$1 AND state='pending' RETURNING id)
     INSERT INTO audit_logs(request_id,actor_id,action,target_type,target_id,before_state,after_state,reason)
     SELECT $2,$3,'role.cancel','role_change',id,'pending','cancelled','access_review' FROM cancelled`, target, a.requestID, a.id)
				if err != nil {
					return nil, err
				}
			}
			next = "approved"
		}
		if _, err = tx.ExecContext(ctx, "UPDATE role_changes SET state=$2,reviewer_id=$3 WHERE id=$1", id, next, a.id); err != nil {
			return nil, err
		}
		return map[string]string{"state": next}, record(ctx, tx, a, "role.decide", "role_change", id, "pending", next, reason)
	})
}

func (s Service) pending(ctx context.Context, t []byte) (any, error) {
	return s.run(ctx, t, "role.manage", false, func(ctx context.Context, tx *sql.Tx, a actor) (any, error) {
		rows, err := tx.QueryContext(ctx, `SELECT row_to_json(p) FROM (SELECT id,proposer_id,target_id,role,grant_role,reason FROM role_changes WHERE state='pending' ORDER BY created_at,id) p`)
		if err != nil {
			return nil, err
		}
		defer rows.Close()
		list := []json.RawMessage{}
		for rows.Next() {
			var item []byte
			if err := rows.Scan(&item); err != nil {
				return nil, err
			}
			list = append(list, item)
		}
		return list, rows.Err()
	})
}
func (s Service) conflicts(ctx context.Context, t []byte, id string) (any, error) {
	return s.run(ctx, t, "conflict.read", false, func(ctx context.Context, tx *sql.Tx, a actor) (any, error) {
		rows, err := tx.QueryContext(ctx, "SELECT user_id FROM draft_conflicts WHERE draft_id=$1 ORDER BY user_id", id)
		if err != nil {
			return nil, err
		}
		defer rows.Close()
		ids := []string{}
		for rows.Next() {
			var user string
			if err := rows.Scan(&user); err != nil {
				return nil, err
			}
			ids = append(ids, user)
		}
		return ids, rows.Err()
	})
}
