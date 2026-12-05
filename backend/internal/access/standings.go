package access

import (
	"context"
	"database/sql"
)

type standing struct {
	Rank          int64 `json:"rank"`
	Competitor    int64 `json:"competitor"`
	Mine          bool  `json:"mine"`
	Points        int64 `json:"points"`
	Solves        int64 `json:"solves"`
	ContestPoints int64 `json:"contest_points"`
	Penalty       int64 `json:"penalty_minutes"`
}
type board struct {
	Month       string     `json:"month"`
	Division    string     `json:"division"`
	Provisional bool       `json:"provisional"`
	Rows        []standing `json:"rows"`
}

func (s Service) standings(ctx context.Context, token []byte) (any, error) {
	return s.run(ctx, token, "", false, func(ctx context.Context, tx *sql.Tx, a actor) (any, error) {
		b := board{Provisional: true, Rows: []standing{}}
		var division sql.NullString
		err := tx.QueryRowContext(ctx, `SELECT monthly_division($1,now()),to_char(now() AT TIME ZONE 'Asia/Kolkata','YYYY-MM')`, a.id).Scan(&division, &b.Month)
		if err != nil {
			return nil, err
		}
		if !division.Valid {
			return nil, forbidden
		}
		b.Division = division.String
		rows, err := tx.QueryContext(ctx, `WITH awards AS (
 SELECT owner_id,points,0 AS contest_points,0::bigint AS penalty FROM daily_net_scores WHERE month=($1 || '-01')::date AND division=$2
 UNION ALL SELECT owner_id,points,points,penalty FROM contest_solve_scores WHERE month=($1 || '-01')::date AND division=$2
 ),totals AS (
 SELECT owner_id,sum(points) AS points,count(*) AS solves,sum(contest_points) AS contest_points,sum(penalty) AS penalty FROM awards GROUP BY owner_id)
 SELECT rank() OVER(ORDER BY points DESC,contest_points DESC,penalty),u.competitor_number,
 u.id=$3,points,solves,contest_points,penalty FROM totals JOIN users u ON u.id=owner_id
 ORDER BY 1,u.competitor_number`, b.Month, b.Division, a.id)
		if err != nil {
			return nil, err
		}
		defer rows.Close()
		for rows.Next() {
			var entry standing
			if err = rows.Scan(&entry.Rank, &entry.Competitor, &entry.Mine, &entry.Points, &entry.Solves, &entry.ContestPoints, &entry.Penalty); err != nil {
				return nil, err
			}
			b.Rows = append(b.Rows, entry)
		}
		return b, rows.Err()
	})
}
