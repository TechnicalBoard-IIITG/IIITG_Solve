package main

import (
	"context"
	"database/sql"
	_ "github.com/lib/pq"
	"iiitgsolve/backend/internal/judge"
	"iiitgsolve/backend/internal/platform"
	"iiitgsolve/backend/internal/problems"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	db, err := sql.Open("postgres", os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatal("invalid worker database configuration")
	}
	defer db.Close()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	endpoint := os.Getenv("JUDGE0_URL")
	if endpoint == "" {
		platform.WorkerHeartbeat(ctx, db, "disabled")
		return
	}
	client, err := judge.NewClient(endpoint, os.Getenv("JUDGE0_TOKEN"))
	if err != nil {
		log.Fatal(err)
	}
	store, err := problems.NewStore(os.Getenv("S3_ENDPOINT"), os.Getenv("S3_BUCKET"), os.Getenv("S3_ACCESS_KEY"), os.Getenv("S3_SECRET_KEY"), os.Getenv("S3_LOCAL_HTTP") != "true")
	if err != nil {
		log.Fatal("invalid worker storage configuration")
	}
	done := make(chan struct{})
	go func() { defer close(done); platform.WorkerHeartbeat(ctx, db, "enabled") }()
	defer func() { stop(); <-done }()
	worker := judge.Worker{DB: db, Client: client, Store: store}
	for ctx.Err() == nil {
		worked, err := worker.Step(ctx)
		if err != nil && ctx.Err() == nil {
			log.Print("judge queue operation failed")
		}
		if !worked || err != nil {
			select {
			case <-ctx.Done():
				return
			case <-time.After(time.Second):
			}
		}
	}
}
