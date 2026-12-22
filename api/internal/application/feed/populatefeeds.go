// Package feed holds the feed-population use case: run
// domain.EvaluateMatch for every (search profile, listing) pair and
// write the matches. Intended for a batch job (cmd/populate-feeds), not
// any HTTP endpoint — it depends on domain.SearchProfileRepository's
// ListAll, which deliberately bypasses per-user scoping.
package feed

import (
	"context"

	"github.com/google/uuid"

	"github.com/crankyDino/headhunter/api/internal/domain"
)

// searchProfileLister and listingLister are the narrow slices of
// domain.SearchProfileRepository/domain.ListingRepository this handler
// actually needs — keeps the fakes in tests honest about what's used.
type searchProfileLister interface {
	ListAll(ctx context.Context) ([]domain.OwnedSearchProfile, error)
}

type listingLister interface {
	List(ctx context.Context) ([]domain.Listing, error)
}

type settingsLister interface {
	GetOrCreate(ctx context.Context, userID uuid.UUID) (domain.UserSettings, error)
}

type PopulateFeedsCommand struct{}

type PopulateFeedsResponse struct {
	// Written is every (profile, listing) match upserted into user_feed.
	Written int
}

type PopulateFeedsHandler struct {
	Profiles searchProfileLister
	Listings listingLister
	Feed     domain.UserFeedRepository
	// Settings gates on ProcessingPaused — the spec's
	// objection/restriction right (GDPR Art. 21, POPIA s71). A paused
	// user's profiles are never matched or written, without touching
	// their data.
	Settings settingsLister
}

func (h PopulateFeedsHandler) Handle(ctx context.Context, _ PopulateFeedsCommand) (PopulateFeedsResponse, error) {
	profiles, err := h.Profiles.ListAll(ctx)
	if err != nil {
		return PopulateFeedsResponse{}, err
	}
	listings, err := h.Listings.List(ctx)
	if err != nil {
		return PopulateFeedsResponse{}, err
	}

	// Cache pause lookups per run: a user can own several profiles, and
	// there's no reason to ask the repository the same question twice
	// in one batch.
	pausedCache := make(map[uuid.UUID]bool)

	var resp PopulateFeedsResponse
	for _, owned := range profiles {
		paused, cached := pausedCache[owned.UserID]
		if !cached {
			settings, err := h.Settings.GetOrCreate(ctx, owned.UserID)
			if err != nil {
				return resp, err
			}
			paused = settings.ProcessingPaused
			pausedCache[owned.UserID] = paused
		}
		if paused {
			continue
		}

		for _, listing := range listings {
			result := domain.EvaluateMatch(owned.Profile, listing)
			if !result.Matches {
				continue
			}
			_, err := h.Feed.Upsert(ctx, domain.UserFeedEntry{
				UserID:          owned.UserID,
				SearchProfileID: owned.Profile.ID,
				ListingID:       listing.ID,
				SalaryFlagged:   result.SalaryFlagged,
			})
			if err != nil {
				return resp, err
			}
			resp.Written++
		}
	}
	return resp, nil
}
