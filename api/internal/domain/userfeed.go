package domain

import (
	"context"

	"github.com/google/uuid"
)

// UserFeedEntry is one match between a user's search profile and a
// listing — a row in user_feed. Populated only by the batch feed job
// (never written to directly by a client — see migration 0002's comment
// on user_feed's RLS policies, select-only).
type UserFeedEntry struct {
	ID              uuid.UUID
	UserID          uuid.UUID
	SearchProfileID uuid.UUID
	ListingID       uuid.UUID
	SalaryFlagged   bool
}

// FeedItem is one listing in a user's feed, with the per-match
// SalaryFlagged state attached — what GET /search-profiles/{id}/feed
// returns.
type FeedItem struct {
	Listing       Listing
	SalaryFlagged bool
}

// UserFeedRepository is the seam infrastructure implements for writing
// and reading feed entries. Upsert is idempotent per (SearchProfileID,
// ListingID) — re-running the batch job for an unchanged match doesn't
// duplicate it. ListForProfile takes userID explicitly like every other
// repository (ADR-0003/AGENTS.md rule 3), even though a profile's
// ownership is also checked upstream before this is ever called.
type UserFeedRepository interface {
	Upsert(ctx context.Context, entry UserFeedEntry) (UserFeedEntry, error)
	ListForProfile(ctx context.Context, userID, searchProfileID uuid.UUID) ([]FeedItem, error)
}
