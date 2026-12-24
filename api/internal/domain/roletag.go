package domain

import (
	"context"
	"regexp"
	"strings"
)

// Role is one entry in the shared job-role taxonomy (spec's "Listing
// role tagging" decision) — a job-function label like
// "backend-engineer", not user- or listing-owned data, so no userID
// scoping (see ADR-0003/AGENTS.md rule 3's scope: that rule is about
// user-owned data, which this isn't).
type Role struct {
	ID      string
	Slug    string
	Label   string
	Aliases []string
}

// RoleRepository is the seam infrastructure implements for reading the
// shared taxonomy and recording which roles a listing was tagged with.
type RoleRepository interface {
	ListAll(ctx context.Context) ([]Role, error)
	// TagListing records every slug in roleSlugs against listingID in
	// listing_roles (idempotent — re-tagging an unchanged listing
	// doesn't duplicate rows). Unknown slugs are silently skipped
	// rather than erroring, since TagRoles only ever returns slugs it
	// found in the roles passed to it.
	TagListing(ctx context.Context, listingID string, roleSlugs []string) error
}

// TagRoles is Tier 1 of the spec's three-tier role tagging pipeline:
// deterministic normalized-title + alias matching. It matches a
// listing's title against each role's label and aliases, word-
// boundary-safe (so "QA" doesn't match inside "Aqua"), case-
// insensitive. Tier 2 (pgvector embedding similarity) and Tier 3 (LLM
// fallback for listings tiers 1-2 can't place) are not built yet —
// this covers the common case: titles that directly name the role.
func TagRoles(title string, roles []Role) []string {
	var matched []string
	for _, role := range roles {
		candidates := append([]string{role.Label}, role.Aliases...)
		for _, candidate := range candidates {
			if matchesWordBoundary(title, candidate) {
				matched = append(matched, role.Slug)
				break
			}
		}
	}
	return matched
}

func matchesWordBoundary(text, candidate string) bool {
	if candidate == "" {
		return false
	}
	pattern := `(?i)\b` + regexp.QuoteMeta(strings.TrimSpace(candidate)) + `\b`
	re, err := regexp.Compile(pattern)
	if err != nil {
		return false
	}
	return re.MatchString(text)
}
