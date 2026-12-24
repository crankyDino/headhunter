package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/google/uuid"

	appjobs "github.com/crankyDino/headhunter/api/internal/application/jobs"
	"github.com/crankyDino/headhunter/api/internal/domain"
	"github.com/crankyDino/headhunter/api/internal/platform/mediator"
)

type enqueueJobResponseBody struct {
	JobID string `json:"job_id"`
}

// scoreListingHandler no longer scores inline — it enqueues a job and
// returns immediately (202), so the UI never blocks on a live LLM
// call. cmd/worker does the actual scoring; the client polls
// GET /jobs/{id} for the result.
func scoreListingHandler(m *mediator.Mediator) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID, ok := UserIDFromContext(r.Context())
		if !ok {
			http.Error(w, "missing authenticated user", http.StatusUnauthorized)
			return
		}

		cvID, err := uuid.Parse(r.PathValue("cv_id"))
		if err != nil {
			http.Error(w, "invalid cv id", http.StatusBadRequest)
			return
		}
		listingID, err := uuid.Parse(r.PathValue("listing_id"))
		if err != nil {
			http.Error(w, "invalid listing id", http.StatusBadRequest)
			return
		}

		resp, err := mediator.Send[appjobs.EnqueueScoreJobCommand, appjobs.EnqueueJobResponse](r.Context(), m, appjobs.EnqueueScoreJobCommand{
			UserID: userID, CVID: cvID, ListingID: listingID,
		})
		if err != nil {
			if errors.Is(err, domain.ErrCVNotFound) || errors.Is(err, domain.ErrListingNotFound) {
				http.Error(w, "not found", http.StatusNotFound)
				return
			}
			http.Error(w, "internal error", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusAccepted)
		_ = json.NewEncoder(w).Encode(enqueueJobResponseBody{JobID: resp.Job.ID.String()})
	}
}
