package httpapi

import (
	"encoding/json"
	"log"
	"net/http"

	appdigest "github.com/crankyDino/headhunter/api/internal/application/digest"
	"github.com/crankyDino/headhunter/api/internal/platform/mediator"
)

type digestSummaryResponse struct {
	UserID         string `json:"user_id"`
	Relevant       int    `json:"relevant"`
	AboveThreshold int    `json:"above_threshold"`
	ClosingSoon    int    `json:"closing_soon"`
}

// listDigestEligibleUsersHandler is GET /internal/digest/users (Slice
// 11 scaffold, see application/digest's package doc). Not called by
// n8n yet — the morning-email workflow itself isn't built — but the
// route, auth and response shape exist now so that work slots in
// without another round of wiring.
func listDigestEligibleUsersHandler(m *mediator.Mediator) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		resp, err := mediator.Send[appdigest.ListEligibleUsersQuery, appdigest.ListEligibleUsersResponse](r.Context(), m, appdigest.ListEligibleUsersQuery{})
		if err != nil {
			log.Printf("internal/digest/users: %v", err)
			http.Error(w, "internal error", http.StatusInternalServerError)
			return
		}

		body := make([]digestSummaryResponse, 0, len(resp.Summaries))
		for _, s := range resp.Summaries {
			body = append(body, digestSummaryResponse{
				UserID:         s.UserID.String(),
				Relevant:       s.Relevant,
				AboveThreshold: s.AboveThreshold,
				ClosingSoon:    s.ClosingSoon,
			})
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string][]digestSummaryResponse{"users": body})
	}
}
