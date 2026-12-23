package domain

import (
	"context"
	"errors"

	"github.com/google/uuid"
)

// FeedStatus tracks where a feed item is in the (loosely enforced)
// new -> tailored -> applied flow. The agent drives new->tailored;
// the user can manually override to any status at any time (spec
// Round 2 amendment "Status transitions" — the tracker reflects
// reality, it doesn't enforce a workflow on the user).
type FeedStatus string

const (
	FeedStatusNew      FeedStatus = "new"
	FeedStatusTailored FeedStatus = "tailored"
	FeedStatusApplied  FeedStatus = "applied"
)

// ErrFeedEntryNotFound is returned when a feed entry id doesn't exist
// for the given user — including when it exists but belongs to
// another user, so no distinction leaks ownership information.
var ErrFeedEntryNotFound = errors.New("feed entry not found")

// UserFeedEntry is one match between a user's search profile and a
// listing — a row in user_feed. Populated only by the batch feed job
// (never written to directly by a client — see migration 0002's comment
// on user_feed's RLS policies, select-only, and migration 0009 for the
// one user-writable column: status).
type UserFeedEntry struct {
	ID              uuid.UUID
	UserID          uuid.UUID
	SearchProfileID uuid.UUID
	ListingID       uuid.UUID
	SalaryFlagged   bool
	Status          FeedStatus
}

// FeedItem is one listing in a user's feed, with the per-match
// FeedEntryID/SalaryFlagged/Status state attached — what
// GET /search-profiles/{id}/feed returns.
type FeedItem struct {
	FeedEntryID   uuid.UUID
	Listing       Listing
	SalaryFlagged bool
	Status        FeedStatus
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
	// UpdateStatus sets a feed entry's status, scoped by userID so a
	// user can never touch another user's entry. Returns
	// ErrFeedEntryNotFound if the (feedEntryID, userID) pair doesn't
	// match any row.
	UpdateStatus(ctx context.Context, userID, feedEntryID uuid.UUID, status FeedStatus) (UserFeedEntry, error)
}
