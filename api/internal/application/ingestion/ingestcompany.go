// Package ingestion holds the ingestion use case: fetch via a
// domain.Source, run every listing through the integrity gate, compute
// its canonical job key, and persist.
package ingestion

import (
	"context"
	"fmt"

	"github.com/crankyDino/headhunter/api/internal/domain"
)

type IngestCompanyCommand struct {
	CompanySlug string
}

type IngestCompanyResponse struct {
	// Stored is every listing successfully upserted, flagged or not — the
	// integrity gate flags, it never silently drops (see the spec's
	// "Listing integrity gate" decision).
	Stored int
	// Flagged is how many of Stored carried at least one integrity flag.
	Flagged int
}

// roleTagger is the narrow slice of domain.RoleRepository this handler
// needs — see populatefeeds.go's interfaces for the same pattern.
type roleTagger interface {
	ListAll(ctx context.Context) ([]domain.Role, error)
	TagListing(ctx context.Context, listingID string, roleSlugs []string) error
}

// IngestCompanyHandler is the mediator use case for ticket 08: fetch one
// company's listings from a Source, guard, dedupe-key, persist, and
// (Tier 1) tag by role.
type IngestCompanyHandler struct {
	Source domain.Source
	Repo   domain.ListingRepository
	// Roles is optional — nil means skip tagging (e.g. a caller that
	// doesn't care about it, or hasn't been updated yet).
	Roles roleTagger
}

func (h IngestCompanyHandler) Handle(ctx context.Context, cmd IngestCompanyCommand) (IngestCompanyResponse, error) {
	listings, err := h.Source.FetchListings(ctx, cmd.CompanySlug)
	if err != nil {
		return IngestCompanyResponse{}, fmt.Errorf("ingestion: fetch listings for %q: %w", cmd.CompanySlug, err)
	}

	var roles []domain.Role
	if h.Roles != nil {
		roles, err = h.Roles.ListAll(ctx)
		if err != nil {
			return IngestCompanyResponse{}, fmt.Errorf("ingestion: list roles: %w", err)
		}
	}

	var resp IngestCompanyResponse
	for _, listing := range listings {
		titleGuard := domain.GuardListing(listing.Title)
		descGuard := domain.GuardListing(listing.Description)

		listing.Title = titleGuard.CleanText
		listing.Description = descGuard.CleanText
		listing.IntegrityFlags = append(append([]string{}, titleGuard.Flags...), descGuard.Flags...)
		listing.JobKey = domain.JobKey(listing.Company, listing.Title)

		stored, err := h.Repo.Upsert(ctx, listing)
		if err != nil {
			return resp, fmt.Errorf("ingestion: store listing %q/%q: %w", listing.Source, listing.ExternalID, err)
		}

		if h.Roles != nil {
			slugs := domain.TagRoles(stored.Title, roles)
			if len(slugs) > 0 {
				if err := h.Roles.TagListing(ctx, stored.ID.String(), slugs); err != nil {
					return resp, fmt.Errorf("ingestion: tag listing %q/%q: %w", listing.Source, listing.ExternalID, err)
				}
			}
		}

		resp.Stored++
		if len(listing.IntegrityFlags) > 0 {
			resp.Flagged++
		}
	}
	return resp, nil
}
