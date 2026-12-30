package domain

import (
	"context"

	"github.com/google/uuid"
)

// SourceCompany is one configured (platform, company slug) pair to
// ingest — e.g. ("greenhouse", "gitlab"). Shared config, not user-owned:
// single-admin for v1 (see spec), no RLS needed.
type SourceCompany struct {
	ID          uuid.UUID
	Platform    string
	CompanySlug string
	Enabled     bool
}

// SourceCompanyRepository is the seam infrastructure implements for
// managing the configured ingestion list.
type SourceCompanyRepository interface {
	Add(ctx context.Context, platform, companySlug string) (SourceCompany, error)
	ListEnabled(ctx context.Context) ([]SourceCompany, error)
	// List returns every configured company, enabled or not — for an
	// overview of what's configured, as opposed to ListEnabled (what
	// actually gets ingested).
	List(ctx context.Context) ([]SourceCompany, error)
}
