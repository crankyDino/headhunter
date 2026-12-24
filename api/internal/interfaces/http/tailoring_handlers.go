package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/google/uuid"

	apptailoring "github.com/crankyDino/headhunter/api/internal/application/tailoring"
	"github.com/crankyDino/headhunter/api/internal/domain"
	"github.com/crankyDino/headhunter/api/internal/platform/mediator"
)

func tailorCVHandler(m *mediator.Mediator) http.HandlerFunc {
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

		resp, err := mediator.Send[apptailoring.TailorCVQuery, apptailoring.TailorCVResponse](r.Context(), m, apptailoring.TailorCVQuery{
			UserID: userID, CVID: cvID, ListingID: listingID,
		})
		if err != nil {
			if errors.Is(err, domain.ErrCVNotFound) || errors.Is(err, domain.ErrListingNotFound) {
				http.Error(w, "not found", http.StatusNotFound)
				return
			}
			// Covers both transport failures and a rejected/invented
			// tailoring result (domain.ValidateTailoredCV failing in
			// the CVTailor implementation) — neither must ever look
			// like success to the caller.
			http.Error(w, "internal error", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]domain.CV{"cv": resp.CV})
	}
}
