package db

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/crankyDino/headhunter/api/internal/domain"
	"github.com/crankyDino/headhunter/api/internal/infrastructure/db/sqlcgen"
)

// ListingRepository is the Postgres implementation of
// domain.ListingRepository.
type ListingRepository struct {
	q *sqlcgen.Queries
}

// NewListingRepository wraps pool in a domain.ListingRepository
// implementation.
func NewListingRepository(pool *pgxpool.Pool) *ListingRepository {
	return &ListingRepository{q: sqlcgen.New(pool)}
}

var _ domain.ListingRepository = (*ListingRepository)(nil)

func (r *ListingRepository) Upsert(ctx context.Context, listing domain.Listing) (domain.Listing, error) {
	// A nil slice sends NULL, not the column's '{}' default, and
	// integrity_flags is not-null — always send a real (possibly empty)
	// slice.
	integrityFlags := listing.IntegrityFlags
	if integrityFlags == nil {
		integrityFlags = []string{}
	}

	// domain.RemoteType's zero value is "" (unset), which isn't a valid
	// remote_type enum value — default to Unknown rather than let every
	// caller remember to set it explicitly.
	remoteType := listing.RemoteType
	if remoteType == "" {
		remoteType = domain.RemoteTypeUnknown
	}

	row, err := r.q.UpsertListingBySourceAndExternalID(ctx, sqlcgen.UpsertListingBySourceAndExternalIDParams{
		Source:         listing.Source,
		ExternalID:     listing.ExternalID,
		JobKey:         listing.JobKey,
		Title:          listing.Title,
		Company:        listing.Company,
		Location:       listing.Location,
		RemoteType:     sqlcgen.RemoteType(remoteType),
		Description:    listing.Description,
		SalaryMin:      toPgInt4(listing.SalaryMin),
		SalaryMax:      toPgInt4(listing.SalaryMax),
		ClosingDate:    toPgDate(listing.ClosingDate),
		PostedAt:       toPgTimestamptz(listing.PostedAt),
		Url:            listing.URL,
		IntegrityFlags: integrityFlags,
	})
	if err != nil {
		return domain.Listing{}, fmt.Errorf("db: upsert listing: %w", err)
	}
	// Upsert itself never carries role_slugs (tagging is a separate
	// step — RoleRepository.TagListing, run after Upsert by the
	// ingestion handler), so this always returns an empty RoleSlugs;
	// callers that need the tagged slugs call Get afterward.
	return rowToListing(listingFields{
		ID: row.ID, Source: row.Source, ExternalID: row.ExternalID, JobKey: row.JobKey,
		Title: row.Title, Company: row.Company, Location: row.Location, RemoteType: row.RemoteType,
		Description: row.Description, SalaryMin: row.SalaryMin, SalaryMax: row.SalaryMax,
		ClosingDate: row.ClosingDate, PostedAt: row.PostedAt, Url: row.Url,
		IntegrityFlags: row.IntegrityFlags,
	})
}

func (r *ListingRepository) List(ctx context.Context) ([]domain.Listing, error) {
	rows, err := r.q.ListAllListings(ctx)
	if err != nil {
		return nil, fmt.Errorf("db: list all listings: %w", err)
	}
	listings := make([]domain.Listing, 0, len(rows))
	for _, row := range rows {
		l, err := rowToListing(listingFields{
			ID: row.ID, Source: row.Source, ExternalID: row.ExternalID, JobKey: row.JobKey,
			Title: row.Title, Company: row.Company, Location: row.Location, RemoteType: row.RemoteType,
			Description: row.Description, SalaryMin: row.SalaryMin, SalaryMax: row.SalaryMax,
			ClosingDate: row.ClosingDate, PostedAt: row.PostedAt, Url: row.Url,
			IntegrityFlags: row.IntegrityFlags, RoleSlugs: row.RoleSlugs,
		})
		if err != nil {
			return nil, err
		}
		listings = append(listings, l)
	}
	return listings, nil
}

func (r *ListingRepository) Get(ctx context.Context, id uuid.UUID) (domain.Listing, error) {
	row, err := r.q.GetListing(ctx, toPgUUID(id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Listing{}, domain.ErrListingNotFound
		}
		return domain.Listing{}, fmt.Errorf("db: get listing: %w", err)
	}
	return rowToListing(listingFields{
		ID: row.ID, Source: row.Source, ExternalID: row.ExternalID, JobKey: row.JobKey,
		Title: row.Title, Company: row.Company, Location: row.Location, RemoteType: row.RemoteType,
		Description: row.Description, SalaryMin: row.SalaryMin, SalaryMax: row.SalaryMax,
		ClosingDate: row.ClosingDate, PostedAt: row.PostedAt, Url: row.Url,
		IntegrityFlags: row.IntegrityFlags, RoleSlugs: row.RoleSlugs,
	})
}

// listingFields is the common shape shared by sqlcgen.Listing and the
// role-slugs-augmented row types (ListAllListingsRow/GetListingRow) —
// lets rowToListing stay a single function instead of being
// duplicated per generated row type.
type listingFields struct {
	ID             pgtype.UUID
	Source         string
	ExternalID     string
	JobKey         string
	Title          string
	Company        string
	Location       string
	RemoteType     sqlcgen.RemoteType
	Description    string
	SalaryMin      pgtype.Int4
	SalaryMax      pgtype.Int4
	ClosingDate    pgtype.Date
	PostedAt       pgtype.Timestamptz
	Url            string
	IntegrityFlags []string
	RoleSlugs      []string
}

func rowToListing(row listingFields) (domain.Listing, error) {
	id, err := fromPgUUID(row.ID)
	if err != nil {
		return domain.Listing{}, err
	}
	return domain.Listing{
		ID:             id,
		Source:         row.Source,
		ExternalID:     row.ExternalID,
		JobKey:         row.JobKey,
		Title:          row.Title,
		Company:        row.Company,
		Location:       row.Location,
		RemoteType:     domain.RemoteType(row.RemoteType),
		Description:    row.Description,
		SalaryMin:      fromPgInt4(row.SalaryMin),
		SalaryMax:      fromPgInt4(row.SalaryMax),
		ClosingDate:    fromPgDate(row.ClosingDate),
		PostedAt:       fromPgTimestamptz(row.PostedAt),
		URL:            row.Url,
		IntegrityFlags: row.IntegrityFlags,
		RoleSlugs:      row.RoleSlugs,
	}, nil
}

func toPgDate(t *time.Time) pgtype.Date {
	if t == nil {
		return pgtype.Date{}
	}
	return pgtype.Date{Time: *t, Valid: true}
}

func fromPgDate(d pgtype.Date) *time.Time {
	if !d.Valid {
		return nil
	}
	t := d.Time
	return &t
}

func toPgTimestamptz(t time.Time) pgtype.Timestamptz {
	if t.IsZero() {
		return pgtype.Timestamptz{}
	}
	return pgtype.Timestamptz{Time: t, Valid: true}
}

func fromPgTimestamptz(t pgtype.Timestamptz) time.Time {
	if !t.Valid {
		return time.Time{}
	}
	return t.Time
}
