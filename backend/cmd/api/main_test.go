package main

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
)

func envMap(m map[string]string) func(string) string {
	return func(k string) string { return m[k] }
}

func TestParseAPIConfig(t *testing.T) {
	t.Run("defaults connections and allows dev settings", func(t *testing.T) {
		cfg, err := parseAPIConfig(envMap(map[string]string{
			"AUTH_LOCAL_MAIL": "true",
			"S3_LOCAL_HTTP":   "true",
			"MOCK_RUN_URL":    "http://mockjudge:8080",
		}))
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if cfg.dbConnections != 24 || cfg.closedBeta || !cfg.localMail || !cfg.s3LocalHTTP {
			t.Fatalf("unexpected config: %+v", cfg)
		}
	})

	t.Run("accepts valid closed beta config", func(t *testing.T) {
		cfg, err := parseAPIConfig(envMap(map[string]string{
			"API_DB_CONNECTIONS": "12",
			"CLOSED_BETA":        "true",
			"SMTP_ADDRESS":       "mail.example.edu:465",
			"BETA_APPROVAL_REF":  "BETA-001",
		}))
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if cfg.dbConnections != 12 || !cfg.closedBeta || cfg.localMail || cfg.s3LocalHTTP {
			t.Fatalf("unexpected config: %+v", cfg)
		}
	})

	t.Run("rejects invalid configurations", func(t *testing.T) {
		cases := []struct {
			name string
			env  map[string]string
		}{
			{name: "non-integer pool size", env: map[string]string{"API_DB_CONNECTIONS": "abc"}},
			{name: "zero pool size", env: map[string]string{"API_DB_CONNECTIONS": "0"}},
			{name: "negative pool size", env: map[string]string{"API_DB_CONNECTIONS": "-4"}},
			{name: "invalid CLOSED_BETA", env: map[string]string{"CLOSED_BETA": "false"}},
			{name: "beta with local mail", env: map[string]string{"CLOSED_BETA": "true", "AUTH_LOCAL_MAIL": "true", "SMTP_ADDRESS": "smtp:465", "BETA_APPROVAL_REF": "REF"}},
			{name: "beta with local s3", env: map[string]string{"CLOSED_BETA": "true", "S3_LOCAL_HTTP": "true", "SMTP_ADDRESS": "smtp:465", "BETA_APPROVAL_REF": "REF"}},
			{name: "beta without smtp", env: map[string]string{"CLOSED_BETA": "true", "BETA_APPROVAL_REF": "REF"}},
			{name: "beta with mock run url", env: map[string]string{"CLOSED_BETA": "true", "SMTP_ADDRESS": "smtp:465", "MOCK_RUN_URL": "http://mockjudge", "BETA_APPROVAL_REF": "REF"}},
			{name: "beta without approval ref", env: map[string]string{"CLOSED_BETA": "true", "SMTP_ADDRESS": "smtp:465"}},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				if _, err := parseAPIConfig(envMap(tc.env)); err == nil {
					t.Fatalf("expected error for %s", tc.name)
				}
			})
		}
	})
}

func TestRegisterHealthEndpoints(t *testing.T) {
	t.Run("healthz and readyz succeed when ping succeeds", func(t *testing.T) {
		r := chi.NewRouter()
		registerHealth(r, func(context.Context) error { return nil })

		for _, tc := range []struct {
			path string
			want string
		}{
			{path: "/healthz", want: `{"status":"ok"}`},
			{path: "/readyz", want: `{"status":"ready"}`},
		} {
			rec := httptest.NewRecorder()
			r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, tc.path, nil))
			if rec.Code != http.StatusOK || strings.TrimSpace(rec.Body.String()) != tc.want {
				t.Fatalf("%s = %d %q, want 200 %q", tc.path, rec.Code, rec.Body.String(), tc.want)
			}
		}
	})

	t.Run("readyz returns 503 when ping fails", func(t *testing.T) {
		r := chi.NewRouter()
		registerHealth(r, func(context.Context) error { return errors.New("down") })

		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/readyz", nil))
		if rec.Code != http.StatusServiceUnavailable {
			t.Fatalf("/readyz = %d, want 503", rec.Code)
		}
	})
}
