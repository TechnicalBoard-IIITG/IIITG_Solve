package main

import (
	"context"
	"database/sql"
	"iiitgsolve/backend/internal/auth"
	"iiitgsolve/backend/internal/problems"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	_ "github.com/lib/pq"
)

func main() {
	db, err := sql.Open("postgres", os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	// Queue bursts inside the API, leaving connections for judging and scheduling.
	connections := 24
	if raw := os.Getenv("API_DB_CONNECTIONS"); raw != "" {
		connections, err = strconv.Atoi(raw)
		if err != nil || connections < 1 {
			log.Fatal("API_DB_CONNECTIONS must be a positive integer")
		}
	}
	db.SetMaxOpenConns(connections)
	db.SetMaxIdleConns(connections)
	db.SetConnMaxIdleTime(5 * time.Minute)
	router := chi.NewRouter()
	local := os.Getenv("AUTH_LOCAL_MAIL") == "true"
	store, err := problems.NewStore(os.Getenv("S3_ENDPOINT"), os.Getenv("S3_BUCKET"), os.Getenv("S3_ACCESS_KEY"), os.Getenv("S3_SECRET_KEY"), os.Getenv("S3_LOCAL_HTTP") != "true")
	if err != nil {
		log.Fatal(err)
	}
	beta := os.Getenv("CLOSED_BETA")
	if beta != "" && beta != "true" {
		log.Fatal("set CLOSED_BETA=true or omit it")
	}
	if beta == "true" && (local || os.Getenv("S3_LOCAL_HTTP") == "true" || os.Getenv("SMTP_ADDRESS") == "" || os.Getenv("MOCK_RUN_URL") != "" || os.Getenv("BETA_APPROVAL_REF") == "") {
		log.Fatal("closed beta requires an approval reference, secure storage and mail, and no mock runs")
	}
	service := auth.Service{ClosedBeta: beta == "true", DB: db, Store: store, Deliver: auth.Mailer(os.Getenv("SMTP_ADDRESS"), local), SecureCookies: !local}
	service.ValidatorURL = os.Getenv("VALIDATOR_URL")
	service.MockRunURL = os.Getenv("MOCK_RUN_URL")
	service.Register(router)
	router.Get("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	})
	router.Get("/readyz", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		if err := db.PingContext(ctx); err != nil {
			http.Error(w, "database unavailable", http.StatusServiceUnavailable)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"ready"}`))
	})
	server := http.Server{Addr: ":8080", Handler: router, ReadHeaderTimeout: 5 * time.Second}
	log.Fatal(server.ListenAndServe())
}
