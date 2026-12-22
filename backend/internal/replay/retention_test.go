package replay

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"io"
	"strings"
	"testing"
)

type retentionConnector struct{ state *retentionState }

type retentionState struct {
	claimID        string
	removeErr      error
	removed        []string
	purgeUpdated   bool
	deletedTables  []string
	auditInserted  bool
	committedCount int
	rolledBack     int
}

func (c retentionConnector) Connect(context.Context) (driver.Conn, error) {
	return &retentionConn{state: c.state}, nil
}
func (c retentionConnector) Driver() driver.Driver { return nil }

type retentionConn struct{ state *retentionState }

func (c *retentionConn) Prepare(string) (driver.Stmt, error) { return nil, errors.New("unsupported") }
func (c *retentionConn) Close() error                        { return nil }
func (c *retentionConn) Begin() (driver.Tx, error)           { return &retentionTx{state: c.state}, nil }
func (c *retentionConn) BeginTx(context.Context, driver.TxOptions) (driver.Tx, error) {
	return &retentionTx{state: c.state}, nil
}

func (c *retentionConn) QueryContext(_ context.Context, query string, _ []driver.NamedValue) (driver.Rows, error) {
	if strings.Contains(query, "SELECT r.id FROM replay_sessions") ||
		strings.Contains(query, "SET purge_started_at=clock_timestamp()") {
		if c.state.claimID == "" {
			return &oneColRows{}, nil
		}
		return &oneColRows{vals: []string{c.state.claimID}}, nil
	}
	if strings.Contains(query, "SET purged_at=clock_timestamp()") {
		c.state.purgeUpdated = true
		return &oneColRows{vals: []string{c.state.claimID}}, nil
	}
	return nil, errors.New("unexpected query: " + query)
}

func (c *retentionConn) ExecContext(_ context.Context, query string, _ []driver.NamedValue) (driver.Result, error) {
	switch {
	case strings.Contains(query, "DELETE FROM replay_batches"):
		c.state.deletedTables = append(c.state.deletedTables, "replay_batches")
	case strings.Contains(query, "DELETE FROM replay_markers"):
		c.state.deletedTables = append(c.state.deletedTables, "replay_markers")
	case strings.Contains(query, "DELETE FROM replay_checkpoints"):
		c.state.deletedTables = append(c.state.deletedTables, "replay_checkpoints")
	case strings.Contains(query, "INSERT INTO audit_logs"):
		c.state.auditInserted = true
	default:
		return nil, errors.New("unexpected exec: " + query)
	}
	return driver.RowsAffected(1), nil
}

type retentionTx struct{ state *retentionState }

func (t *retentionTx) Commit() error   { t.state.committedCount++; return nil }
func (t *retentionTx) Rollback() error { t.state.rolledBack++; return nil }

type oneColRows struct {
	vals []string
	idx  int
}

func (r *oneColRows) Columns() []string { return []string{"id"} }
func (r *oneColRows) Close() error      { return nil }
func (r *oneColRows) Next(dest []driver.Value) error {
	if r.idx >= len(r.vals) {
		return io.EOF
	}
	dest[0] = r.vals[r.idx]
	r.idx++
	return nil
}

func TestExpire(t *testing.T) {
	t.Run("no eligible recording does not call remove", func(t *testing.T) {
		state := &retentionState{}
		db := sql.OpenDB(retentionConnector{state: state})
		defer db.Close()

		called := false
		expired, err := Expire(context.Background(), db, 30, func(context.Context, string) error {
			called = true
			return nil
		})
		if err != nil || expired || called {
			t.Fatalf("expired=%v err=%v called=%v", expired, err, called)
		}
	})

	t.Run("storage delete error leaves DB row unpurged", func(t *testing.T) {
		state := &retentionState{claimID: "sess-1", removeErr: errors.New("s3 down")}
		db := sql.OpenDB(retentionConnector{state: state})
		defer db.Close()

		expired, err := Expire(context.Background(), db, 30, func(_ context.Context, id string) error {
			state.removed = append(state.removed, id)
			return state.removeErr
		})
		if err == nil || !strings.Contains(err.Error(), "sess-1") || expired {
			t.Fatalf("expired=%v err=%v", expired, err)
		}
		if state.purgeUpdated || state.auditInserted {
			t.Fatalf("row should not be marked purged on delete failure: %+v", state)
		}
	})

	t.Run("deletes objects, clears tables, and writes audit log", func(t *testing.T) {
		state := &retentionState{claimID: "sess-2"}
		db := sql.OpenDB(retentionConnector{state: state})
		defer db.Close()

		expired, err := Expire(context.Background(), db, 30, func(_ context.Context, id string) error {
			state.removed = append(state.removed, id)
			return nil
		})
		if err != nil || !expired {
			t.Fatalf("expired=%v err=%v", expired, err)
		}
		if len(state.removed) != 1 || state.removed[0] != "sess-2" {
			t.Fatalf("removed = %v", state.removed)
		}
		if !state.purgeUpdated || !state.auditInserted || len(state.deletedTables) != 3 {
			t.Fatalf("unexpected state: %+v", state)
		}
	})
}
