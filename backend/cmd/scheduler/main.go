package main

import (
	"context"
	"database/sql"
	_ "github.com/lib/pq"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	db, err := sql.Open("postgres", os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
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
