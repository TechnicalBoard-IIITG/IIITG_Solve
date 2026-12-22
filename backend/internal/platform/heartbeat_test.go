package platform

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"testing"
)

type hbConnector struct {
	modes chan string
}

func (c hbConnector) Connect(context.Context) (driver.Conn, error) {
	return &hbConn{modes: c.modes}, nil
}
func (c hbConnector) Driver() driver.Driver { return nil }

type hbConn struct{ modes chan string }

func (c *hbConn) Prepare(string) (driver.Stmt, error) { return nil, errors.New("unsupported") }
func (c *hbConn) Close() error                        { return nil }
func (c *hbConn) Begin() (driver.Tx, error)           { return nil, errors.New("unsupported") }
func (c *hbConn) ExecContext(_ context.Context, _ string, args []driver.NamedValue) (driver.Result, error) {
	if len(args) == 1 {
		if m, ok := args[0].Value.(string); ok {
			select {
			case c.modes <- m:
			default:
			}
		}
	}
	return driver.RowsAffected(1), nil
}

func TestWorkerHeartbeat(t *testing.T) {
	modes := make(chan string, 1)
	db := sql.OpenDB(hbConnector{modes: modes})
	defer db.Close()

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		defer close(done)
		WorkerHeartbeat(ctx, db, "enabled")
	}()

	got := <-modes
	cancel()
	<-done

	if got != "enabled" {
		t.Fatalf("mode = %q, want enabled", got)
	}
}
