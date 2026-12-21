package judge

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"database/sql/driver"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"iiitgsolve/backend/internal/problems"
)

type stubExecCall struct {
	query string
	args  []driver.Value
}

type stubDB struct {
	mu    sync.Mutex
	calls []stubExecCall
	query func(query string, args []driver.Value) (driver.Rows, error)
	exec  func(query string, args []driver.Value) (driver.Result, error)
}

func (s *stubDB) open() *sql.DB {
	return sql.OpenDB(stubConnector{db: s})
}

func (s *stubDB) record(query string, args []driver.Value) {
	cp := make([]driver.Value, len(args))
	copy(cp, args)
	s.mu.Lock()
	s.calls = append(s.calls, stubExecCall{query: query, args: cp})
	s.mu.Unlock()
}

func (s *stubDB) recorded() []stubExecCall {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]stubExecCall, len(s.calls))
	copy(out, s.calls)
	return out
}

type stubConnector struct{ db *stubDB }

func (c stubConnector) Connect(context.Context) (driver.Conn, error) { return stubConn{db: c.db}, nil }
func (c stubConnector) Driver() driver.Driver                      { return stubDriver{} }

type stubDriver struct{}

func (stubDriver) Open(string) (driver.Conn, error) { return nil, errors.New("not supported") }

type stubConn struct{ db *stubDB }

func (c stubConn) Prepare(string) (driver.Stmt, error) { return nil, errors.New("not supported") }
func (c stubConn) Close() error                        { return nil }
func (c stubConn) Begin() (driver.Tx, error)           { return stubTx{}, nil }

func (c stubConn) QueryContext(_ context.Context, query string, args []driver.NamedValue) (driver.Rows, error) {
	vals := namedValues(args)
	if c.db.query == nil {
		return nil, errors.New("unexpected query: " + query)
	}
	return c.db.query(query, vals)
}

func (c stubConn) ExecContext(_ context.Context, query string, args []driver.NamedValue) (driver.Result, error) {
	vals := namedValues(args)
	c.db.record(query, vals)
	if c.db.exec == nil {
		return driver.RowsAffected(1), nil
	}
	return c.db.exec(query, vals)
}

type stubTx struct{}

func (stubTx) Commit() error   { return nil }
func (stubTx) Rollback() error { return nil }

type stubRows struct {
	cols []string
	data [][]driver.Value
	idx  int
}

func (r *stubRows) Columns() []string { return r.cols }
func (r *stubRows) Close() error      { return nil }
func (r *stubRows) Next(dest []driver.Value) error {
	if r.idx >= len(r.data) {
		return io.EOF
	}
	copy(dest, r.data[r.idx])
	r.idx++
	return nil
}

func namedValues(args []driver.NamedValue) []driver.Value {
	vals := make([]driver.Value, len(args))
	for i, a := range args {
		vals[i] = a.Value
	}
	return vals
}

func newFixtureStore(t *testing.T) (*problems.Store, string) {
	t.Helper()
	pkg := problems.Package{
		Title:           "Double It",
		Statement:       "Print 2*n.",
		Constraints:     "0 <= n <= 10",
		Provenance:      "synthetic-fixture",
		Editorial:       "Multiply by two.",
		Division:        "junior",
		Difficulty:      "easy",
		Topics:          []string{"math"},
		Interface:       "stdin",
		Limits:          problems.Limits{TimeMS: 1000, MemoryMiB: 64, OutputBytes: 64},
		Templates:       map[string]problems.Template{"python": {Starter: "print(0)"}, "cpp": {Starter: "int main(){}"}},
		Cases:           []problems.Case{{Kind: "example", Input: "1", Expected: "2"}, {Kind: "hidden", Input: "2", Expected: "4"}, {Kind: "boundary", Input: "0", Expected: "0"}},
		ReferenceSource: "print(int(input())*2)",
		OracleSource:    "x=int(input()); print(x+x)",
		Reference:       []byte{1},
		Oracle:          []byte{2},
	}
	if err := pkg.Check(); err != nil {
		t.Fatalf("fixture package invalid: %v", err)
	}
	raw, err := json.Marshal(pkg)
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(raw)
	digest := hex.EncodeToString(sum[:])

	s3Srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/fixtures/problems/sha256/"+digest+".json" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Last-Modified", time.Now().UTC().Format(http.TimeFormat))
		w.Header().Set("Content-Length", strconv.Itoa(len(raw)))
		_, _ = w.Write(raw)
	}))
	t.Cleanup(s3Srv.Close)

	store, err := problems.NewStore(strings.TrimPrefix(s3Srv.URL, "http://"), "fixtures", "key", "secret", false)
	if err != nil {
		t.Fatal(err)
	}
	return store, digest
}

