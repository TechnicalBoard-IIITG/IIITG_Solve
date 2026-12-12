package platform

import (
	"context"
	"database/sql"
	"log"
	"time"
)

// WorkerHeartbeat runs alongside judging so a long-running case still reports liveness.
func WorkerHeartbeat(ctx context.Context, db *sql.DB, mode string) {
	ticker := time.NewTicker(15 * time.Second)
	defer ticker.Stop()
	for ctx.Err() == nil {
		pass, cancel := context.WithTimeout(ctx, 3*time.Second)
		_, err := db.ExecContext(pass, `UPDATE operational_health SET worker_seen=now(),worker_mode=$1`, mode)
		cancel()
		if err != nil && ctx.Err() == nil {
			log.Print("worker heartbeat unavailable")
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}
