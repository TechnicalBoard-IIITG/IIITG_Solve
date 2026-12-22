package access

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

func TestCallMockRunSuccess(t *testing.T) {
	wantBody := []byte(`{"language":"python","source":"print('ok')","stdin":""}`)

	var gotMethod, gotContentType string
	var gotBody []byte
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotContentType = r.Header.Get("Content-Type")
		body, err := io.ReadAll(r.Body)
		if err != nil {
			t.Errorf("read request body: %v", err)
		}
		gotBody = body
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"mock","stdout":"ok"}`))
	}))
	defer srv.Close()

	stdout, err := callMockRun(context.Background(), srv.URL, wantBody)
	if err != nil {
		t.Fatalf("callMockRun returned unexpected error: %v", err)
	}
	if gotMethod != http.MethodPost {
		t.Fatalf("method = %q, want %q", gotMethod, http.MethodPost)
	}
	if gotContentType != "application/json" {
		t.Fatalf("Content-Type = %q, want %q", gotContentType, "application/json")
	}
	if !bytes.Equal(gotBody, wantBody) {
		t.Fatalf("request body = %q, want %q", gotBody, wantBody)
	}
	if stdout != "ok" {
		t.Fatalf("stdout = %q, want %q", stdout, "ok")
	}
}

func TestCallMockRunRejectsRedirect(t *testing.T) {
	var targetHits atomic.Int32
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		targetHits.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"mock","stdout":"redirected"}`))
	}))
	defer target.Close()

	source := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, target.URL, http.StatusFound)
	}))
	defer source.Close()

	_, err := callMockRun(context.Background(), source.URL, []byte(`{}`))
	if !errors.Is(err, judgeUnavailable) {
		t.Fatalf("err = %v, want judgeUnavailable", err)
	}
	if hits := targetHits.Load(); hits != 0 {
		t.Fatalf("redirect target was hit %d times, want 0", hits)
	}
}

func TestCallMockRunRejectsBadResponses(t *testing.T) {
	oversized, err := json.Marshal(map[string]string{
		"status": "mock",
		"stdout": strings.Repeat("a", 8193),
	})
	if err != nil {
		t.Fatalf("marshal oversized response: %v", err)
	}

	cases := []struct {
		name   string
		status int
		body   string
	}{
		{
			name:   "non-200 status",
			status: http.StatusInternalServerError,
			body:   `{"status":"mock","stdout":"ok"}`,
		},
		{
			name:   "wrong status value",
			status: http.StatusOK,
			body:   `{"status":"accepted","stdout":"ok"}`,
		},
		{
			name:   "invalid JSON",
			status: http.StatusOK,
			body:   `{not-json`,
		},
		{
			name:   "trailing JSON token",
			status: http.StatusOK,
			body:   `{"status":"mock","stdout":"ok"}{}`,
		},
		{
			name:   "oversized body",
			status: http.StatusOK,
			body:   string(oversized),
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(tc.status)
				_, _ = w.Write([]byte(tc.body))
			}))
			defer srv.Close()

			_, err := callMockRun(context.Background(), srv.URL, []byte(`{}`))
			if !errors.Is(err, judgeUnavailable) {
				t.Fatalf("%s: err = %v, want judgeUnavailable", tc.name, err)
			}
		})
	}
}
