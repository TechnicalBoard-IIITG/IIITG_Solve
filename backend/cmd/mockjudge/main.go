package main

import (
	"log"
	"net/http"
	"time"
)

// The local fixture returns a deterministic result without executing submissions.
func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /submissions", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"token":"local-fixture"}`))
	})
	mux.HandleFunc("GET /submissions/local-fixture", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":{"id":3,"description":"Accepted"},"stdout":"mock result"}`))
	})
	server := http.Server{Addr: ":8080", Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	log.Fatal(server.ListenAndServe())
}