func newFixtureClient(t *testing.T, handler http.HandlerFunc) *Client {
	t.Helper()
	srv := httptest.NewTLSServer(handler)
	t.Cleanup(srv.Close)
	c, err := NewClient(srv.URL, "fixture-secret")
	if err != nil {
		t.Fatal(err)
	}
	c.http.Transport = srv.Client().Transport
	return c
}

func TestWorkerLeaseSafetyAndVerdictFlow(t *testing.T) {
	t.Run("case advance lease lost", func(t *testing.T) {
		store, digest := newFixtureStore(t)
		client := newFixtureClient(t, func(w http.ResponseWriter, r *http.Request) {
			if r.Method == http.MethodPost {
				w.WriteHeader(http.StatusCreated)
				_ = json.NewEncoder(w).Encode(map[string]string{"token": "tok-case-0"})
				return
			}
			var res Result
			res.Status.ID = 3
			res.Stdout = []byte("2\n")
			_ = json.NewEncoder(w).Encode(res)
		})
		stub := &stubDB{
			query: func(query string, _ []driver.Value) (driver.Rows, error) {
				return &stubRows{
					cols: []string{"language", "source_code", "digest"},
					data: [][]driver.Value{{"python", "print(int(input())*2)", digest}},
				}, nil
			},
			exec: func(query string, _ []driver.Value) (driver.Result, error) {
				if strings.Contains(query, "SET case_index=case_index+1") {
					return driver.RowsAffected(0), nil
				}
				return driver.RowsAffected(1), nil
			},
		}
		db := stub.open()
		defer db.Close()

		w := Worker{DB: db, Client: client, Store: store}
		_, err := w.evaluate(context.Background(), job{id: "sub-1", lease: "lease-1", index: 0, attempts: 1, generation: 1})
		if !errors.Is(err, lostLease) {
			t.Fatalf("evaluate error = %v, want lostLease", err)
		}
	})

	t.Run("retry backoff lease lost", func(t *testing.T) {
		store, digest := newFixtureStore(t)
		client := newFixtureClient(t, func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusServiceUnavailable)
		})
		stub := &stubDB{
			query: func(query string, _ []driver.Value) (driver.Rows, error) {
				if strings.Contains(query, "WITH next AS") {
					return &stubRows{
						cols: []string{"submission_id", "lease", "token", "case_index", "attempts", "generation", "practice"},
						data: [][]driver.Value{{"sub-2", "lease-2", "", int64(0), int64(1), int64(1), false}},
					}, nil
				}
				return &stubRows{
					cols: []string{"language", "source_code", "digest"},
					data: [][]driver.Value{{"python", "print(int(input())*2)", digest}},
				}, nil
			},
			exec: func(query string, _ []driver.Value) (driver.Result, error) {
				if strings.Contains(query, "SET lease=NULL,lease_until=NULL") {
					return driver.RowsAffected(0), nil
				}
				return driver.RowsAffected(1), nil
			},
		}
		db := stub.open()
		defer db.Close()

		w := Worker{DB: db, Client: client, Store: store}
		worked, err := w.Step(context.Background())
		if !worked {
			t.Fatal("expected Step to report work done")
		}
		if !errors.Is(err, lostLease) {
			t.Fatalf("Step error = %v, want lostLease", err)
		}
	})

	t.Run("internal error clears token and retries", func(t *testing.T) {
		store, digest := newFixtureStore(t)
		client := newFixtureClient(t, func(w http.ResponseWriter, r *http.Request) {
			if r.Method == http.MethodPost {
				w.WriteHeader(http.StatusCreated)
				_ = json.NewEncoder(w).Encode(map[string]string{"token": "tok-ie"})
				return
			}
			var res Result
			res.Status.ID = 13
			_ = json.NewEncoder(w).Encode(res)
		})
		stub := &stubDB{
			query: func(query string, _ []driver.Value) (driver.Rows, error) {
				if strings.Contains(query, "WITH next AS") {
					return &stubRows{
						cols: []string{"submission_id", "lease", "token", "case_index", "attempts", "generation", "practice"},
						data: [][]driver.Value{{"sub-3", "lease-3", "tok-ie", int64(0), int64(1), int64(1), false}},
					}, nil
				}
				return &stubRows{
					cols: []string{"language", "source_code", "digest"},
					data: [][]driver.Value{{"python", "print(int(input())*2)", digest}},
				}, nil
			},
			exec: func(_ string, _ []driver.Value) (driver.Result, error) {
				return driver.RowsAffected(1), nil
			},
		}
		db := stub.open()
		defer db.Close()

		w := Worker{DB: db, Client: client, Store: store}
		worked, err := w.Step(context.Background())
		if !worked || err != nil {
			t.Fatalf("Step = (%v, %v), want (true, nil)", worked, err)
		}

		var sawRetry bool
		for _, call := range stub.recorded() {
			if strings.Contains(call.query, "SET lease=NULL,lease_until=NULL") {
				sawRetry = true
				if len(call.args) != 3 {
					t.Fatalf("retry UPDATE args len = %d, want 3", len(call.args))
				}
				clearToken, ok := call.args[2].(bool)
				if !ok || !clearToken {
					t.Fatalf("retry UPDATE clearToken arg = %#v, want true", call.args[2])
				}
			}
		}
		if !sawRetry {
			t.Fatal("expected retry UPDATE to be executed")
		}
	})

	t.Run("WA on case 0 short-circuits", func(t *testing.T) {
		store, digest := newFixtureStore(t)
		var creates atomic.Int32
		client := newFixtureClient(t, func(w http.ResponseWriter, r *http.Request) {
			if r.Method == http.MethodPost {
				creates.Add(1)
				w.WriteHeader(http.StatusCreated)
				_ = json.NewEncoder(w).Encode(map[string]string{"token": "tok-wa"})
				return
			}
			var res Result
			res.Status.ID = 3
			res.Stdout = []byte("999\n")
			_ = json.NewEncoder(w).Encode(res)
		})
		stub := &stubDB{
			query: func(query string, _ []driver.Value) (driver.Rows, error) {
				return &stubRows{
					cols: []string{"language", "source_code", "digest"},
					data: [][]driver.Value{{"python", "print(999)", digest}},
				}, nil
			},
			exec: func(_ string, _ []driver.Value) (driver.Result, error) {
				return driver.RowsAffected(1), nil
			},
		}
		db := stub.open()
		defer db.Close()

		w := Worker{DB: db, Client: client, Store: store}
		state, err := w.evaluate(context.Background(), job{id: "sub-4", lease: "lease-4", index: 0, attempts: 1, generation: 1})
		if err != nil {
			t.Fatalf("evaluate failed: %v", err)
		}
		if state != "WA" {
			t.Fatalf("state = %q, want WA", state)
		}
		if creates.Load() != 1 {
			t.Fatalf("create calls = %d, want 1", creates.Load())
		}
		for _, call := range stub.recorded() {
			if strings.Contains(call.query, "SET case_index=case_index+1") {
				t.Fatal("unexpected case_index advance after WA")
			}
		}
	})

	t.Run("step returns lostLease without retry write when evaluate loses lease", func(t *testing.T) {
		store, digest := newFixtureStore(t)
		client := newFixtureClient(t, func(w http.ResponseWriter, r *http.Request) {
			if r.Method == http.MethodPost {
				w.WriteHeader(http.StatusCreated)
				_ = json.NewEncoder(w).Encode(map[string]string{"token": "tok-lost"})
				return
			}
			t.Error("unexpected poll after losing lease on token save")
		})
		stub := &stubDB{
			query: func(query string, _ []driver.Value) (driver.Rows, error) {
				if strings.Contains(query, "WITH next AS") {
					return &stubRows{
						cols: []string{"submission_id", "lease", "token", "case_index", "attempts", "generation", "practice"},
						data: [][]driver.Value{{"sub-5", "lease-5", "", int64(0), int64(1), int64(1), false}},
					}, nil
				}
				return &stubRows{
					cols: []string{"language", "source_code", "digest"},
					data: [][]driver.Value{{"python", "print(int(input())*2)", digest}},
				}, nil
			},
			exec: func(query string, _ []driver.Value) (driver.Result, error) {
				if strings.Contains(query, "SET judge_token=$3") {
					return driver.RowsAffected(0), nil
				}
				return driver.RowsAffected(1), nil
			},
		}
		db := stub.open()
		defer db.Close()

		w := Worker{DB: db, Client: client, Store: store}
		worked, err := w.Step(context.Background())
		if !worked || !errors.Is(err, lostLease) {
			t.Fatalf("Step = (%v, %v), want (true, lostLease)", worked, err)
		}
		for _, call := range stub.recorded() {
			if strings.Contains(call.query, "SET lease=NULL,lease_until=NULL") || strings.Contains(call.query, "DELETE FROM submission_outbox") {
				t.Fatalf("unexpected follow-up write after lostLease: %s", call.query)
			}
		}
	})
}
