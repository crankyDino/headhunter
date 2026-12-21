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

// IngestCompanyHandler is the mediator use case for ticket 08: fetch one
// company's listings from a Source, guard, dedupe-key, persist.
type IngestCompanyHandler struct {
	Source domain.Source
	Repo   domain.ListingRepository
}

func (h IngestCompanyHandler) Handle(ctx context.Context, cmd IngestCompanyCommand) (IngestCompanyResponse, error) {
	listings, err := h.Source.FetchListings(ctx, cmd.CompanySlug)
	if err != nil {
		return IngestCompanyResponse{}, fmt.Errorf("ingestion: fetch listings for %q: %w", cmd.CompanySlug, err)
	}

	var resp IngestCompanyResponse
	for _, listing := range listings {
		titleGuard := domain.GuardListing(listing.Title)
		descGuard := domain.GuardListing(listing.Description)

		listing.Title = titleGuard.CleanText
		listing.Description = descGuard.CleanText
		listing.IntegrityFlags = append(append([]string{}, titleGuard.Flags...), descGuard.Flags...)
		listing.JobKey = domain.JobKey(listing.Company, listing.Title)

		if _, err := h.Repo.Upsert(ctx, listing); err != nil {
			return resp, fmt.Errorf("ingestion: store listing %q/%q: %w", listing.Source, listing.ExternalID, err)
		}

		resp.Stored++
		if len(listing.IntegrityFlags) > 0 {
			resp.Flagged++
		}
	}
	return resp, nil
}
