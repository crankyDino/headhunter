package httpapi

import (
	"encoding/json"
	"net/http"

	appaccount "github.com/crankyDino/headhunter/api/internal/application/account"
	"github.com/crankyDino/headhunter/api/internal/domain"
	"github.com/crankyDino/headhunter/api/internal/platform/mediator"
)

type consentResponseBody struct {
	Type    string `json:"type"`
	Granted bool   `json:"granted"`
}

func grantConsentHandler(m *mediator.Mediator) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID, ok := UserIDFromContext(r.Context())
		if !ok {
			http.Error(w, "missing authenticated user", http.StatusUnauthorized)
			return
		}

		consentType := domain.ConsentType(r.PathValue("type"))
		resp, err := mediator.Send[appaccount.GrantConsentCommand, appaccount.ConsentResponse](r.Context(), m, appaccount.GrantConsentCommand{
			UserID: userID,
			Type:   consentType,
		})
		if err != nil {
			http.Error(w, "internal error", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(consentResponseBody{Type: string(resp.Consent.Type), Granted: resp.Consent.Granted})
	}
}

func revokeConsentHandler(m *mediator.Mediator) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID, ok := UserIDFromContext(r.Context())
		if !ok {
			http.Error(w, "missing authenticated user", http.StatusUnauthorized)
			return
		}

		consentType := domain.ConsentType(r.PathValue("type"))
		resp, err := mediator.Send[appaccount.RevokeConsentCommand, appaccount.ConsentResponse](r.Context(), m, appaccount.RevokeConsentCommand{
			UserID: userID,
			Type:   consentType,
		})
		if err != nil {
			http.Error(w, "internal error", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(consentResponseBody{Type: string(resp.Consent.Type), Granted: resp.Consent.Granted})
	}
}
