package auth

import (
	"bytes"
	"database/sql"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestPayload(t *testing.T) {
	type sample struct {
		Email string `json:"email"`
	}

	t.Run("accepts application/json", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"email":"a@iiitg.ac.in"}`))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		var got sample
		if !payload(rec, req, &got) {
			t.Fatalf("payload returned false, status=%d", rec.Code)
		}
		if got.Email != "a@iiitg.ac.in" {
			t.Fatalf("email = %q, want %q", got.Email, "a@iiitg.ac.in")
		}
	})

	t.Run("accepts application/json with charset", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"email":"b@iiitg.ac.in"}`))
		req.Header.Set("Content-Type", "application/json; charset=utf-8")
		rec := httptest.NewRecorder()
		var got sample
		if !payload(rec, req, &got) {
			t.Fatalf("payload returned false, status=%d", rec.Code)
		}
		if got.Email != "b@iiitg.ac.in" {
			t.Fatalf("email = %q, want %q", got.Email, "b@iiitg.ac.in")
		}
	})

	rejectCases := []struct {
		name        string
		contentType string
		body        []byte
		wantStatus  int
	}{
		{
			name:        "non-JSON content type",
			contentType: "text/plain",
			body:        []byte(`{"email":"a@iiitg.ac.in"}`),
			wantStatus:  http.StatusUnsupportedMediaType,
		},
		{
			name:        "unknown field",
			contentType: "application/json",
			body:        []byte(`{"email":"a@iiitg.ac.in","extra":true}`),
			wantStatus:  http.StatusBadRequest,
		},
		{
			name:        "trailing token",
			contentType: "application/json",
			body:        []byte(`{"email":"a@iiitg.ac.in"}{}`),
			wantStatus:  http.StatusBadRequest,
		},
		{
			name:        "body over 2048 bytes",
			contentType: "application/json",
			body:        bytes.Join([][]byte{[]byte(`{"email":"`), bytes.Repeat([]byte("a"), 2049), []byte(`"}`)}, nil),
			wantStatus:  http.StatusBadRequest,
		},
	}

	for _, tc := range rejectCases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/", bytes.NewReader(tc.body))
			req.Header.Set("Content-Type", tc.contentType)
			rec := httptest.NewRecorder()
			var got sample
			if payload(rec, req, &got) {
				t.Fatalf("%s: payload returned true, want false", tc.name)
			}
			if rec.Code != tc.wantStatus {
				t.Fatalf("%s: status = %d, want %d", tc.name, rec.Code, tc.wantStatus)
			}
		})
	}
}

func TestCSRF(t *testing.T) {
	a1 := csrf("token-a")
	a2 := csrf("token-a")
	b := csrf("token-b")

	if a1 == "" {
		t.Fatal("csrf returned empty string")
	}
	if a1 != a2 {
		t.Fatalf("csrf not deterministic: %q != %q", a1, a2)
	}
	if a1 == b {
		t.Fatalf("csrf returned same value for different tokens: %q", a1)
	}
}

func TestCookieValue(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	if got := cookieValue(req, sessionName); got != "" {
		t.Fatalf("absent cookie = %q, want empty", got)
	}
	req.AddCookie(&http.Cookie{Name: sessionName, Value: "session-123"})
	if got := cookieValue(req, sessionName); got != "session-123" {
		t.Fatalf("present cookie = %q, want %q", got, "session-123")
	}
}

func TestFailed(t *testing.T) {
	t.Run("ErrDenied returns 401", func(t *testing.T) {
		rec := httptest.NewRecorder()
		failed(rec, ErrDenied)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusUnauthorized)
		}
	})

	t.Run("sql.ErrNoRows returns 401", func(t *testing.T) {
		rec := httptest.NewRecorder()
		failed(rec, sql.ErrNoRows)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusUnauthorized)
		}
	})

	t.Run("arbitrary error returns 503 without leaking text", func(t *testing.T) {
		rec := httptest.NewRecorder()
		const secret = "db password leaked"
		failed(rec, errors.New(secret))
		if rec.Code != http.StatusServiceUnavailable {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusServiceUnavailable)
		}
		if strings.Contains(rec.Body.String(), secret) {
			t.Fatalf("response leaked internal error text: %q", rec.Body.String())
		}
	})
}

func TestPayloadNilBodyAndMeWithoutCookie(t *testing.T) {
	t.Run("nil body returns 400 without panicking", func(t *testing.T) {
		req := &http.Request{Header: http.Header{"Content-Type": []string{"application/json"}}}
		rec := httptest.NewRecorder()
		var got struct{ Email string }
		if payload(rec, req, &got) {
			t.Fatal("expected false for nil body")
		}
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status = %d, want 400", rec.Code)
		}
	})

	t.Run("me without session cookie returns 401 without querying DB", func(t *testing.T) {
		svc := Service{DB: nil}
		rec := httptest.NewRecorder()
		svc.me(rec, httptest.NewRequest(http.MethodGet, "/api/v1/me", nil))
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("status = %d, want 401", rec.Code)
		}
	})
}
