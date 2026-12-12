package access

import (
	"context"
	"database/sql"
	_ "embed"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"
)

//go:embed reconciliation.sql
var reconciliationQuery string

func (s Service) reconcileEvent(r *http.Request, token []byte) (any, error) {
	return s.run(r.Context(), token, "event.manage", false, func(ctx context.Context, tx *sql.Tx, _ actor) (any, error) {
		var data json.RawMessage
		err := tx.QueryRowContext(ctx, reconciliationQuery, chi.URLParam(r, "id")).Scan(&data)
		if errors.Is(err, sql.ErrNoRows) {
			return nil, missing
		}
		return data, err
	})
}
