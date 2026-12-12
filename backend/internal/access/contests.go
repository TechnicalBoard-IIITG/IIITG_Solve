package access

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"time"
)

const contestQuery = `SELECT json_build_object('server_time',now(),'contests',
 coalesce(json_agg(q ORDER BY q.opens_at),'[]')) FROM (
 SELECT c.id,c.division,c.opens_at,c.closes_at,c.policy_id,p.rules,r.owner_id IS NOT NULL AS registered,
 CASE WHEN c.incident_state<>'normal' THEN c.incident_state WHEN now()<opens_at THEN 'upcoming' WHEN now()<closes_at THEN 'open' ELSE 'closed' END AS state,
 coalesce((SELECT json_agg(json_build_object('id',s.id,'position',s.position,'title',v.title,'points',s.points) ORDER BY s.position)
 FROM contest_slots s JOIN active_event_targets x ON x.target_id=s.id JOIN problem_versions v ON v.id=x.active_version WHERE s.contest_id=c.id
 AND c.incident_state='normal' AND r.owner_id IS NOT NULL AND now()>=opens_at AND now()<closes_at),'[]') AS problems,
 coalesce((SELECT json_agg(json_build_object('id',q.id,'question',q.question,'answer',q.answer) ORDER BY q.created_at)
 FROM contest_questions q WHERE q.contest_id=c.id AND r.owner_id IS NOT NULL AND (q.answer IS NOT NULL OR q.owner_id=$1)),'[]') AS questions,
 coalesce((SELECT json_agg(json_build_object('rank',z.rank,'competitor',u.competitor_number,'mine',u.id=$1,
 'points',z.points,'penalty',z.penalty) ORDER BY z.rank,u.competitor_number)
 FROM contest_standings z JOIN users u ON u.id=z.owner_id WHERE z.contest_id=c.id AND c.incident_state<>'cancelled' AND now()>=c.opens_at),'[]') AS standings
 FROM contests c JOIN contest_policies p ON p.id=c.policy_id
 LEFT JOIN contest_registrations r ON r.contest_id=c.id AND r.owner_id=$1
 WHERE c.closes_at>now()-interval '7 days' AND c.division=contest_division($1,c.opens_at))q`

func (s Service) contestRoute() endpoint {
	// Reuse the plan on each pooled connection. Division, visibility and
	// standings are still evaluated inside each student's own transaction.
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	stmt, prepareErr := s.DB.PrepareContext(ctx, contestQuery)
	return func(r *http.Request, t []byte) (any, error) {
		return s.run(r.Context(), t, "", false, func(ctx context.Context, tx *sql.Tx, a actor) (any, error) {
			var data json.RawMessage
			if prepareErr != nil {
				// The database may still be starting when routes are registered.
				err := tx.QueryRowContext(ctx, contestQuery, a.id).Scan(&data)
				return data, err
			}
			err := tx.StmtContext(ctx, stmt).QueryRowContext(ctx, a.id).Scan(&data)
			return data, err
		})
	}
}

type acceptance struct {
	Policy   string `json:"policy_id"`
	Accepted bool   `json:"accepted"`
}

func (s Service) registerContest(ctx context.Context, t []byte, id string, in acceptance) (any, error) {
	if !in.Accepted || !uuidPattern.MatchString(in.Policy) {
		return nil, invalid
	}
	return s.run(ctx, t, "", false, func(ctx context.Context, tx *sql.Tx, a actor) (any, error) {
		var policy string
		err := tx.QueryRowContext(ctx, `SELECT policy_id FROM contests WHERE id=$1 AND incident_state='normal' AND division=contest_division($2,opens_at)
 AND clock_timestamp()<closes_at FOR SHARE`, id, a.id).Scan(&policy)
		if errors.Is(err, sql.ErrNoRows) {
			return nil, missing
		}
		if err != nil {
			return nil, err
		}
		if policy != in.Policy {
			return nil, conflict
		}
		_, err = tx.ExecContext(ctx, `INSERT INTO contest_registrations(contest_id,owner_id,policy_id) VALUES($1,$2,$3) ON CONFLICT DO NOTHING`, id, a.id, policy)
		return map[string]bool{"registered": true}, err
	})
}
