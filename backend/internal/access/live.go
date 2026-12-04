package access

import (
	"bytes"
	"encoding/json"
	"fmt"
	"github.com/go-chi/chi/v5"
	"net/http"
	"time"
)

// Every connection starts with a fresh authorized snapshot. No event offset or
// in-memory message backlog is needed to recover from a disconnect.
func snapshots(credentials Credentials, load endpoint) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		token, _ := credentials(r)
		if len(token) == 0 {
			respond(w, nil, unavailable)
			return
		}
		if id := chi.URLParam(r, "id"); id != "" && !uuidPattern.MatchString(id) {
			respond(w, nil, invalid)
			return
		}
		controller := http.NewResponseController(w)
		ticker := time.NewTicker(3 * time.Second)
		defer ticker.Stop()
		var previous []byte
		for {
			result, err := load(r, token)
			if err != nil {
				if previous == nil {
					respond(w, nil, err)
				} else {
					fmt.Fprint(w, "event: unavailable\ndata: {}\n\n")
					controller.Flush()
				}
				return
			}
			data, err := json.Marshal(result)
			if err != nil {
				return
			}
			if previous == nil {
				w.Header().Set("Content-Type", "text/event-stream")
				w.Header().Set("Cache-Control", "private, no-store")
				w.Header().Set("X-Accel-Buffering", "no")
			}
			controller.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if !bytes.Equal(previous, data) {
				_, err = fmt.Fprintf(w, "data: %s\n\n", data)
				previous = data
			} else {
				_, err = fmt.Fprint(w, ": heartbeat\n\n")
			}
			if err != nil || controller.Flush() != nil {
				return
			}
			if receipt, ok := result.(receipt); ok && receipt.State != "queued" {
				return
			}
			select {
			case <-r.Context().Done():
				return
			case <-ticker.C:
			}
		}
	}
}
