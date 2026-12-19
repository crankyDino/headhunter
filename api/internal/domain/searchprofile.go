package domain

import "github.com/google/uuid"

// SearchProfile is one of a user's named feeds — see the spec's
// per-profile-feed decision (multiple feeds per user, listings tagged by
// role taxonomy). Every user-owned field is scoped by UserID; the
// repository that persists these must take UserID explicitly like
// CVRepository (ADR-0003/AGENTS.md rule 3).
type SearchProfile struct {
	ID     uuid.UUID
	UserID uuid.UUID
	Name   string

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
