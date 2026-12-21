package domain

import "context"

// Source is the seam every ingestion adapter implements — one per ATS
// platform (Greenhouse, Lever, Ashby, Workable, ...), not one per
// company, so each adapter covers every company on that platform for
// free (see the spec's architecture consequence). Workers depend only on
// this interface, never a concrete HTTP client.
type Source interface {
	// FetchListings returns every open listing for the given company
	// slug on this platform, already mapped into domain.Listing. It does
	// not filter, dedupe or run the integrity gate — callers do that
	// afterward (GuardListing, JobKey), so every adapter's output goes
	// through the same pipeline regardless of platform.
	FetchListings(ctx context.Context, companySlug string) ([]Listing, error)
}
