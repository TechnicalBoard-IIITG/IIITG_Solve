package access

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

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
