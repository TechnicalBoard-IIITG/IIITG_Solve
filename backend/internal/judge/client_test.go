package judge

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

func TestNewClientValidation(t *testing.T) {
	for _, tc := range []struct {
		name     string
		endpoint string
		secret   string
	}{
		{"http scheme", "http://judge.local", "secret"},
		{"empty host", "https://", "secret"},
		{"userinfo", "https://user:pass@judge.local", "secret"},
		{"query string", "https://judge.local?x=1", "secret"},
		{"fragment", "https://judge.local#frag", "secret"},
		{"empty secret", "https://judge.local", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := NewClient(tc.endpoint, tc.secret); err == nil {
				t.Fatalf("NewClient(%q, %q): expected error, got nil", tc.endpoint, tc.secret)
			}
		})
	}

	c, err := NewClient("https://judge.local/", "secret")
	if err != nil {
		t.Fatalf("valid NewClient failed: %v", err)
	}
	if c.endpoint != "https://judge.local" {
		t.Fatalf("endpoint = %q, want %q", c.endpoint, "https://judge.local")
	}
}

func TestClientCreateAndPollBoundaries(t *testing.T) {
	t.Run("create valid", func(t *testing.T) {
		var gotMethod, gotURI, gotToken string
		srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			gotMethod = r.Method
			gotURI = r.URL.RequestURI()
			gotToken = r.Header.Get("X-Auth-Token")
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(map[string]string{"token": "abc_123-XYZ"})
		}))
		defer srv.Close()

		c, err := NewClient(srv.URL, "fixture-secret")
		if err != nil {
			t.Fatal(err)
		}
		c.http.Transport = srv.Client().Transport

		tok, err := c.create(context.Background(), map[string]string{"k": "v"})
		if err != nil {
			t.Fatalf("create failed: %v", err)
		}
		if tok != "abc_123-XYZ" {
			t.Fatalf("token = %q, want %q", tok, "abc_123-XYZ")
		}
		if gotMethod != http.MethodPost {
			t.Fatalf("method = %q, want POST", gotMethod)
		}
		if gotURI != "/submissions?base64_encoded=true&wait=false" {
			t.Fatalf("uri = %q, want /submissions?base64_encoded=true&wait=false", gotURI)
		}
		if gotToken != "fixture-secret" {
			t.Fatalf("X-Auth-Token = %q, want fixture-secret", gotToken)
		}
	})

	for _, tc := range []struct {
		name    string
		handler http.HandlerFunc
	}{
		{
			name: "invalid token format",
			handler: func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusCreated)
				_ = json.NewEncoder(w).Encode(map[string]string{"token": "../bad"})
			},
		},
		{
			name: "non-201 status",
			handler: func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusOK)
				_ = json.NewEncoder(w).Encode(map[string]string{"token": "valid_token"})
			},
		},
		{
			name: "http redirect",
			handler: func(w http.ResponseWriter, r *http.Request) {
				http.Redirect(w, r, "/elsewhere", http.StatusFound)
			},
		},
		{
			name: "malformed json",
			handler: func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusCreated)
				_, _ = w.Write([]byte("{not-json"))
			},
		},
		{
			name: "oversized body",
			handler: func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusCreated)
				_, _ = w.Write([]byte(`{"token":"valid_token","pad":"` + strings.Repeat("a", 128<<10) + `"}`))
			},
		},
	} {
		t.Run("create rejects "+tc.name, func(t *testing.T) {
			srv := httptest.NewTLSServer(tc.handler)
			defer srv.Close()

			c, err := NewClient(srv.URL, "fixture-secret")
			if err != nil {
				t.Fatal(err)
			}
			c.http.Transport = srv.Client().Transport

			if _, err := c.create(context.Background(), map[string]string{}); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}

	t.Run("create rejects http redirect without following", func(t *testing.T) {
		var hitTarget atomic.Bool
		srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/elsewhere" {
				hitTarget.Store(true)
				w.WriteHeader(http.StatusCreated)
				_ = json.NewEncoder(w).Encode(map[string]string{"token": "should_not_follow"})
				return
			}
			http.Redirect(w, r, "/elsewhere", http.StatusFound)
		}))
		defer srv.Close()

		c, err := NewClient(srv.URL, "fixture-secret")
		if err != nil {
			t.Fatal(err)
		}
		c.http.Transport = srv.Client().Transport

		if _, err := c.create(context.Background(), map[string]string{}); err == nil {
			t.Fatal("expected error for redirect, got nil")
		}
		if hitTarget.Load() {
			t.Fatal("client followed redirect target")
		}
	})

	t.Run("poll rejects invalid token locally", func(t *testing.T) {
		var calls atomic.Int32
		srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			calls.Add(1)
			w.WriteHeader(http.StatusOK)
		}))
		defer srv.Close()

		c, err := NewClient(srv.URL, "fixture-secret")
		if err != nil {
			t.Fatal(err)
		}
		c.http.Transport = srv.Client().Transport

		if _, err := c.poll(context.Background(), "../bad"); err == nil {
			t.Fatal("expected error for invalid token, got nil")
		}
		if calls.Load() != 0 {
			t.Fatalf("expected 0 network calls, got %d", calls.Load())
		}
	})

	t.Run("poll valid", func(t *testing.T) {
		var gotMethod, gotURI, gotToken string
		srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			gotMethod = r.Method
			gotURI = r.URL.RequestURI()
			gotToken = r.Header.Get("X-Auth-Token")
			var res Result
			res.Status.ID = 3
			res.Stdout = []byte("ok\n")
			res.Memory = 4096
			res.ExitSignal = 0
			_ = json.NewEncoder(w).Encode(res)
		}))
		defer srv.Close()

		c, err := NewClient(srv.URL, "fixture-secret")
		if err != nil {
			t.Fatal(err)
		}
		c.http.Transport = srv.Client().Transport

		res, err := c.poll(context.Background(), "tok_01")
		if err != nil {
			t.Fatalf("poll failed: %v", err)
		}
		if gotMethod != http.MethodGet {
			t.Fatalf("method = %q, want GET", gotMethod)
		}
		wantURI := "/submissions/tok_01?base64_encoded=true&fields=status,stdout,memory,exit_signal"
		if gotURI != wantURI {
			t.Fatalf("uri = %q, want %q", gotURI, wantURI)
		}
		if gotToken != "fixture-secret" {
			t.Fatalf("X-Auth-Token = %q, want fixture-secret", gotToken)
		}
		if res.Status.ID != 3 || string(res.Stdout) != "ok\n" || res.Memory != 4096 || res.ExitSignal != 0 {
			t.Fatalf("unexpected decoded result: %+v", res)
		}
	})
}
