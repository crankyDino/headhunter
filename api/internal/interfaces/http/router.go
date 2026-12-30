// Package httpapi is the interfaces layer: HTTP handlers and the router.
// Handlers call the mediator only; they never import application or
// infrastructure concrete types directly (see ADR-0001, ADR-0002).
package httpapi

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/crankyDino/headhunter/api/internal/application/ping"
	"github.com/crankyDino/headhunter/api/internal/domain"
	"github.com/crankyDino/headhunter/api/internal/platform/mediator"
)

// RouterOption configures optional, off-by-default parts of the router.
type RouterOption func(*routerOptions)

type routerOptions struct {
	internalTriggerSecret string
}

// WithInternalTriggerSecret enables POST /internal/jobs/process, guarded
// by the given shared secret (see RequireInternalTriggerSecret). An
// empty secret leaves it disabled — the default without this option.
func WithInternalTriggerSecret(secret string) RouterOption {
	return func(o *routerOptions) { o.internalTriggerSecret = secret }
}

// NewRouter builds the HTTP router for the API, wired against the given
// mediator and TokenVerifier. This is called once from the composition
// root (cmd/server).
func NewRouter(m *mediator.Mediator, verifier domain.TokenVerifier, opts ...RouterOption) http.Handler {
	var o routerOptions
	for _, opt := range opts {
		opt(&o)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", healthzHandler(m))

	auth := RequireAuth(verifier)
	mux.Handle("POST /cvs", auth(createCVHandler(m)))
	mux.Handle("GET /cvs", auth(listCVsHandler(m)))
	mux.Handle("GET /cvs/{id}", auth(getCVHandler(m)))
	mux.Handle("PATCH /cvs/{id}/content", auth(updateCVContentHandler(m)))

	mux.Handle("POST /search-profiles", auth(createSearchProfileHandler(m)))
	mux.Handle("GET /search-profiles", auth(listSearchProfilesHandler(m)))
	mux.Handle("GET /search-profiles/{id}", auth(getSearchProfileHandler(m)))
	mux.Handle("PATCH /search-profiles/{id}", auth(updateSearchProfileHandler(m)))
	mux.Handle("DELETE /search-profiles/{id}", auth(deleteSearchProfileHandler(m)))
	mux.Handle("GET /search-profiles/{id}/feed", auth(getFeedHandler(m)))
	mux.Handle("PATCH /feed/{id}/status", auth(updateFeedStatusHandler(m)))
	mux.Handle("GET /me/export", auth(exportMyDataHandler(m)))
	mux.Handle("DELETE /me", auth(deleteMyAccountHandler(m)))
	mux.Handle("GET /me/settings", auth(getMySettingsHandler(m)))
	mux.Handle("PATCH /me/settings", auth(patchMySettingsHandler(m)))
	mux.Handle("POST /me/consents/{type}/grant", auth(grantConsentHandler(m)))
	mux.Handle("POST /me/consents/{type}/revoke", auth(revokeConsentHandler(m)))
	mux.Handle("POST /cv-templates", auth(uploadCVTemplateHandler(m)))
	mux.Handle("GET /cv-templates", auth(listCVTemplatesHandler(m)))
	mux.Handle("DELETE /cv-templates/{id}", auth(deleteCVTemplateHandler(m)))
	mux.Handle("POST /cvs/{cv_id}/listings/{listing_id}/score", auth(scoreListingHandler(m)))
	mux.Handle("POST /cvs/{cv_id}/listings/{listing_id}/tailor", auth(tailorCVHandler(m)))
	mux.Handle("GET /cv-templates/{id}/render", auth(renderCVHandler(m)))
	mux.Handle("GET /roles", auth(listRolesHandler(m)))
	mux.Handle("GET /roles/suggest", auth(suggestRolesHandler(m)))
	mux.Handle("GET /jobs/{id}", auth(getJobHandler(m)))
	// A logged-in user clicking a dashboard button, not a machine
	// caller — normal session auth, unlike /internal/*'s shared secret
	// (which must never be embedded in client-side JS).
	mux.Handle("POST /ingest", auth(triggerIngestHandler(m)))
	mux.Handle("GET /source-companies", auth(listSourceCompaniesHandler(m)))

	// System trigger, not a user action: shared-secret auth, never the
	// Supabase JWT path. Not registered at all (404) unless a secret is
	// configured — fail closed.
	if o.internalTriggerSecret != "" {
		internal := RequireInternalTriggerSecret(o.internalTriggerSecret)
		mux.Handle("POST /internal/jobs/process", internal(processJobsHandler(m)))
		// Slice 11 (morning email) scaffold: lists who's eligible for a
		// digest. Counts are zeroed until the real aggregation lands —
		// see application/digest's package doc. Same shared-secret auth
		// as the line above, same fail-closed-when-unset behavior.
		mux.Handle("GET /internal/digest/users", internal(listDigestEligibleUsersHandler(m)))
	}

	return mux
}

func healthzHandler(m *mediator.Mediator) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		resp, err := mediator.Send[ping.Query, ping.Response](r.Context(), m, ping.Query{})
		if err != nil {
			// /healthz deliberately echoes err in the body (unlike every
			// other handler) — it's an infra probe, not user-facing API,
			// and the DB-connectivity detail is exactly what a health
			// check needs to show. Still logged server-side for
			// consistency with everything else.
			log.Printf("healthz: %v", err)
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(resp)
	}
}
