package httpapi

import (
	"encoding/json"
	"net/http"

	appaccount "github.com/crankyDino/headhunter/api/internal/application/account"
	"github.com/crankyDino/headhunter/api/internal/platform/mediator"
)

type settingsResponseBody struct {
	ProcessingPaused bool `json:"processing_paused"`
}

func getMySettingsHandler(m *mediator.Mediator) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID, ok := UserIDFromContext(r.Context())
		if !ok {
			http.Error(w, "missing authenticated user", http.StatusUnauthorized)
			return
		}

		resp, err := mediator.Send[appaccount.GetSettingsQuery, appaccount.SettingsResponse](r.Context(), m, appaccount.GetSettingsQuery{UserID: userID})
		if err != nil {
			http.Error(w, "internal error", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(settingsResponseBody{ProcessingPaused: resp.Settings.ProcessingPaused})
	}
}

func patchMySettingsHandler(m *mediator.Mediator) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID, ok := UserIDFromContext(r.Context())
		if !ok {
			http.Error(w, "missing authenticated user", http.StatusUnauthorized)
			return
		}

		var body settingsResponseBody
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			http.Error(w, "invalid request body", http.StatusBadRequest)
			return
		}

		resp, err := mediator.Send[appaccount.UpdateSettingsCommand, appaccount.SettingsResponse](r.Context(), m, appaccount.UpdateSettingsCommand{
			UserID:           userID,
			ProcessingPaused: body.ProcessingPaused,
		})
		if err != nil {
			http.Error(w, "internal error", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(settingsResponseBody{ProcessingPaused: resp.Settings.ProcessingPaused})
	}
}
