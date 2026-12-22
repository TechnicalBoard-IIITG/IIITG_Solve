package access

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
)

type noopConnector struct{}

func (noopConnector) Connect(context.Context) (driver.Conn, error) { return noopConn{}, nil }
func (noopConnector) Driver() driver.Driver                        { return nil }

type noopConn struct{}

func (noopConn) Prepare(string) (driver.Stmt, error) { return noopStmt{}, nil }
func (noopConn) Close() error                        { return nil }
func (noopConn) Begin() (driver.Tx, error)           { return nil, errors.New("unused") }

type noopStmt struct{}

func (noopStmt) Close() error                               { return nil }
func (noopStmt) NumInput() int                              { return -1 }
func (noopStmt) Exec([]driver.Value) (driver.Result, error) { return nil, errors.New("unused") }
func (noopStmt) Query([]driver.Value) (driver.Rows, error)  { return nil, errors.New("unused") }

func TestDecode(t *testing.T) {
	type payload struct {
		Name string `json:"name"`
	}

	t.Run("accepts application/json", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"name":"alice"}`))
		req.Header.Set("Content-Type", "application/json")
		var got payload
		if err := decode(req, &got); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got.Name != "alice" {
			t.Fatalf("got Name=%q, want %q", got.Name, "alice")
		}
	})

	t.Run("accepts application/json with charset", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"name":"bob"}`))
		req.Header.Set("Content-Type", "application/json; charset=utf-8")
		var got payload
		if err := decode(req, &got); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got.Name != "bob" {
			t.Fatalf("got Name=%q, want %q", got.Name, "bob")
		}
	})

	rejectCases := []struct {
		name        string
		contentType string
		body        string
	}{
		{
			name:        "wrong content type",
			contentType: "text/plain",
			body:        `{"name":"alice"}`,
		},
		{
			name:        "unknown field",
			contentType: "application/json",
			body:        `{"name":"alice","extra":1}`,
		},
		{
			name:        "trailing json token",
			contentType: "application/json",
			body:        `{"name":"alice"}{}`,
		},
		{
			name:        "malformed json",
			contentType: "application/json",
			body:        `{"name":`,
		},
	}

	t.Run("nil body", func(t *testing.T) {
		req := &http.Request{Header: http.Header{"Content-Type": []string{"application/json"}}}
		var got payload
		if err := decode(req, &got); !errors.Is(err, invalid) {
			t.Fatalf("decode(nil body) err = %v, want invalid", err)
		}
	})

	for _, tc := range rejectCases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(tc.body))
			req.Header.Set("Content-Type", tc.contentType)
			var got payload
			err := decode(req, &got)
			if !errors.Is(err, invalid) {
				t.Fatalf("decode() err = %v, want errors.Is(err, invalid)", err)
			}
		})
	}
}

func TestRespondErrors(t *testing.T) {
	cases := []struct {
		name       string
		err        error
		wantStatus int
		wantSubstr string
		denySubstr string
	}{
		{name: "validatorUnavailable", err: validatorUnavailable, wantStatus: 503},
		{name: "judgeUnavailable", err: judgeUnavailable, wantStatus: 503},
		{name: "unavailable", err: unavailable, wantStatus: 401},
		{name: "forbidden", err: forbidden, wantStatus: 403},
		{name: "missing", err: missing, wantStatus: 404},
		{name: "invalid", err: invalid, wantStatus: 400},
		{name: "conflict", err: conflict, wantStatus: 409},
		{name: "unknown error", err: errors.New("boom"), wantStatus: 500},
		{
			name:       "wrapped invalid exposes message",
			err:        fmt.Errorf("bad input: %w", invalid),
			wantStatus: 400,
			wantSubstr: "bad input",
		},
		{
			name:       "wrapped missing hides detail",
			err:        fmt.Errorf("secret detail: %w", missing),
			wantStatus: 404,
			denySubstr: "secret detail",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			respond(w, nil, tc.err)
			if w.Code != tc.wantStatus {
				t.Fatalf("status = %d, want %d (body=%q)", w.Code, tc.wantStatus, w.Body.String())
			}
			body := w.Body.String()
			if tc.wantSubstr != "" && !strings.Contains(body, tc.wantSubstr) {
				t.Fatalf("body = %q, want substring %q", body, tc.wantSubstr)
			}
			if tc.denySubstr != "" && strings.Contains(body, tc.denySubstr) {
				t.Fatalf("body = %q, must not contain %q", body, tc.denySubstr)
			}
		})
	}
}

func TestRespondJSON(t *testing.T) {
	w := httptest.NewRecorder()
	respond(w, map[string]int{"ok": 1}, nil)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", w.Code, http.StatusOK)
	}
	if ct := w.Header().Get("Content-Type"); ct != "application/json" {
		t.Fatalf("Content-Type = %q, want %q", ct, "application/json")
	}
	var got map[string]int
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatalf("invalid JSON payload %q: %v", w.Body.String(), err)
	}
	if got["ok"] != 1 {
		t.Fatalf("got payload %v, want map[ok:1]", got)
	}
}

func TestRegisterGuardsAndClosedBeta(t *testing.T) {
	newRouter := func(closedBeta bool, creds Credentials) *chi.Mux {
		db := sql.OpenDB(noopConnector{})
		t.Cleanup(func() { _ = db.Close() })
		r := chi.NewRouter()
		Service{ClosedBeta: closedBeta, DB: db}.Register(r, creds)
		return r
	}

	t.Run("missing session returns 401 and sensitive paths set no-store", func(t *testing.T) {
		r := newRouter(false, func(*http.Request) ([]byte, bool) { return nil, false })
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/admin/replay", nil))
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("status = %d, want 401", rec.Code)
		}
		if cc := rec.Header().Get("Cache-Control"); cc != "private, no-store" {
			t.Fatalf("Cache-Control = %q, want private, no-store", cc)
		}
	})

	t.Run("mutating route without valid CSRF returns 403", func(t *testing.T) {
		r := newRouter(false, func(*http.Request) ([]byte, bool) { return []byte("session"), false })
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/admin/drafts", strings.NewReader(`{}`)))
		if rec.Code != http.StatusForbidden {
			t.Fatalf("status = %d, want 403", rec.Code)
		}
	})

	t.Run("invalid UUID path parameter returns 400", func(t *testing.T) {
		r := newRouter(false, func(*http.Request) ([]byte, bool) { return []byte("session"), true })
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/submissions/not-a-uuid", nil))
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status = %d, want 400", rec.Code)
		}
	})

	t.Run("closed beta disables mock runs and rehearsal prize routes", func(t *testing.T) {
		r := newRouter(true, func(*http.Request) ([]byte, bool) { return []byte("session"), true })
		for _, path := range []string{
			"/runs",
			"/admin/championship/allocations",
			"/admin/championship/verify",
			"/admin/championship/approve",
			"/admin/championship/record",
		} {
			rec := httptest.NewRecorder()
			r.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, path, strings.NewReader(`{}`)))
			if rec.Code != http.StatusNotFound {
				t.Fatalf("POST %s in closed beta = %d, want 404", path, rec.Code)
			}
		}
	})
}
