package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/google/uuid"

	appscoring "github.com/crankyDino/headhunter/api/internal/application/scoring"
	"github.com/crankyDino/headhunter/api/internal/domain"
	"github.com/crankyDino/headhunter/api/internal/platform/mediator"
)

type alignmentScoreResponseBody struct {
	FitScore       int      `json:"fit_score"`
	KeywordGaps    []string `json:"keyword_gaps"`
	SuggestedEdits []string `json:"suggested_edits"`
}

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

		resp, err := mediator.Send[appscoring.ScoreListingQuery, appscoring.ScoreListingResponse](r.Context(), m, appscoring.ScoreListingQuery{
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
		_ = json.NewEncoder(w).Encode(alignmentScoreResponseBody{
			FitScore:       resp.Score.FitScore,
			KeywordGaps:    resp.Score.KeywordGaps,
			SuggestedEdits: resp.Score.SuggestedEdits,
		})
	}
}
