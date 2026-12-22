package domain

import (
	"context"
	"errors"

	"github.com/google/uuid"
)

// ErrSearchProfileNotFound is returned when no search profile matches the
// given id AND userID together — see the CV repository's identical
// pattern for why this must be the one error whether the profile doesn't
// exist or belongs to another user.
var ErrSearchProfileNotFound = errors.New("domain: search profile not found")

// SearchProfile is one of a user's named feeds — see the spec's
// per-profile-feed decision (multiple feeds per user, listings tagged by
// role taxonomy). Every user-owned field is scoped by UserID; the
// repository that persists these must take UserID explicitly like
// CVRepository (ADR-0003/AGENTS.md rule 3).
type SearchProfile struct {
	ID   uuid.UUID
	Name string

	// RoleSlugs: empty means "any role". Non-empty means the listing must
	// be tagged with at least one of these roles.
	RoleSlugs []string
	// Location: empty means "any location". Non-empty is matched against
	// Listing.Location case-insensitively, as a substring (so "cape town"
	// matches "Cape Town, South Africa").
	Location string
	// RemoteTypes: empty means "any". Non-empty means the listing's
	// RemoteType must be one of these.
	RemoteTypes []RemoteType
	// MinSalary: nil means no salary filter. See EvaluateMatch's
	// "flag it, don't exclude" rule for listings with no stated salary.
	MinSalary *int
	// Keywords: empty means no keyword requirement. Non-empty means the
	// listing's title or description must contain at least one, matched
	// case-insensitively.
	Keywords []string
	// Exclusions: a listing whose title or description contains any of
	// these (case-insensitive) never matches, regardless of every other
	// field.
	Exclusions []string
}

// SearchProfileRepository is the seam infrastructure implements — same
// shape as CVRepository, every method takes userID explicitly (ADR-0003,
// AGENTS.md rule 3).
type SearchProfileRepository interface {
	Create(ctx context.Context, userID uuid.UUID, p SearchProfile) (SearchProfile, error)
	Get(ctx context.Context, userID, id uuid.UUID) (SearchProfile, error)
	List(ctx context.Context, userID uuid.UUID) ([]SearchProfile, error)
	Update(ctx context.Context, userID, id uuid.UUID, p SearchProfile) (SearchProfile, error)
	Delete(ctx context.Context, userID, id uuid.UUID) error
	// ListAll returns every search profile for every user, each paired
	// with its owning UserID. This deliberately bypasses the per-user
	// scoping every other method enforces — it exists only for the
	// batch feed-population job (cmd/populate-feeds), never for any
	// HTTP endpoint, and must never be wired behind RequireAuth.
	ListAll(ctx context.Context) ([]OwnedSearchProfile, error)
}

// OwnedSearchProfile pairs a SearchProfile with the UserID it belongs
// to — needed only by ListAll, since SearchProfile itself deliberately
// doesn't carry UserID (every other method takes it as an explicit
// parameter instead, per ADR-0003/AGENTS.md rule 3).
type OwnedSearchProfile struct {
	UserID  uuid.UUID
	Profile SearchProfile
}
