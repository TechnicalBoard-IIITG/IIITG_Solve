package main

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"io"
	"strings"
	"testing"
)

type stubConnector struct {
	state *stubDBState
}

type stubDBState struct {
	rosterErr        error
	yearRowsAffected int64
	yearErr          error
	sessionErr       error
	deletedSessions  []string
	committed        bool
	rolledBack       bool
	queries          []string
}

func (c stubConnector) Connect(context.Context) (driver.Conn, error) {
	return &stubConn{state: c.state}, nil
}
func (c stubConnector) Driver() driver.Driver { return nil }

type stubConn struct {
	state *stubDBState
}

func (c *stubConn) Prepare(string) (driver.Stmt, error) { return nil, errors.New("unsupported") }
func (c *stubConn) Close() error                        { return nil }
func (c *stubConn) Begin() (driver.Tx, error)           { return &stubTx{state: c.state}, nil }
func (c *stubConn) BeginTx(context.Context, driver.TxOptions) (driver.Tx, error) {
	return &stubTx{state: c.state}, nil
}

func (c *stubConn) QueryContext(_ context.Context, query string, _ []driver.NamedValue) (driver.Rows, error) {
	c.state.queries = append(c.state.queries, query)
	if strings.Contains(query, "INSERT INTO student_roster") {
		if c.state.rosterErr != nil {
			return nil, c.state.rosterErr
		}
		return &stubRows{vals: [][]driver.Value{{"roster-id-1"}}}, nil
	}
	return nil, errors.New("unexpected query")
}

func (c *stubConn) ExecContext(_ context.Context, query string, args []driver.NamedValue) (driver.Result, error) {
	c.state.queries = append(c.state.queries, query)
	if strings.Contains(query, "INSERT INTO roster_years") {
		if c.state.yearErr != nil {
			return nil, c.state.yearErr
		}
		return driver.RowsAffected(c.state.yearRowsAffected), nil
	}
	if strings.Contains(query, "DELETE FROM sessions") {
		if c.state.sessionErr != nil {
			return nil, c.state.sessionErr
		}
		if len(args) > 0 {
			if email, ok := args[0].Value.(string); ok {
				c.state.deletedSessions = append(c.state.deletedSessions, email)
			}
		}
		return driver.RowsAffected(1), nil
	}
	return nil, errors.New("unexpected exec")
}

type stubTx struct{ state *stubDBState }

func (t *stubTx) Commit() error   { t.state.committed = true; return nil }
func (t *stubTx) Rollback() error { t.state.rolledBack = true; return nil }

type stubRows struct {
	vals [][]driver.Value
	idx  int
}

func (r *stubRows) Columns() []string { return []string{"id"} }
func (r *stubRows) Close() error      { return nil }
func (r *stubRows) Next(dest []driver.Value) error {
	if r.idx >= len(r.vals) {
		return io.EOF
	}
	copy(dest, r.vals[r.idx])
	r.idx++
	return nil
}

func openStubDB(t *testing.T, state *stubDBState) *sql.DB {
	t.Helper()
	db := sql.OpenDB(stubConnector{state: state})
	t.Cleanup(func() { _ = db.Close() })
	return db
}

const validHeader = "email,roll_number,active,effective_month,study_year\n"

func TestRosterRunValidationErrors(t *testing.T) {
	cases := []struct {
		name string
		csv  string
		want string
	}{
		{name: "empty input", csv: "", want: "header"},
		{name: "wrong header", csv: "email,roll,active,month,year\n", want: "header"},
		{name: "wrong column count", csv: validHeader + "alice@iiitg.ac.in,2401001,true,2026-04-01\n", want: "invalid CSV row 2"},
		{name: "external email", csv: validHeader + "alice@gmail.com,2401001,true,2026-04-01,1\n", want: "row 2"},
		{name: "invalid active flag", csv: validHeader + "alice@iiitg.ac.in,2401001,maybe,2026-04-01,1\n", want: "row 2"},
		{name: "invalid date format", csv: validHeader + "alice@iiitg.ac.in,2401001,true,2026/04/01,1\n", want: "row 2"},
		{name: "non-first-of-month date", csv: validHeader + "alice@iiitg.ac.in,2401001,true,2026-04-02,1\n", want: "row 2"},
		{name: "year below range", csv: validHeader + "alice@iiitg.ac.in,2401001,true,2026-04-01,0\n", want: "row 2"},
		{name: "year above range", csv: validHeader + "alice@iiitg.ac.in,2401001,true,2026-04-01,5\n", want: "row 2"},
		{name: "blank roll number", csv: validHeader + "alice@iiitg.ac.in,   ,true,2026-04-01,1\n", want: "row 2"},
		{
			name: "duplicate email",
			csv: validHeader +
				"alice@iiitg.ac.in,2401001,true,2026-04-01,1\n" +
				"ALICE@iiitg.ac.in,2401001,true,2026-04-01,1\n",
			want: "row 3",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			state := &stubDBState{yearRowsAffected: 1}
			db := openStubDB(t, state)
			err := run(context.Background(), db, strings.NewReader(tc.csv))
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("err = %v, want substring %q", err, tc.want)
			}
			if state.committed {
				t.Fatal("transaction should not commit on error")
			}
		})
	}
}

func TestRosterRunTransactions(t *testing.T) {
	t.Run("commits active student without deleting sessions", func(t *testing.T) {
		state := &stubDBState{yearRowsAffected: 1}
		db := openStubDB(t, state)
		csv := validHeader + "alice@iiitg.ac.in,2401001,true,2026-04-01,1\n"
		if err := run(context.Background(), db, strings.NewReader(csv)); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !state.committed || len(state.deletedSessions) != 0 {
			t.Fatalf("committed=%v deletedSessions=%v", state.committed, state.deletedSessions)
		}
	})

	t.Run("deactivating student deletes sessions", func(t *testing.T) {
		state := &stubDBState{yearRowsAffected: 1}
		db := openStubDB(t, state)
		csv := validHeader + "bob@iiitg.ac.in,2401002,false,2026-04-01,2\n"
		if err := run(context.Background(), db, strings.NewReader(csv)); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !state.committed || len(state.deletedSessions) != 1 || state.deletedSessions[0] != "bob@iiitg.ac.in" {
			t.Fatalf("committed=%v deletedSessions=%v", state.committed, state.deletedSessions)
		}
	})

	t.Run("rolls back on roster identity conflict", func(t *testing.T) {
		state := &stubDBState{rosterErr: sql.ErrNoRows, yearRowsAffected: 1}
		db := openStubDB(t, state)
		csv := validHeader + "alice@iiitg.ac.in,2401001,true,2026-04-01,1\n"
		if err := run(context.Background(), db, strings.NewReader(csv)); err == nil || !strings.Contains(err.Error(), "identity conflict") {
			t.Fatalf("err = %v, want identity conflict", err)
		}
		if state.committed || !state.rolledBack {
			t.Fatalf("committed=%v rolledBack=%v", state.committed, state.rolledBack)
		}
	})

	t.Run("rolls back when existing month has different year", func(t *testing.T) {
		state := &stubDBState{yearRowsAffected: 0}
		db := openStubDB(t, state)
		csv := validHeader + "alice@iiitg.ac.in,2401001,true,2026-04-01,3\n"
		if err := run(context.Background(), db, strings.NewReader(csv)); err == nil || !strings.Contains(err.Error(), "different verified year") {
			t.Fatalf("err = %v, want different verified year", err)
		}
		if state.committed || !state.rolledBack {
			t.Fatalf("committed=%v rolledBack=%v", state.committed, state.rolledBack)
		}
	})
}
