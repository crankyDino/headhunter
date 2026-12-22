// Package feed holds the feed-population use case: run
// domain.EvaluateMatch for every (search profile, listing) pair and
// write the matches. Intended for a batch job (cmd/populate-feeds), not
// any HTTP endpoint — it depends on domain.SearchProfileRepository's
// ListAll, which deliberately bypasses per-user scoping.
package feed

import (
	"context"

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

type PopulateFeedsCommand struct{}

type PopulateFeedsResponse struct {
	// Written is every (profile, listing) match upserted into user_feed.
	Written int
}

type PopulateFeedsHandler struct {
	Profiles searchProfileLister
	Listings listingLister
	Feed     domain.UserFeedRepository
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

	var resp PopulateFeedsResponse
	for _, owned := range profiles {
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
