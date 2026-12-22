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

	"iiitgsolve/backend/internal/problems"
)

func TestCallValidatorSuccess(t *testing.T) {
	wantPkg := []byte(`{"id":"sample","version":1}`)
	wantReport := problems.Report{
		Passed:  true,
		Checked: 5,
		Message: "all checks passed",
	}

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
		if err := json.NewEncoder(w).Encode(wantReport); err != nil {
			t.Errorf("encode response: %v", err)
		}
	}))
	defer srv.Close()

	got, err := callValidator(context.Background(), srv.URL, wantPkg)
	if err != nil {
		t.Fatalf("callValidator returned unexpected error: %v", err)
	}
	if gotMethod != http.MethodPost {
		t.Fatalf("method = %q, want %q", gotMethod, http.MethodPost)
	}
	if gotContentType != "application/json" {
		t.Fatalf("Content-Type = %q, want %q", gotContentType, "application/json")
	}
	if !bytes.Equal(gotBody, wantPkg) {
		t.Fatalf("request body = %q, want %q", gotBody, wantPkg)
	}
	if got != wantReport {
		t.Fatalf("report = %+v, want %+v", got, wantReport)
	}
}

func TestCallValidatorNon200Status(t *testing.T) {
	for _, status := range []int{http.StatusInternalServerError, http.StatusTooManyRequests} {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(status)
			_, _ = w.Write([]byte(`{"passed":true,"checked":1,"message":"ignored"}`))
		}))

		_, err := callValidator(context.Background(), srv.URL, []byte(`{}`))
		srv.Close()
		if !errors.Is(err, validatorUnavailable) {
			t.Fatalf("status %d: err = %v, want validatorUnavailable", status, err)
		}
	}
}

func TestCallValidatorRejectsRedirect(t *testing.T) {
	var targetHits atomic.Int32
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		targetHits.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"passed":true,"checked":1,"message":"redirected"}`))
	}))
	defer target.Close()

	source := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, target.URL, http.StatusFound)
	}))
	defer source.Close()

	_, err := callValidator(context.Background(), source.URL, []byte(`{}`))
	if !errors.Is(err, validatorUnavailable) {
		t.Fatalf("err = %v, want validatorUnavailable", err)
	}
	if hits := targetHits.Load(); hits != 0 {
		t.Fatalf("redirect target was hit %d times, want 0", hits)
	}
}

func TestCallValidatorRejectsOversizedBody(t *testing.T) {
	oversized, err := json.Marshal(problems.Report{
		Passed:  true,
		Checked: 1,
		Message: strings.Repeat("a", (64<<10)+1),
	})
	if err != nil {
		t.Fatalf("marshal oversized report: %v", err)
	}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(oversized)
	}))
	defer srv.Close()

	_, err = callValidator(context.Background(), srv.URL, []byte(`{}`))
	if !errors.Is(err, validatorUnavailable) {
		t.Fatalf("err = %v, want validatorUnavailable", err)
	}
}

func TestCallValidatorRejectsInvalidBodies(t *testing.T) {
	cases := []struct {
		name string
		body string
	}{
		{
			name: "invalid JSON",
			body: `{not-json`,
		},
		{
			name: "trailing JSON token",
			body: `{"passed":true,"checked":1,"message":"ok"}{}`,
		},
		{
			name: "empty message",
			body: `{"passed":true,"checked":1,"message":""}`,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(tc.body))
			}))
			defer srv.Close()

			_, err := callValidator(context.Background(), srv.URL, []byte(`{}`))
			if !errors.Is(err, validatorUnavailable) {
				t.Fatalf("%s: err = %v, want validatorUnavailable", tc.name, err)
			}
		})
	}
}
