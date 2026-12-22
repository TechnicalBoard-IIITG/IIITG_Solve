package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"
)

func newHandler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /runs", func(w http.ResponseWriter, r *http.Request) {
		var in struct{ Language, Source, Stdin string }
		dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
		if r.Body == nil || dec.Decode(&in) != nil || dec.Decode(&struct{}{}) != io.EOF || (in.Language != "python" && in.Language != "cpp") || len(in.Source) == 0 || len(in.Source) > 65536 || len(in.Stdin) > 65536 {
			http.Error(w, "Invalid run", http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		unit := "bytes"
		if len(in.Stdin) == 1 {
			unit = "byte"
		}
		_ = json.NewEncoder(w).Encode(map[string]string{"status": "mock", "stdout": fmt.Sprintf("Mock judge received %s source and %d %s of input.", in.Language, len(in.Stdin), unit)})
	})
	mux.HandleFunc("POST /submissions", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"token":"local-fixture"}`))
	})
	mux.HandleFunc("GET /submissions/local-fixture", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":{"id":3,"description":"Accepted"},"stdout":"mock result"}`))
	})
	return mux
}

// The local fixture returns a deterministic result without executing submissions.
func main() {
	server := http.Server{Addr: ":8080", Handler: newHandler(), ReadHeaderTimeout: 5 * time.Second}
	log.Fatal(server.ListenAndServe())
}
