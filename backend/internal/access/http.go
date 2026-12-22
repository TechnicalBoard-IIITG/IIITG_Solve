package access

import (
	"encoding/json"
	"errors"
	"iiitgsolve/backend/internal/problems"
	"io"
	"mime"
	"net/http"
	"regexp"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
)

type Credentials func(*http.Request) (sessionDigest []byte, csrfValid bool)
type endpoint func(*http.Request, []byte) (any, error)

var uuidPattern = regexp.MustCompile("^[a-fA-F0-9]{8}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{12}$")

func (s Service) Register(r chi.Router, credentials Credentials) {
	route := func(method, path string, action endpoint) {
		r.MethodFunc(method, path, func(w http.ResponseWriter, r *http.Request) {
			if strings.HasPrefix(path, "/admin/replay") || strings.Contains(path, "/integrity") {
				w.Header().Set("Cache-Control", "private, no-store")
			}
			session, csrfOK := credentials(r)
			if len(session) == 0 {
				respond(w, nil, unavailable)
				return
			}
			if method != "GET" && !csrfOK {
				respond(w, nil, forbidden)
				return
			}
			if id := chi.URLParam(r, "id"); id != "" && !uuidPattern.MatchString(id) {
				respond(w, nil, invalid)
				return
			}
			limit := int64(4096)
			if method == "POST" && (path == "/runs" || path == "/submissions" || path == "/practice") {
				limit = 1 << 20
			}
			if path == "/replay/{id}/batches" {
				limit = 512 << 10
			}
			if method == "POST" && path == "/admin/drafts/{id}/versions" {
				limit = problems.MaxPackage
			}
			r.Body = http.MaxBytesReader(w, r.Body, limit)
			result, err := action(r, session)
			if method == "POST" && (path == "/submissions" || path == "/practice") && err == nil {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusAccepted)
				json.NewEncoder(w).Encode(result)
				return
			}
			respond(w, result, err)
		})
	}
	route("POST", "/replay/{id}/batches", s.replayBatch)
	route("POST", "/replay/sessions", s.startReplay)
	route("GET", "/admin/replay", s.replayReviewList)
	route("GET", "/admin/replay/{id}", s.reviewReplay)
	route("POST", "/admin/replay/{id}/hold", s.replayHold)
	route("GET", "/notifications", s.notifications)
	route("POST", "/admin/announcements", s.publishAnnouncement)
	route("GET", "/event-notices", func(r *http.Request, t []byte) (any, error) { return s.notices(r.Context(), t) })
	route("GET", "/events/{id}/window", func(r *http.Request, t []byte) (any, error) {
		return s.windowStatus(r.Context(), t, chi.URLParam(r, "id"))
	})
	route("POST", "/admin/settings", func(r *http.Request, t []byte) (any, error) {
		var in policyInput
		if err := decode(r, &in); err != nil {
			return nil, err
		}
		return s.futurePolicy(r.Context(), t, in)
	})
	route("GET", "/admin/events", func(r *http.Request, t []byte) (any, error) { return s.eventBoard(r.Context(), t) })
	route("GET", "/admin/events/{id}/reconciliation", s.reconcileEvent)
	route("POST", "/admin/events/{id}/actions", func(r *http.Request, t []byte) (any, error) {
		var in incidentInput
		if err := decode(r, &in); err != nil {
			return nil, err
		}
		return s.incident(r.Context(), t, chi.URLParam(r, "id"), in)
	})
	s.portalRoutes(route)
	s.questionRoutes(route)
	s.integrityRoutes(route)
	route("POST", "/admin/championship/check", s.championshipRoute("event.manage", monthCheck))
	route("POST", "/admin/championship/freeze", s.championshipRoute("event.manage", freezeMonth))
	route("POST", "/admin/championship/snapshots", s.championshipRoute("event.manage", readMonth))
	if !s.ClosedBeta {
		route("POST", "/admin/championship/allocations", s.championshipRoute("prize.approve", rehearsalList))
		route("POST", "/admin/championship/verify", s.championshipRoute("integrity.review", rehearsalAction("verify")))
		route("POST", "/admin/championship/approve", s.championshipRoute("prize.approve", rehearsalAction("approve")))
		route("POST", "/admin/championship/record", s.championshipRoute("prize.approve", rehearsalAction("record")))
	}
	boardSnapshot := func(r *http.Request, t []byte) (any, error) { return s.standings(r.Context(), t) }
	receiptSnapshot := func(r *http.Request, t []byte) (any, error) {
		return s.submissionStatus(r.Context(), t, chi.URLParam(r, "id"))
	}
	route("GET", "/standings", boardSnapshot)
	r.Get("/standings/live", snapshots(credentials, boardSnapshot))
	r.Get("/submissions/{id}/live", snapshots(credentials, receiptSnapshot))
	route("GET", "/contests", s.contestRoute())
	route("POST", "/contests/{id}/register", func(r *http.Request, t []byte) (any, error) {
		var in acceptance
		if err := decode(r, &in); err != nil {
			return nil, err
		}
		return s.registerContest(r.Context(), t, chi.URLParam(r, "id"), in)
	})
	route("POST", "/admin/contests", func(r *http.Request, t []byte) (any, error) {
		var in contestPlan
		if err := decode(r, &in); err != nil {
			return nil, err
		}
		return s.planContest(r.Context(), t, in)
	})
	route("GET", "/me/access", func(r *http.Request, t []byte) (any, error) { return s.capabilities(r.Context(), t) })
	route("GET", "/submissions/{id}", receiptSnapshot)
	route("POST", "/submissions", func(r *http.Request, t []byte) (any, error) {
		var in submissionInput
		if err := decode(r, &in); err != nil {
			return nil, err
		}
		return s.submit(r.Context(), t, r.Header.Get("Idempotency-Key"), in)
	})
	if !s.ClosedBeta {
		route("POST", "/runs", func(r *http.Request, t []byte) (any, error) {
			var in runInput
			if err := decode(r, &in); err != nil {
				return nil, err
			}
			return s.runCode(r.Context(), t, in)
		})
	}
	route("GET", "/events/{id}/problem", func(r *http.Request, t []byte) (any, error) {
		return s.releasedProblem(r.Context(), t, chi.URLParam(r, "id"))
	})
	route("GET", "/admin/potd", func(r *http.Request, t []byte) (any, error) { return s.dailyBoard(r.Context(), t) })
	route("POST", "/admin/potd/reserves/{id}", func(r *http.Request, t []byte) (any, error) {
		return s.designateReserve(r.Context(), t, chi.URLParam(r, "id"))
	})
	route("POST", "/admin/potd/{id}/resolve", func(r *http.Request, t []byte) (any, error) {
		var in dailyResolution
		if err := decode(r, &in); err != nil {
			return nil, err
		}
		return s.resolveDaily(r.Context(), t, chi.URLParam(r, "id"), in)
	})
	route("GET", "/potd/today", func(r *http.Request, t []byte) (any, error) { return s.today(r.Context(), t) })
	route("GET", "/admin/versions", func(r *http.Request, t []byte) (any, error) { return s.versions(r.Context(), t) })
	route("GET", "/admin/drafts", func(r *http.Request, t []byte) (any, error) { return s.ownDrafts(r.Context(), t) })
	route("POST", "/admin/versions/{id}/approve", func(r *http.Request, t []byte) (any, error) { return s.approve(r.Context(), t, chi.URLParam(r, "id")) })
	route("POST", "/admin/versions/{id}/validate", func(r *http.Request, t []byte) (any, error) {
		return s.validateVersion(r.Context(), t, chi.URLParam(r, "id"))
	})
	route("GET", "/admin/versions/{id}", func(r *http.Request, t []byte) (any, error) { return s.version(r.Context(), t, chi.URLParam(r, "id")) })
	route("POST", "/admin/drafts/{id}/versions", func(r *http.Request, t []byte) (any, error) {
		var p problems.Package
		if err := decode(r, &p); err != nil {
			return nil, err
		}
		return s.saveVersion(r.Context(), t, chi.URLParam(r, "id"), p)
	})
	route("GET", "/admin/role-changes", func(r *http.Request, t []byte) (any, error) { return s.pending(r.Context(), t) })
	route("POST", "/admin/role-changes", func(r *http.Request, t []byte) (any, error) {
		var p proposal
		if err := decode(r, &p); err != nil {
			return nil, err
		}
		return s.propose(r.Context(), t, p)
	})
	route("POST", "/admin/role-changes/{id}/decision", func(r *http.Request, t []byte) (any, error) {
		var p struct{ Decision string }
		if err := decode(r, &p); err != nil {
			return nil, err
		}
		return s.decide(r.Context(), t, chi.URLParam(r, "id"), p.Decision)
	})
	route("GET", "/admin/drafts/{id}/conflicts", func(r *http.Request, t []byte) (any, error) {
		return s.conflicts(r.Context(), t, chi.URLParam(r, "id"))
	})
	route("GET", "/admin/audit", func(r *http.Request, t []byte) (any, error) {
		var before int64
		if v := r.URL.Query().Get("before"); v != "" {
			var err error
			before, err = strconv.ParseInt(v, 10, 64)
			if err != nil || before <= 0 {
				return nil, invalid
			}
		}
		return s.audit(r.Context(), t, before)
	})
	route("GET", "/submission-sources/{id}", func(r *http.Request, t []byte) (any, error) { return s.source(r.Context(), t, chi.URLParam(r, "id")) })
	route("POST", "/admin/drafts", func(r *http.Request, t []byte) (any, error) {
		var in struct{ Statement string }
		if err := decode(r, &in); err != nil {
			return nil, err
		}
		return s.createDraft(r.Context(), t, in.Statement)
	})
	route("GET", "/admin/drafts/{id}", func(r *http.Request, t []byte) (any, error) {
		return s.draft(r.Context(), t, chi.URLParam(r, "id"), false)
	})
	route("POST", "/admin/drafts/{id}/review", func(r *http.Request, t []byte) (any, error) {
		return s.draft(r.Context(), t, chi.URLParam(r, "id"), true)
	})
}
func decode(r *http.Request, v any) error {
	typ, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if typ != "application/json" || r.Body == nil {
		return invalid
	}
	d := json.NewDecoder(r.Body)
	d.DisallowUnknownFields()
	if d.Decode(v) != nil || d.Decode(&struct{}{}) != io.EOF {
		return invalid
	}
	return nil
}
func respond(w http.ResponseWriter, result any, err error) {
	if err != nil {
		status := http.StatusInternalServerError
		switch {
		case errors.Is(err, validatorUnavailable), errors.Is(err, judgeUnavailable):
			status = 503
		case errors.Is(err, unavailable):
			status = 401
		case errors.Is(err, forbidden):
			status = 403
		case errors.Is(err, missing):
			status = 404
		case errors.Is(err, invalid):
			status = 400
		case errors.Is(err, conflict):
			status = 409
		}
		message := http.StatusText(status)
		if errors.Unwrap(err) == invalid {
			message = err.Error()
		}
		http.Error(w, message, status)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}
