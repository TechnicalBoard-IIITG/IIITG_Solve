package access

import (
	"context"
	"database/sql"
	_ "embed"
	"encoding/json"
	"net/http"
	"strings"
	"unicode/utf8"
)

//go:embed notifications.sql
var notificationsQuery string

func (s Service) notifications(r *http.Request, session []byte) (any, error) {
	return s.run(r.Context(), session, "", false, func(ctx context.Context, tx *sql.Tx, a actor) (any, error) {
		var data json.RawMessage
		err := tx.QueryRowContext(ctx, notificationsQuery, a.id).Scan(&data)
		return data, err
	})
}

func (s Service) publishAnnouncement(r *http.Request, session []byte) (any, error) {
	var in struct{ Division, Title, Body string }
	if err := decode(r, &in); err != nil {
		return nil, err
	}
	in.Title = strings.TrimSpace(in.Title)
	in.Body = strings.TrimSpace(in.Body)
	if in.Division != "" && in.Division != "junior" && in.Division != "senior" ||
		in.Title == "" || utf8.RuneCountInString(in.Title) > 100 || in.Body == "" || utf8.RuneCountInString(in.Body) > 500 {
		return nil, invalid
	}
	return s.run(r.Context(), session, "event.manage", false, func(ctx context.Context, tx *sql.Tx, a actor) (any, error) {
		var id string
		err := tx.QueryRowContext(ctx, `INSERT INTO announcements(author_id,division,title,body)
		 VALUES($1,NULLIF($2,''),$3,$4) RETURNING id`, a.id, in.Division, in.Title, in.Body).Scan(&id)
		if err != nil {
			return nil, err
		}
		return map[string]string{"id": id}, record(ctx, tx, a, "announcement.publish", "announcement", id, "", "published", "student notice")
	})
}
