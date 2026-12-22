package httpapi

import (
	"encoding/json"
	"net/http"

	appaccount "github.com/crankyDino/headhunter/api/internal/application/account"
	"github.com/crankyDino/headhunter/api/internal/domain"
	"github.com/crankyDino/headhunter/api/internal/platform/mediator"
)

// exportDataResponseBody mirrors ExportDataResponse with JSON tags —
// GDPR Art. 15/20, POPIA s23's access/export right (see the spec's
// data subject rights section).
type exportDataResponseBody struct {
	CVs            []domain.CV            `json:"cvs"`
	SearchProfiles []domain.SearchProfile `json:"search_profiles"`
}

func deleteMyAccountHandler(m *mediator.Mediator) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID, ok := UserIDFromContext(r.Context())
		if !ok {
			http.Error(w, "missing authenticated user", http.StatusUnauthorized)
			return
		}

		_, err := mediator.Send[appaccount.DeleteAccountCommand, appaccount.DeleteAccountResponse](r.Context(), m, appaccount.DeleteAccountCommand{UserID: userID})
		if err != nil {
			http.Error(w, "internal error", http.StatusInternalServerError)
			return
		}

		w.WriteHeader(http.StatusNoContent)
	}
}

func exportMyDataHandler(m *mediator.Mediator) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID, ok := UserIDFromContext(r.Context())
		if !ok {
			http.Error(w, "missing authenticated user", http.StatusUnauthorized)
			return
		}

		resp, err := mediator.Send[appaccount.ExportDataQuery, appaccount.ExportDataResponse](r.Context(), m, appaccount.ExportDataQuery{UserID: userID})
		if err != nil {
			http.Error(w, "internal error", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(exportDataResponseBody{CVs: resp.CVs, SearchProfiles: resp.SearchProfiles})
	}
}
