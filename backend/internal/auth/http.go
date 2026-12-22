package auth

import (
	"crypto/hmac"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	"github.com/go-chi/chi/v5"
	"io"
	"log"
	"mime"
	"net/http"

	"iiitgsolve/backend/internal/access"
)

const sessionName = "iiitgsolve_session"
const challengeName = "iiitgsolve_challenge"

func (s Service) Register(r chi.Router) {
	r.Route("/api/v1", func(r chi.Router) {
		r.Use(func(next http.Handler) http.Handler {
			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Cache-Control", "no-store")
				next.ServeHTTP(w, r)
			})
		})
		r.Post("/auth/code", s.request)
		r.Post("/auth/verify", s.verify)
		r.Get("/me", s.me)
		r.Post("/auth/logout", s.logout)
		access.Service{ClosedBeta: s.ClosedBeta, DB: s.DB, Store: s.Store, ValidatorURL: s.ValidatorURL, MockRunURL: s.MockRunURL}.Register(r, func(r *http.Request) ([]byte, bool) {
			token := cookieValue(r, sessionName)
			if token == "" {
				return nil, false
			}
			return digest(token), hmac.Equal([]byte(csrf(token)), []byte(r.Header.Get("X-CSRF-Token")))
		})
	})
}

func payload(w http.ResponseWriter, r *http.Request, v any) bool {
	typ, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if typ != "application/json" {
		http.Error(w, "JSON required", 415)
		return false
	}
	if r.Body == nil {
		http.Error(w, "Invalid request", 400)
		return false
	}
	d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 2048))
	d.DisallowUnknownFields()
	if d.Decode(v) != nil || d.Decode(&struct{}{}) != io.EOF {
		http.Error(w, "Invalid request", 400)
		return false
	}
	return true
}

func (s Service) cookie(w http.ResponseWriter, name, value string, seconds int) {
	http.SetCookie(w, &http.Cookie{Name: name, Value: value, Path: "/api/v1", HttpOnly: true, Secure: s.SecureCookies, SameSite: http.SameSiteStrictMode, MaxAge: seconds})
}
func cookieValue(r *http.Request, name string) string {
	c, err := r.Cookie(name)
	if err != nil {
		return ""
	}
	return c.Value
}

func failed(w http.ResponseWriter, err error) {
	if errors.Is(err, ErrDenied) || errors.Is(err, sql.ErrNoRows) {
		http.Error(w, "Sign-in or eligibility verification required", 401)
		return
	}
	log.Print("authentication service error")
	http.Error(w, "Sign-in temporarily unavailable", 503)
}
func (s Service) request(w http.ResponseWriter, r *http.Request) {
	var in struct{ Email string }
	if !payload(w, r, &in) {
		return
	}
	browser, err := s.Issue(r.Context(), in.Email)
	if err != nil {
		failed(w, err)
		return
	}
	if browser != "" {
		s.cookie(w, challengeName, browser, 600)
	}
	w.WriteHeader(http.StatusAccepted)
}
func (s Service) verify(w http.ResponseWriter, r *http.Request) {
	var in struct{ Email, Code string }
	if !payload(w, r, &in) {
		return
	}
	email, err := Email(in.Email)
	if err != nil {
		failed(w, err)
		return
	}
	ctx := r.Context()
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		failed(w, err)
		return
	}
	defer tx.Rollback()
	err = consume(ctx, tx, email, cookieValue(r, challengeName), in.Code)
	if errors.Is(err, ErrDenied) {
		if commitErr := tx.Commit(); commitErr != nil {
			failed(w, commitErr)
			return
		}
	}
	if err != nil {
		failed(w, err)
		return
	}
	var id string
	var active bool
	err = tx.QueryRowContext(ctx, "SELECT active FROM student_roster WHERE email=$1 FOR SHARE", email).Scan(&active)
	if errors.Is(err, sql.ErrNoRows) || (err == nil && !active) {
		if err = tx.Commit(); err != nil {
			failed(w, err)
			return
		}
		failed(w, ErrDenied)
		return
	}
	if err != nil {
		failed(w, err)
		return
	}
	err = tx.QueryRowContext(ctx, `INSERT INTO users(email) VALUES($1) ON CONFLICT(email) DO UPDATE SET verified_at=now() RETURNING id`, email).Scan(&id)
	if err != nil {
		failed(w, err)
		return
	}
	token, err := secret()
	if err != nil {
		failed(w, err)
		return
	}
	var division sql.NullString
	err = tx.QueryRowContext(ctx, "SELECT monthly_division($1,now())", id).Scan(&division)
	if err != nil {
		failed(w, err)
		return
	}
	if !division.Valid {
		if err = tx.Commit(); err != nil {
			failed(w, err)
			return
		}
		failed(w, ErrDenied)
		return
	}
	_, err = tx.ExecContext(ctx, `DELETE FROM sessions WHERE token_digest=$1 OR expires_at<=now()`, digest(cookieValue(r, sessionName)))
	if err != nil {
		failed(w, err)
		return
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO sessions(token_digest,user_id,expires_at) VALUES($1,$2,now()+interval '12 hours')`, digest(token), id)
	if err != nil {
		failed(w, err)
		return
	}
	if err = tx.Commit(); err != nil {
		failed(w, err)
		return
	}
	s.cookie(w, challengeName, "", -1)
	s.cookie(w, sessionName, token, 43200)
	w.WriteHeader(http.StatusNoContent)
}

func csrf(token string) string {
	return base64.RawURLEncoding.EncodeToString(codeDigest(token, "logout csrf"))
}
func (s Service) me(w http.ResponseWriter, r *http.Request) {
	token := cookieValue(r, sessionName)
	if token == "" {
		failed(w, ErrDenied)
		return
	}
	var email string
	var division sql.NullString
	err := s.DB.QueryRowContext(r.Context(), `SELECT u.email, monthly_division(u.id,now()) FROM users u JOIN sessions s ON u.id=s.user_id WHERE s.token_digest=$1 AND s.expires_at>now()`, digest(token)).Scan(&email, &division)
	if err != nil {
		failed(w, err)
		return
	}
	if !division.Valid {
		failed(w, ErrDenied)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"email": email, "csrf": csrf(token), "division": division.String})
}
func (s Service) logout(w http.ResponseWriter, r *http.Request) {
	token := cookieValue(r, sessionName)
	if token == "" || !hmac.Equal([]byte(csrf(token)), []byte(r.Header.Get("X-CSRF-Token"))) {
		http.Error(w, "Invalid request", 403)
		return
	}
	if _, err := s.DB.ExecContext(r.Context(), "DELETE FROM sessions WHERE token_digest=$1", digest(token)); err != nil {
		failed(w, err)
		return
	}
	s.cookie(w, sessionName, "", -1)
	w.WriteHeader(http.StatusNoContent)
}
