package access

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
)

func TestSnapshotsSSE(t *testing.T) {
	t.Run("missing session returns 401", func(t *testing.T) {
		h := snapshots(func(*http.Request) ([]byte, bool) { return nil, false }, func(*http.Request, []byte) (any, error) {
			t.Fatal("loader must not run without session")
			return nil, nil
		})
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/standings/live", nil))
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("status = %d, want 401", rec.Code)
		}
	})

	t.Run("invalid UUID returns 400", func(t *testing.T) {
		r := chi.NewRouter()
		r.Get("/submissions/{id}/live", snapshots(func(*http.Request) ([]byte, bool) { return []byte("tok"), true }, func(*http.Request, []byte) (any, error) {
			t.Fatal("loader must not run with invalid id")
			return nil, nil
		}))
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/submissions/bad-id/live", nil))
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status = %d, want 400", rec.Code)
		}
	})

	t.Run("initial load error maps status", func(t *testing.T) {
		h := snapshots(func(*http.Request) ([]byte, bool) { return []byte("tok"), true }, func(*http.Request, []byte) (any, error) {
			return nil, forbidden
		})
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/standings/live", nil))
		if rec.Code != http.StatusForbidden {
			t.Fatalf("status = %d, want 403", rec.Code)
		}
	})

	t.Run("terminal receipt streams SSE snapshot and closes", func(t *testing.T) {
		h := snapshots(func(*http.Request) ([]byte, bool) { return []byte("tok"), true }, func(*http.Request, []byte) (any, error) {
			return receipt{ID: "11111111-1111-1111-1111-111111111111", State: "AC"}, nil
		})
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/submissions/11111111-1111-1111-1111-111111111111/live", nil))
		if ct := rec.Header().Get("Content-Type"); ct != "text/event-stream" {
			t.Fatalf("Content-Type = %q, want text/event-stream", ct)
		}
		if cc := rec.Header().Get("Cache-Control"); cc != "private, no-store" {
			t.Fatalf("Cache-Control = %q, want private, no-store", cc)
		}
		if !strings.HasPrefix(rec.Body.String(), "data: {") || !strings.Contains(rec.Body.String(), `"AC"`) {
			t.Fatalf("unexpected SSE body: %q", rec.Body.String())
		}
	})
}
