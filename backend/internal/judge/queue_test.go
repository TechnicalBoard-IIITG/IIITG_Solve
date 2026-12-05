package judge

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	_ "github.com/lib/pq"
	"iiitgsolve/backend/internal/problems"
	"net/http"
	"net/http/httptest"
	"os"
	"sync/atomic"
	"testing"
	"time"
)

// Run with the private bank integration fixture on a disposable Compose stack.
func TestQueueRecovery(t *testing.T) {
	if os.Getenv("TEST_JUDGE_QUEUE") != "true" {
		t.Skip("requires disposable ranked intake fixture")
	}
	db, err := sql.Open("postgres", os.Getenv("DATABASE_URL"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	store, err := problems.NewStore(os.Getenv("S3_ENDPOINT"), os.Getenv("S3_BUCKET"), os.Getenv("S3_ACCESS_KEY"), os.Getenv("S3_SECRET_KEY"), false)
	if err != nil {
		t.Fatal(err)
	}
	var creates, polls atomic.Int32
	outputs := map[string]string{"3": "6", "0": "0", "7": "28"}
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Auth-Token") != "fixture-token" {
			t.Error("missing authentication")
		}
		if r.Method == "POST" {
			var req caseRequest
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				t.Error(err)
			}
			if req.LanguageID != 71 || req.Network || req.CPU != 4 || req.Memory != 131072 || req.Processes != 32 || req.File != 1 {
				t.Error("wrong case configuration")
			}
			input := string(req.Input)
			if _, ok := outputs[input]; !ok {
				t.Error("unexpected fixture input")
			}
			creates.Add(1)
			w.WriteHeader(201)
			json.NewEncoder(w).Encode(map[string]string{"token": "case-" + input})
			return
		}
		if polls.Add(1) == 1 {
			w.WriteHeader(503)
			return
		}
		var res Result
		res.Status.ID = 3
		res.Stdout = []byte(outputs[r.URL.Path[len("/submissions/case-"):]] + "\n")
		json.NewEncoder(w).Encode(res)
	}))
	defer srv.Close()
	c, err := NewClient(srv.URL, "fixture-token")
	if err != nil {
		t.Fatal(err)
	}
	c.http.Transport = srv.Client().Transport
	worker := Worker{db, c, store}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	stale, err := worker.claim(ctx)
	if err != nil {
		t.Fatal(err)
	}
	superseded := stale
	superseded.generation--
	if err = worker.finish(ctx, superseded, "WA"); !errors.Is(err, lostLease) {
		t.Fatal("superseded generation published", err)
	}
	if _, err = worker.claim(ctx); !errors.Is(err, sql.ErrNoRows) {
		t.Fatal("active lease claimed twice")
	}
	if _, err = db.ExecContext(ctx, "UPDATE submission_outbox SET lease_until=now() WHERE submission_id=$1", stale.id); err != nil {
		t.Fatal(err)
	}
	if err = worker.finish(ctx, stale, "WA"); !errors.Is(err, lostLease) {
		t.Fatal("expired worker wrote verdict", err)
	}
	tick := func() {
		t.Helper()
		ok, err := worker.Step(ctx)
		if err != nil || !ok {
			t.Fatal("expected work", err)
		}
	}
	tick()
	var token string
	if err = db.QueryRowContext(ctx, "SELECT judge_token FROM submission_outbox WHERE submission_id=$1", stale.id).Scan(&token); err != nil || token != "case-3" {
		t.Fatal("retry token lost", err)
	}
	if _, err = db.ExecContext(ctx, "UPDATE submission_outbox SET available_at=now() WHERE submission_id=$1", stale.id); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 3; i++ {
		tick()
	}
	if worked, err := worker.Step(ctx); worked || err != nil {
		t.Fatal("queue did not drain", err)
	}
	if creates.Load() != 3 {
		t.Fatal("duplicate remote execution", creates.Load())
	}
	fmt.Println("Three cases finished across a stale lease and a polling failure")
}
