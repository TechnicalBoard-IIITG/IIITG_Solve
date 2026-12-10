package access

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"time"
)

type championshipRequest struct {
	Month     string
	Division  string
	Version   int
	Recipient string
	Reference string
}

type championshipOp func(context.Context, *sql.Tx, actor, championshipRequest) (any, error)

func (s Service) championshipRoute(permission string, op championshipOp) endpoint {
	return func(r *http.Request, token []byte) (any, error) {
		var in championshipRequest
		if decode(r, &in) != nil {
			return nil, invalid
		}
		if _, err := time.Parse("2006-01", in.Month); err != nil || (in.Division != "junior" && in.Division != "senior") {
			return nil, invalid
		}
		in.Month += "-01"
		return s.run(r.Context(), token, permission, false, func(ctx context.Context, tx *sql.Tx, a actor) (any, error) {
			return op(ctx, tx, a, in)
		})
	}
}

func monthCheck(ctx context.Context, tx *sql.Tx, a actor, in championshipRequest) (any, error) {
	var data json.RawMessage
	err := tx.QueryRowContext(ctx, "SELECT coalesce(json_agg(reason),'[]') FROM championship_blockers($1,$2)", in.Month, in.Division).Scan(&data)
	return data, err
}
