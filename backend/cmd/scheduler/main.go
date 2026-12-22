package main

import (
	"context"
	"database/sql"
	"errors"
	"log"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	_ "github.com/lib/pq"

	"iiitgsolve/backend/internal/problems"
	"iiitgsolve/backend/internal/replay"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	db, err := sql.Open("postgres", os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	days, store := retentionConfig()
	if len(os.Args) == 2 && os.Args[1] == "--purge-replay-once" {
		if store == nil {
			log.Fatal("REPLAY_RETENTION_DAYS is required")
		}
		if err := expireReplay(ctx, db, days, store); err != nil {
			log.Fatal(err)
		}
		return
	}
	if store != nil {
		done := make(chan struct{})
		go func() {
			defer close(done)
			runReplayRetention(ctx, db, days, store)
		}()
		defer func() {
			stop()
			<-done
		}()
	}
	ticker := time.NewTicker(15 * time.Second)
	defer ticker.Stop()
	for {
		pass, cancel := context.WithTimeout(ctx, 30*time.Second)
		// Separate autocommits make the assignment durable before publication.
		var reserved, transitions int
		err = db.QueryRowContext(pass, "SELECT daily_plan()").Scan(&reserved)
		if err == nil {
			err = db.QueryRowContext(pass, "SELECT daily_release()").Scan(&transitions)
		}
		cancel()
		beat, finish := context.WithTimeout(ctx, 3*time.Second)
		_, beatErr := db.ExecContext(beat, "UPDATE operational_health SET scheduler_seen=now(),scheduler_ok=$1", err == nil)
		finish()
		if beatErr != nil && ctx.Err() == nil {
			log.Print("scheduler heartbeat unavailable")
		}
		if err != nil && ctx.Err() == nil {
			log.Printf("daily scheduler: %v", err)
		} else if reserved+transitions > 0 {
			log.Printf("daily reservations=%d transitions=%d", reserved, transitions)
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func retentionConfig() (int, *problems.Store) {
	days, store, err := loadRetentionConfig(os.Getenv)
	if err != nil {
		log.Fatal(err)
	}
	return days, store
}

func loadRetentionConfig(getenv func(string) string) (int, *problems.Store, error) {
	value := getenv("REPLAY_RETENTION_DAYS")
	if value == "" {
		return 0, nil, nil
	}
	days, err := strconv.Atoi(value)
	if err != nil || days < 1 || days > 3650 {
		return 0, nil, errors.New("REPLAY_RETENTION_DAYS must be between 1 and 3650")
	}
	store, err := problems.NewStore(getenv("S3_ENDPOINT"), getenv("S3_BUCKET"), getenv("S3_ACCESS_KEY"), getenv("S3_SECRET_KEY"), getenv("S3_LOCAL_HTTP") != "true")
	if err != nil {
		return 0, nil, err
	}
	return days, store, nil
}

func runReplayRetention(ctx context.Context, db *sql.DB, days int, store *problems.Store) {
	ticker := time.NewTicker(15 * time.Second)
	defer ticker.Stop()
	for {
		if err := expireReplay(ctx, db, days, store); err != nil && ctx.Err() == nil {
			log.Printf("replay expiry: %v", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func expireReplay(ctx context.Context, db *sql.DB, days int, store *problems.Store) error {
	pass, cancel := context.WithTimeout(ctx, 25*time.Second)
	defer cancel()
	// Bound work per scheduler pass while allowing small recordings to drain.
	for range 20 {
		expired, err := replay.Expire(pass, db, days, store.DeleteReplay)
		if err != nil || !expired {
			return err
		}
	}
	return nil
}
