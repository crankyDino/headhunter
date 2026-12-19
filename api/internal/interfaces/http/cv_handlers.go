package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/google/uuid"

	appcv "github.com/crankyDino/headhunter/api/internal/application/cv"
	"github.com/crankyDino/headhunter/api/internal/domain"
	"github.com/crankyDino/headhunter/api/internal/platform/mediator"
)

// createCVRequest is the wire shape for POST /cvs. Only Label is accepted
// from the client for now — the rest of domain.CV (contact, experience,
// etc.) lands with the fuller CV-upload flow; this proves the vertical
// slice end to end.
type createCVRequest struct {
	Label string `json:"label"`
}

func createCVHandler(m *mediator.Mediator) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID, ok := UserIDFromContext(r.Context())
		if !ok {
			http.Error(w, "missing authenticated user", http.StatusUnauthorized)
			return
		}

		var req createCVRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "invalid request body", http.StatusBadRequest)
			return
		}

		resp, err := mediator.Send[appcv.CreateCommand, appcv.CreateResponse](r.Context(), m, appcv.CreateCommand{
			UserID: userID,
			CV:     domain.CV{Label: req.Label},
		})
		if err != nil {
			writeCVError(w, err)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(map[string]domain.CV{"cv": resp.CV})
	}
}

func listCVsHandler(m *mediator.Mediator) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID, ok := UserIDFromContext(r.Context())
		if !ok {
			http.Error(w, "missing authenticated user", http.StatusUnauthorized)
			return
		}

		resp, err := mediator.Send[appcv.ListQuery, appcv.ListResponse](r.Context(), m, appcv.ListQuery{UserID: userID})
		if err != nil {
			writeCVError(w, err)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string][]domain.CV{"cvs": resp.CVs})
	}
}

func getCVHandler(m *mediator.Mediator) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID, ok := UserIDFromContext(r.Context())
		if !ok {
			http.Error(w, "missing authenticated user", http.StatusUnauthorized)
			return
		}

		id, err := uuid.Parse(r.PathValue("id"))
		if err != nil {
			http.Error(w, "invalid cv id", http.StatusBadRequest)
			return
		}

		resp, err := mediator.Send[appcv.GetQuery, appcv.GetResponse](r.Context(), m, appcv.GetQuery{UserID: userID, ID: id})
		if err != nil {
			writeCVError(w, err)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]domain.CV{"cv": resp.CV})
	}
}

// writeCVError maps domain sentinel errors to the HTTP status a client
// should see. ErrCVNotFound always becomes 404, whether the CV genuinely
// doesn't exist or belongs to another user — the response must never
// distinguish those two cases (see AGENTS.md rule 3).
func writeCVError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, domain.ErrCVNotFound):
		http.Error(w, "cv not found", http.StatusNotFound)
	case errors.Is(err, domain.ErrCVLimitReached), errors.Is(err, domain.ErrMultipleMasterCVs):
		http.Error(w, err.Error(), http.StatusConflict)
	default:
		http.Error(w, "internal error", http.StatusInternalServerError)
	}
}
