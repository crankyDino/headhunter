package domain

import (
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
	ID          uuid.UUID
	Source      string
	ExternalID  string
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
}
