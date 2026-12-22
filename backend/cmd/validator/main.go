package main

import (
	"context"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"time"

	"iiitgsolve/backend/internal/problems"
	"iiitgsolve/backend/internal/validation"
)

func newHandler() http.Handler {
	mux := http.NewServeMux()
	slot := make(chan struct{}, 1)
	mux.HandleFunc("POST /validate", func(w http.ResponseWriter, r *http.Request) {
		select {
		case slot <- struct{}{}:
			defer func() { <-slot }()
		default:
			http.Error(w, "Busy", 429)
			return
		}
		dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, problems.MaxPackage))
		var p problems.Package
		if err := dec.Decode(&p); err != nil || dec.Decode(&struct{}{}) != io.EOF || p.Check() != nil {
			http.Error(w, "Invalid package", 400)
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
		defer cancel()
		report, err := validation.Run(ctx, p)
		if err != nil {
			http.Error(w, "Validation interrupted", 503)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(report)
	})
	return mux
}

func main() {
	server := http.Server{Addr: ":8080", Handler: newHandler(), ReadTimeout: 10 * time.Second, WriteTimeout: 40 * time.Second}
	log.Fatal(server.ListenAndServe())
}
