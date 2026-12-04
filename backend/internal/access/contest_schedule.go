package access

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

type contestPlan struct {
	Date     string `json:"date"`
	Division string `json:"division"`
}

func (s Service) planContest(ctx context.Context, t []byte, in contestPlan) (any, error) {
	day, err := time.Parse("2006-01-02", in.Date)
	if err != nil || day.Weekday() != time.Sunday || (in.Division != "junior" && in.Division != "senior") {
		return nil, invalid
	}
	return s.run(ctx, t, "event.manage", false, func(ctx context.Context, tx *sql.Tx, a actor) (any, error) {
		if err := dailyLock(ctx, tx); err != nil {
			return nil, err
		}
		var id string
		err := tx.QueryRowContext(ctx, `INSERT INTO contests(division,local_date,policy_id,opens_at,closes_at)
 SELECT $1,$2,p.id,w.start,w.start+make_interval(mins=>p.duration_minutes)
 FROM (SELECT * FROM contest_policies WHERE effective_date<=$2::date ORDER BY effective_date DESC LIMIT 1)p
 CROSS JOIN LATERAL(SELECT ($2::date+p.start_time) AT TIME ZONE 'Asia/Kolkata' AS start)w
 WHERE w.start>clock_timestamp() ON CONFLICT DO NOTHING RETURNING id`, in.Division, in.Date).Scan(&id)
		if errors.Is(err, sql.ErrNoRows) {
			return nil, conflict
		}
		if err != nil {
			return nil, err
		}
		res, err := tx.ExecContext(ctx, `WITH pool AS (
 SELECT v.*,random() AS draw FROM approved_problem_pool v WHERE v.division=$2
 AND NOT EXISTS(SELECT FROM daily_assignments d WHERE d.draft_id=v.draft_id)
 AND NOT EXISTS(SELECT FROM daily_reserves d WHERE d.draft_id=v.draft_id)
 ORDER BY draw LIMIT 4), slots AS (SELECT pool.*,row_number() OVER(ORDER BY draw)::int AS n FROM pool)
 INSERT INTO contest_slots(contest_id,division,position,points,draft_id,version_id)
 SELECT c.id,c.division,n,p.slot_points[n],s.draft_id,s.id FROM slots s JOIN contests c ON c.id=$1 JOIN contest_policies p ON p.id=c.policy_id`, id, in.Division)
		if err != nil {
			return nil, err
		}
		if n, _ := res.RowsAffected(); n != 4 {
			return nil, conflict
		}
		return map[string]string{"id": id}, record(ctx, tx, a, "contest.schedule", "contest", id, "unassigned", "scheduled", "approved_draw")
	})
}
