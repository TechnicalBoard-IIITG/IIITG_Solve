package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestMockJudgeRunsEndpoint(t *testing.T) {
	handler := newHandler()

	t.Run("accepts valid python and cpp runs", func(t *testing.T) {
		for _, tc := range []struct {
			name string
			body string
			want string
		}{
			{
				name: "python empty stdin",
				body: `{"Language":"python","Source":"print(1)","Stdin":""}`,
				want: "Mock judge received python source and 0 bytes of input.",
			},
			{
				name: "cpp singular byte",
				body: `{"Language":"cpp","Source":"int main(){}","Stdin":"x"}`,
				want: "Mock judge received cpp source and 1 byte of input.",
			},
		} {
			t.Run(tc.name, func(t *testing.T) {
				req := httptest.NewRequest(http.MethodPost, "/runs", strings.NewReader(tc.body))
				rec := httptest.NewRecorder()
				handler.ServeHTTP(rec, req)
				if rec.Code != http.StatusOK {
					t.Fatalf("status = %d, want 200 (body: %q)", rec.Code, rec.Body.String())
				}
				var got map[string]string
				if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
					t.Fatalf("decode response: %v", err)
				}
				if got["status"] != "mock" || got["stdout"] != tc.want {
					t.Fatalf("got %+v, want stdout %q", got, tc.want)
				}
			})
		}
	})

	t.Run("rejects invalid payloads and trailing JSON", func(t *testing.T) {
		oversized := strings.Repeat("a", 65537)
		for _, tc := range []struct {
			name string
			body string
		}{
			{name: "empty body", body: ""},
			{name: "invalid JSON", body: "{"},
			{name: "trailing JSON", body: `{"Language":"python","Source":"print(1)","Stdin":""}{}`},
			{name: "unsupported language", body: `{"Language":"java","Source":"class A{}","Stdin":""}`},
			{name: "empty source", body: `{"Language":"python","Source":"","Stdin":""}`},
			{name: "oversized source", body: `{"Language":"python","Source":"` + oversized + `","Stdin":""}`},
			{name: "oversized stdin", body: `{"Language":"python","Source":"print(1)","Stdin":"` + oversized + `"}`},
		} {
			t.Run(tc.name, func(t *testing.T) {
				req := httptest.NewRequest(http.MethodPost, "/runs", strings.NewReader(tc.body))
				rec := httptest.NewRecorder()
				handler.ServeHTTP(rec, req)
				if rec.Code != http.StatusBadRequest {
					t.Fatalf("status = %d, want 400", rec.Code)
				}
			})
		}
	})
}

func TestMockJudgeSubmissionFixtures(t *testing.T) {
	handler := newHandler()

	postReq := httptest.NewRequest(http.MethodPost, "/submissions", strings.NewReader(`{}`))
	postRec := httptest.NewRecorder()
	handler.ServeHTTP(postRec, postReq)
	if postRec.Code != http.StatusCreated || strings.TrimSpace(postRec.Body.String()) != `{"token":"local-fixture"}` {
		t.Fatalf("POST /submissions = %d %q", postRec.Code, postRec.Body.String())
	}

	getReq := httptest.NewRequest(http.MethodGet, "/submissions/local-fixture", nil)
	getRec := httptest.NewRecorder()
	handler.ServeHTTP(getRec, getReq)
	if getRec.Code != http.StatusOK || !strings.Contains(getRec.Body.String(), `"Accepted"`) {
		t.Fatalf("GET /submissions/local-fixture = %d %q", getRec.Code, getRec.Body.String())
	}
}
