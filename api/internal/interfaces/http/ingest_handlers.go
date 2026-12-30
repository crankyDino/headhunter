package httpapi

import (
	"encoding/json"
	"log"
	"net/http"

	appingest "github.com/crankyDino/headhunter/api/internal/application/ingestion"
	appsourceco "github.com/crankyDino/headhunter/api/internal/application/sourcecompany"
	"github.com/crankyDino/headhunter/api/internal/platform/mediator"
)

type companyResultResponse struct {
	Platform    string `json:"platform"`
	CompanySlug string `json:"company_slug"`
	Stored      int    `json:"stored"`
	Flagged     int    `json:"flagged"`
	Error       string `json:"error,omitempty"`
}

// triggerIngestHandler is POST /ingest: the dashboard's "pull now"
// button, and the HTTP-reachable equivalent of `cmd/ingest -all`.
// Same shared-secret auth as /internal/jobs/process — this is a
// system/admin trigger, not a per-user action, and there's no user
// data involved (listings are shared, see domain.Listing's doc
// comment).
func triggerIngestHandler(m *mediator.Mediator) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		resp, err := mediator.Send[appingest.TriggerAllCommand, appingest.TriggerAllResponse](r.Context(), m, appingest.TriggerAllCommand{})
		if err != nil {
			log.Printf("ingest: %v", err)
			http.Error(w, "internal error", http.StatusInternalServerError)
			return
		}

		results := make([]companyResultResponse, 0, len(resp.Results))
		for _, c := range resp.Results {
			results = append(results, companyResultResponse{
				Platform:    c.Platform,
				CompanySlug: c.CompanySlug,
				Stored:      c.Stored,
				Flagged:     c.Flagged,
				Error:       c.Error,
			})
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string][]companyResultResponse{"results": results})
	}
}

type sourceCompanyResponse struct {
	ID          string `json:"id"`
	Platform    string `json:"platform"`
	CompanySlug string `json:"company_slug"`
	Enabled     bool   `json:"enabled"`
}

// listSourceCompaniesHandler is GET /source-companies: the dashboard's
// "what sources are configured" overview (enabled and disabled both —
// see sourcecompany.ListHandler's doc comment). Same shared-secret
// auth as the endpoints above.
func listSourceCompaniesHandler(m *mediator.Mediator) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		resp, err := mediator.Send[appsourceco.ListQuery, appsourceco.ListResponse](r.Context(), m, appsourceco.ListQuery{})
		if err != nil {
			log.Printf("source-companies: %v", err)
			http.Error(w, "internal error", http.StatusInternalServerError)
			return
		}

		companies := make([]sourceCompanyResponse, 0, len(resp.Companies))
		for _, c := range resp.Companies {
			companies = append(companies, sourceCompanyResponse{
				ID:          c.ID.String(),
				Platform:    c.Platform,
				CompanySlug: c.CompanySlug,
				Enabled:     c.Enabled,
			})
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string][]sourceCompanyResponse{"companies": companies})
	}
}
