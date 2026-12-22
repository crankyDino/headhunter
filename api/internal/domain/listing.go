package domain

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
)

// RemoteType is a DB-managed enum (see supabase/migrations) mirrored here
// as typed constants — see the spec's remote/hybrid matching decision.
type RemoteType string

const (
	RemoteTypeRemote  RemoteType = "remote"
	RemoteTypeHybrid  RemoteType = "hybrid"
	RemoteTypeOnsite  RemoteType = "onsite"
	RemoteTypeUnknown RemoteType = "unknown"
)

// Listing is a scraped/ingested job post. Listings are shared data (one
// row regardless of how many users' feeds it ends up in) — see the
// spec's "shared vs user data" scope decision. Never exposed to direct
// client reads; always mediated by the Go API's feed filter.
type Listing struct {
	ID         uuid.UUID
	Source     string
	ExternalID string
	// JobKey is the canonical dedup key (see JobKey()) — computed by the
	// ingestion use case, not the adapter, since it depends on Company
	// and Title after the integrity gate has cleaned them.
	JobKey      string
	Title       string
	Company     string
	Location    string
	RemoteType  RemoteType
	Description string
	// SalaryMin/SalaryMax are nil when the posting doesn't state a salary.
	// A profile with a minimum salary filter does not exclude these —
	// see EvaluateMatch's "flag it" decision.
	SalaryMin   *int
	SalaryMax   *int
	ClosingDate *time.Time
	PostedAt    time.Time
	URL         string
	RoleSlugs   []string
	// IntegrityFlags holds whatever GuardListing raised while cleaning
	// Title/Description — surfaced to the user, never used to silently
	// drop a listing (see the spec's "Listing integrity gate" decision).
	IntegrityFlags []string
}

// ListingRepository is the seam infrastructure implements for storing
// shared listings. Upsert is idempotent per (Source, ExternalID) — calling
// it again for the same source listing updates the existing row instead
// of creating a duplicate. Cross-source dedup via JobKey (the same job
// seen through two different ATS adapters) is a documented follow-up,
// not implemented here: with only one adapter (Greenhouse) live so far,
// that path is untestable against anything real.
type ListingRepository interface {
	Upsert(ctx context.Context, listing Listing) (Listing, error)
	// List returns every shared listing — used by batch/admin jobs (feed
	// population) that need to scan all of them, not by any per-user
	// HTTP endpoint. Listings are shared data with no RLS (see
	// migration 0002's comment), so this isn't a scoping bypass the way
	// SearchProfileRepository.ListAll is.
	List(ctx context.Context) ([]Listing, error)
	// Get fetches one shared listing by id — no userID parameter, unlike
	// every per-user repository, because listings have no owner (see
	// List's comment on shared data / no RLS). Used by alignment
	// scoring, which needs one specific listing's details server-side.
	Get(ctx context.Context, id uuid.UUID) (Listing, error)
}

var ErrListingNotFound = errors.New("domain: listing not found")
