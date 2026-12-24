// Package httpapi is the interfaces layer: HTTP handlers and the router.
// Handlers call the mediator only; they never import application or
// infrastructure concrete types directly (see ADR-0001, ADR-0002).
package httpapi

import (
	"encoding/json"
	"net/http"

	"github.com/crankyDino/headhunter/api/internal/application/ping"
	"github.com/crankyDino/headhunter/api/internal/domain"
	"github.com/crankyDino/headhunter/api/internal/platform/mediator"
)

// NewRouter builds the HTTP router for the API, wired against the given
// mediator and TokenVerifier. This is called once from the composition
// root (cmd/server).
func NewRouter(m *mediator.Mediator, verifier domain.TokenVerifier) http.Handler {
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

	return mux
}

func healthzHandler(m *mediator.Mediator) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		resp, err := mediator.Send[ping.Query, ping.Response](r.Context(), m, ping.Query{})
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(resp)
	}
}
