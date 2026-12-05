package access

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

type policyInput struct {
	Kind, Division, Date, Reason string
	Minutes                      int
	Points                       []int
}

func (s Service) futurePolicy(ctx context.Context, t []byte, in policyInput) (any, error) {
	if _, err := time.Parse("2006-01-02", in.Date); err != nil || in.Minutes < 1 || in.Minutes > 1440 || !validReason(in.Reason) {
		return nil, invalid
	}
	for _, p := range in.Points {
		if p < 1 || p > 1000000 {
			return nil, invalid
		}
	}
	return s.run(ctx, t, "event.manage", false, func(ctx context.Context, tx *sql.Tx, a actor) (any, error) {
		if err := dailyLock(ctx, tx); err != nil {
			return nil, err
		}
		var row *sql.Row
		switch in.Kind {
		case "daily":
			if (in.Division != "senior" && in.Division != "junior") || len(in.Points) != 1 {
				return nil, invalid
			}
			row = tx.QueryRowContext(ctx, `INSERT INTO daily_policies(division,effective_date,duration_minutes,points,allowed_topics,easy_weight,medium_weight,hard_weight)
 SELECT division,$1,$2,$3,allowed_topics,easy_weight,medium_weight,hard_weight FROM daily_policies WHERE division=$4 AND effective_date<$1::date
 AND $1::date>(now() AT TIME ZONE 'Asia/Kolkata')::date ORDER BY effective_date DESC LIMIT 1 ON CONFLICT DO NOTHING RETURNING id`, in.Date, in.Minutes, in.Points[0], in.Division)
		case "contest":
			if len(in.Points) != 4 {
				return nil, invalid
			}
			row = tx.QueryRowContext(ctx, `INSERT INTO contest_policies(effective_date,start_time,duration_minutes,slot_points,wrong_minutes,rules)
 SELECT $1,start_time,$2,ARRAY[$3,$4,$5,$6]::integer[],wrong_minutes,rules FROM contest_policies WHERE effective_date<$1::date
 AND $1::date>(now() AT TIME ZONE 'Asia/Kolkata')::date ORDER BY effective_date DESC LIMIT 1 ON CONFLICT DO NOTHING RETURNING id`, in.Date, in.Minutes, in.Points[0], in.Points[1], in.Points[2], in.Points[3])
		default:
			return nil, invalid
		}
		var id string
		err := row.Scan(&id)
		if errors.Is(err, sql.ErrNoRows) {
			return nil, conflict
		}
		if err != nil {
			return nil, err
		}
		return map[string]string{"id": id}, record(ctx, tx, a, "policy.schedule", in.Kind+"_policy", id, "new", in.Date, in.Reason)
	})
}
