package httpapi

import (
	"crypto/subtle"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"

	appjobs "github.com/crankyDino/headhunter/api/internal/application/jobs"
	"github.com/crankyDino/headhunter/api/internal/platform/mediator"
)

// InternalTriggerSecretHeader carries the shared secret for /internal/*
// endpoints. It's deliberately not Authorization: these are system
// triggers (any external scheduler), not user requests, and must never
// be satisfiable by a user's Supabase JWT.
const InternalTriggerSecretHeader = "X-Internal-Trigger-Secret"

const (
	defaultProcessJobsLimit = 5
	maxProcessJobsLimit     = 20
)

// RequireInternalTriggerSecret rejects any request whose
// X-Internal-Trigger-Secret header doesn't match secret, compared in
// constant time. An empty configured secret fails closed: every request
// gets 404, as if the endpoint didn't exist (NewRouter also skips
// registering the route entirely in that case — this is the second
// line of defence).
func RequireInternalTriggerSecret(secret string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if secret == "" {
				http.NotFound(w, r)
				return
			}
			got := r.Header.Get(InternalTriggerSecretHeader)
			if subtle.ConstantTimeCompare([]byte(got), []byte(secret)) != 1 {
				http.Error(w, "invalid or missing "+InternalTriggerSecretHeader+" header", http.StatusUnauthorized)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

type processJobsResult struct {
	JobID  string `json:"job_id"`
	Type   string `json:"type"`
	Status string `json:"status"`
}

type processJobsResponseBody struct {
	Claimed   int                 `json:"claimed"`
	Succeeded int                 `json:"succeeded"`
	Failed    int                 `json:"failed"`
	Results   []processJobsResult `json:"results"`
}

// processJobsHandler is POST /internal/jobs/process: synchronously claims
// and runs up to ?limit= pending jobs (default 5, capped at 20) through
// the same claim-and-run code cmd/worker uses, then returns a summary.
// It's a plain authenticated POST with no caller-specific behaviour, so
// any scheduler (cron+curl, n8n, Render Cron Jobs, ...) can drive it.
func processJobsHandler(m *mediator.Mediator) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		limit := defaultProcessJobsLimit
		if q := r.URL.Query(); q.Has("limit") {
			n, err := strconv.Atoi(q.Get("limit"))
			if err != nil || n < 1 {
				http.Error(w, "limit must be a positive integer", http.StatusBadRequest)
				return
			}
			limit = min(n, maxProcessJobsLimit)
		}

		resp, err := mediator.Send[appjobs.ProcessBatchCommand, appjobs.ProcessBatchResponse](r.Context(), m, appjobs.ProcessBatchCommand{Limit: limit})
		if err != nil {
			if errors.Is(err, appjobs.ErrInvalidBatchLimit) {
				http.Error(w, "limit must be a positive integer", http.StatusBadRequest)
				return
			}
			// Infrastructure failure (claim/complete/fail). Jobs already
			// run in this batch were written back before this point.
			log.Printf("internal/jobs/process: stopped after %d claimed: %v", resp.Claimed, err)
			http.Error(w, "internal error", http.StatusInternalServerError)
			return
		}

		body := processJobsResponseBody{
			Claimed:   resp.Claimed,
			Succeeded: resp.Succeeded,
			Failed:    resp.Failed,
			Results:   make([]processJobsResult, 0, len(resp.Results)),
		}
		for _, o := range resp.Results {
			body.Results = append(body.Results, processJobsResult{
				JobID:  o.JobID.String(),
				Type:   string(o.Type),
				Status: string(o.Status),
			})
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(body)
	}
}
