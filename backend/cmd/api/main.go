package main

import (
	"context"
	"database/sql"
	"errors"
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

type apiConfig struct {
	dbConnections int
	closedBeta    bool
	localMail     bool
	s3LocalHTTP   bool
	smtpAddress   string
	validatorURL  string
	mockRunURL    string
}

func parseAPIConfig(getenv func(string) string) (apiConfig, error) {
	// Queue bursts inside the API, leaving connections for judging and scheduling.
	cfg := apiConfig{
		dbConnections: 24,
		localMail:     getenv("AUTH_LOCAL_MAIL") == "true",
		s3LocalHTTP:   getenv("S3_LOCAL_HTTP") == "true",
		smtpAddress:   getenv("SMTP_ADDRESS"),
		validatorURL:  getenv("VALIDATOR_URL"),
		mockRunURL:    getenv("MOCK_RUN_URL"),
	}
	if raw := getenv("API_DB_CONNECTIONS"); raw != "" {
		connections, err := strconv.Atoi(raw)
		if err != nil || connections < 1 {
			return apiConfig{}, errors.New("API_DB_CONNECTIONS must be a positive integer")
		}
		cfg.dbConnections = connections
	}
	beta := getenv("CLOSED_BETA")
	if beta != "" && beta != "true" {
		return apiConfig{}, errors.New("set CLOSED_BETA=true or omit it")
	}
	cfg.closedBeta = beta == "true"
	if cfg.closedBeta && (cfg.localMail || cfg.s3LocalHTTP || cfg.smtpAddress == "" || cfg.mockRunURL != "" || getenv("BETA_APPROVAL_REF") == "") {
		return apiConfig{}, errors.New("closed beta requires an approval reference, secure storage and mail, and no mock runs")
	}
	return cfg, nil
}

func registerHealth(router chi.Router, ping func(context.Context) error) {
	router.Get("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	})
	router.Get("/readyz", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		if err := ping(ctx); err != nil {
			http.Error(w, "database unavailable", http.StatusServiceUnavailable)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"ready"}`))
	})
}

func main() {
	cfg, err := parseAPIConfig(os.Getenv)
	if err != nil {
		log.Fatal(err)
	}
	db, err := sql.Open("postgres", os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(cfg.dbConnections)
	db.SetMaxIdleConns(cfg.dbConnections)
	db.SetConnMaxIdleTime(5 * time.Minute)
	router := chi.NewRouter()
	store, err := problems.NewStore(os.Getenv("S3_ENDPOINT"), os.Getenv("S3_BUCKET"), os.Getenv("S3_ACCESS_KEY"), os.Getenv("S3_SECRET_KEY"), !cfg.s3LocalHTTP)
	if err != nil {
		log.Fatal(err)
	}
	service := auth.Service{ClosedBeta: cfg.closedBeta, DB: db, Store: store, Deliver: auth.Mailer(cfg.smtpAddress, cfg.localMail), SecureCookies: !cfg.localMail}
	service.ValidatorURL = cfg.validatorURL
	service.MockRunURL = cfg.mockRunURL
	service.Register(router)
	registerHealth(router, db.PingContext)
	server := http.Server{Addr: ":8080", Handler: router, ReadHeaderTimeout: 5 * time.Second}
	log.Fatal(server.ListenAndServe())
}
