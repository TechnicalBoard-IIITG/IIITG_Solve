package problems

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"
)

type fakeS3 struct {
	mu      sync.Mutex
	objects map[string]map[string][]byte // key -> versionID -> body
	nextVer int
	corrupt bool
}

func newFakeS3(t *testing.T) (*fakeS3, *Store) {
	t.Helper()
	s := &fakeS3{objects: map[string]map[string][]byte{}}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// BucketLookupPath puts /<bucket>/<key> in URL path.
		trimmed := strings.TrimPrefix(r.URL.Path, "/test-bucket")
		objKey := strings.TrimPrefix(trimmed, "/")

		switch r.Method {
		case http.MethodPut:
			body, err := io.ReadAll(r.Body)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			if r.Header.Get("Content-Encoding") == "aws-chunked" {
				// Decode minimal AWS SigV4 chunked payload: <hex>[;chunk-signature=...]\r\n<bytes>\r\n
				var decoded bytes.Buffer
				rest := body
				for len(rest) > 0 {
					lineEnd := bytes.Index(rest, []byte("\r\n"))
					if lineEnd < 0 {
						break
					}
					meta := string(rest[:lineEnd])
					if semi := strings.IndexByte(meta, ';'); semi >= 0 {
						meta = meta[:semi]
					}
					var n int
					if _, err := fmt.Sscanf(meta, "%x", &n); err != nil || n == 0 {
						break
					}
					rest = rest[lineEnd+2:]
					if len(rest) < n {
						break
					}
					decoded.Write(rest[:n])
					rest = rest[n:]
					if bytes.HasPrefix(rest, []byte("\r\n")) {
						rest = rest[2:]
					}
				}
				body = decoded.Bytes()
			}
			s.mu.Lock()
			s.nextVer++
			ver := fmt.Sprintf("v%d", s.nextVer)
			if s.objects[objKey] == nil {
				s.objects[objKey] = map[string][]byte{}
			}
			s.objects[objKey][ver] = body
			s.mu.Unlock()
			w.Header().Set("ETag", `"etag-1"`)
			w.WriteHeader(http.StatusOK)

		case http.MethodGet:
			if r.URL.Query().Has("versions") {
				prefix := r.URL.Query().Get("prefix")
				type verEntry struct {
					Key       string `xml:"Key"`
					VersionID string `xml:"VersionId"`
					IsLatest  bool   `xml:"IsLatest"`
					Size      int    `xml:"Size"`
				}
				type listResult struct {
					XMLName     xml.Name   `xml:"ListVersionsResult"`
					Name        string     `xml:"Name"`
					Prefix      string     `xml:"Prefix"`
					IsTruncated bool       `xml:"IsTruncated"`
					Versions    []verEntry `xml:"Version"`
				}
				res := listResult{Name: "test-bucket", Prefix: prefix}
				s.mu.Lock()
				for k, versions := range s.objects {
					if strings.HasPrefix(k, prefix) {
						for ver, data := range versions {
							res.Versions = append(res.Versions, verEntry{
								Key:       k,
								VersionID: ver,
								IsLatest:  true,
								Size:      len(data),
							})
						}
					}
				}
				s.mu.Unlock()
				w.Header().Set("Content-Type", "application/xml")
				_ = xml.NewEncoder(w).Encode(res)
				return
			}
			s.mu.Lock()
			versions := s.objects[objKey]
			var body []byte
			found := false
			for _, v := range versions {
				body = v
				found = true
				break
			}
			corrupt := s.corrupt
			s.mu.Unlock()
			if !found {
				w.WriteHeader(http.StatusNotFound)
				return
			}
			if corrupt {
				body = []byte(`{"corrupted":true}`)
			}
			w.Header().Set("Last-Modified", time.Now().UTC().Format(http.TimeFormat))
			w.Header().Set("ETag", `"etag-1"`)
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write(body)

		case http.MethodDelete:
			ver := r.URL.Query().Get("versionId")
			s.mu.Lock()
			if versions := s.objects[objKey]; versions != nil {
				delete(versions, ver)
				if len(versions) == 0 {
					delete(s.objects, objKey)
				}
			}
			s.mu.Unlock()
			w.WriteHeader(http.StatusNoContent)

		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	}))
	t.Cleanup(srv.Close)

	u, err := url.Parse(srv.URL)
	if err != nil {
		t.Fatalf("parse server url: %v", err)
	}
	store, err := NewStore(u.Host, "test-bucket", "ak", "sk", false)
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}
	return s, store
}

func TestStorePutGetAndIntegrity(t *testing.T) {
	fake, store := newFakeS3(t)
	ctx := context.Background()

	payload := []byte(`{"slug":"two-sum","title":"Two Sum"}`)
	digest, err := store.Put(ctx, payload)
	if err != nil {
		t.Fatalf("Put: %v", err)
	}
	if got := key(digest); got != "problems/sha256/"+digest+".json" {
		t.Fatalf("key() = %q", got)
	}

	got, err := store.Get(ctx, digest)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if !bytes.Equal(got, payload) {
		t.Fatalf("Get = %q, want %q", got, payload)
	}

	fake.mu.Lock()
	fake.corrupt = true
	fake.mu.Unlock()
	if _, err := store.Get(ctx, digest); err == nil || !strings.Contains(err.Error(), "integrity") {
		t.Fatalf("expected integrity error on tampered payload, got %v", err)
	}

	oversized := make([]byte, MaxPackage+1)
	if _, err := store.Put(ctx, oversized); err == nil || !strings.Contains(err.Error(), "too large") {
		t.Fatalf("expected too large error, got %v", err)
	}
}

func TestStoreReplayPutOpenDelete(t *testing.T) {
	fake, store := newFakeS3(t)
	ctx := context.Background()

	raw := []byte(`[{"seq":1,"kind":"edit","text":"hello"}]`)
	replayKey := "replay/session-1/batch-1.json.gz"
	otherKey := "replay/session-2/batch-1.json.gz"

	if err := store.PutReplay(ctx, replayKey, raw); err != nil {
		t.Fatalf("PutReplay 1: %v", err)
	}
	if err := store.PutReplay(ctx, replayKey, raw); err != nil {
		t.Fatalf("PutReplay 2 (new version): %v", err)
	}
	if err := store.PutReplay(ctx, otherKey, raw); err != nil {
		t.Fatalf("PutReplay other: %v", err)
	}

	rc, err := store.OpenReplay(ctx, replayKey)
	if err != nil {
		t.Fatalf("OpenReplay: %v", err)
	}
	defer rc.Close()
	zr, err := gzip.NewReader(rc)
	if err != nil {
		t.Fatalf("gzip.NewReader: %v", err)
	}
	defer zr.Close()
	decoded, err := io.ReadAll(zr)
	if err != nil {
		t.Fatalf("ReadAll gzip: %v", err)
	}
	if !bytes.Equal(decoded, raw) {
		t.Fatalf("decoded = %q, want %q", decoded, raw)
	}

	if err := store.DeleteReplay(ctx, "session-1"); err != nil {
		t.Fatalf("DeleteReplay: %v", err)
	}

	fake.mu.Lock()
	defer fake.mu.Unlock()
	if _, exists := fake.objects[replayKey]; exists {
		t.Fatal("expected all versions of session-1 replay to be deleted")
	}
	if _, exists := fake.objects[otherKey]; !exists {
		t.Fatal("expected session-2 replay to remain untouched")
	}
}
