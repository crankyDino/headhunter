package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/google/uuid"

	appfeed "github.com/crankyDino/headhunter/api/internal/application/feed"
	"github.com/crankyDino/headhunter/api/internal/domain"
	"github.com/crankyDino/headhunter/api/internal/platform/mediator"
)

func updateFeedStatusHandler(m *mediator.Mediator) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID, ok := UserIDFromContext(r.Context())
		if !ok {
			http.Error(w, "missing authenticated user", http.StatusUnauthorized)
			return
		}

		id, err := uuid.Parse(r.PathValue("id"))
		if err != nil {
			http.Error(w, "invalid feed entry id", http.StatusBadRequest)
			return
		}

		var body struct {
			Status domain.FeedStatus `json:"status"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			http.Error(w, "invalid request body", http.StatusBadRequest)
			return
		}
		switch body.Status {
		case domain.FeedStatusNew, domain.FeedStatusTailored, domain.FeedStatusApplied:
		default:
			http.Error(w, "invalid status", http.StatusBadRequest)
			return
		}

		resp, err := mediator.Send[appfeed.UpdateFeedStatusCommand, appfeed.UpdateFeedStatusResponse](r.Context(), m, appfeed.UpdateFeedStatusCommand{
			UserID:      userID,
			FeedEntryID: id,
			Status:      body.Status,
		})
		if err != nil {
			if errors.Is(err, domain.ErrFeedEntryNotFound) {
				http.Error(w, "feed entry not found", http.StatusNotFound)
				return
			}
			// Previously leaked err.Error() straight into the response
			// body (an info-disclosure bug on top of not logging
			// anything server-side) — fixed to match every other
			// handler's fallback-500 path.
			writeInternalError(w, "feed: update status", err)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]domain.UserFeedEntry{"entry": resp.Entry})
	}
}

func getFeedHandler(m *mediator.Mediator) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID, ok := UserIDFromContext(r.Context())
		if !ok {
			http.Error(w, "missing authenticated user", http.StatusUnauthorized)
			return
		}

		id, err := uuid.Parse(r.PathValue("id"))
		if err != nil {
			http.Error(w, "invalid search profile id", http.StatusBadRequest)
			return
		}

		resp, err := mediator.Send[appfeed.GetFeedQuery, appfeed.GetFeedResponse](r.Context(), m, appfeed.GetFeedQuery{
			UserID:          userID,
			SearchProfileID: id,
		})
		if err != nil {
			writeSearchProfileError(w, "feed: get", err)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string][]domain.FeedItem{"items": resp.Items})
	}
}
