package db

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/crankyDino/headhunter/api/internal/domain"
	"github.com/crankyDino/headhunter/api/internal/infrastructure/db/sqlcgen"
)

// SearchProfileRepository is the Postgres implementation of
// domain.SearchProfileRepository, backed by sqlc-generated queries — same
// shape as CVRepository.
type SearchProfileRepository struct {
	q *sqlcgen.Queries
}

// NewSearchProfileRepository wraps pool in a domain.SearchProfileRepository
// implementation.
func NewSearchProfileRepository(pool *pgxpool.Pool) *SearchProfileRepository {
	return &SearchProfileRepository{q: sqlcgen.New(pool)}
}

var _ domain.SearchProfileRepository = (*SearchProfileRepository)(nil)

func (r *SearchProfileRepository) Create(ctx context.Context, userID uuid.UUID, p domain.SearchProfile) (domain.SearchProfile, error) {
	row, err := r.q.CreateSearchProfile(ctx, sqlcgen.CreateSearchProfileParams{
		UserID:      toPgUUID(userID),
		Name:        p.Name,
		RoleSlugs:   nonNilStrings(p.RoleSlugs),
		Location:    p.Location,
		RemoteTypes: toSqlcRemoteTypes(p.RemoteTypes),
		MinSalary:   toPgInt4(p.MinSalary),
		Keywords:    nonNilStrings(p.Keywords),
		Exclusions:  nonNilStrings(p.Exclusions),
	})
	if err != nil {
		return domain.SearchProfile{}, fmt.Errorf("db: create search profile: %w", err)
	}
	return rowToSearchProfile(row)
}

func (r *SearchProfileRepository) Get(ctx context.Context, userID, id uuid.UUID) (domain.SearchProfile, error) {
	row, err := r.q.GetSearchProfileByID(ctx, sqlcgen.GetSearchProfileByIDParams{ID: toPgUUID(id), UserID: toPgUUID(userID)})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.SearchProfile{}, domain.ErrSearchProfileNotFound
		}
		return domain.SearchProfile{}, fmt.Errorf("db: get search profile: %w", err)
	}
	return rowToSearchProfile(row)
}

func (r *SearchProfileRepository) List(ctx context.Context, userID uuid.UUID) ([]domain.SearchProfile, error) {
	rows, err := r.q.ListSearchProfilesForUser(ctx, toPgUUID(userID))
	if err != nil {
		return nil, fmt.Errorf("db: list search profiles: %w", err)
	}
	profiles := make([]domain.SearchProfile, 0, len(rows))
	for _, row := range rows {
		p, err := rowToSearchProfile(row)
		if err != nil {
			return nil, err
		}
		profiles = append(profiles, p)
	}
	return profiles, nil
}

func (r *SearchProfileRepository) Update(ctx context.Context, userID, id uuid.UUID, p domain.SearchProfile) (domain.SearchProfile, error) {
	row, err := r.q.UpdateSearchProfile(ctx, sqlcgen.UpdateSearchProfileParams{
		ID:          toPgUUID(id),
		UserID:      toPgUUID(userID),
		Name:        p.Name,
		RoleSlugs:   nonNilStrings(p.RoleSlugs),
		Location:    p.Location,
		RemoteTypes: toSqlcRemoteTypes(p.RemoteTypes),
		MinSalary:   toPgInt4(p.MinSalary),
		Keywords:    nonNilStrings(p.Keywords),
		Exclusions:  nonNilStrings(p.Exclusions),
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.SearchProfile{}, domain.ErrSearchProfileNotFound
		}
		return domain.SearchProfile{}, fmt.Errorf("db: update search profile: %w", err)
	}
	return rowToSearchProfile(row)
}

func (r *SearchProfileRepository) Delete(ctx context.Context, userID, id uuid.UUID) error {
	affected, err := r.q.DeleteSearchProfile(ctx, sqlcgen.DeleteSearchProfileParams{ID: toPgUUID(id), UserID: toPgUUID(userID)})
	if err != nil {
		return fmt.Errorf("db: delete search profile: %w", err)
	}
	if affected == 0 {
		return domain.ErrSearchProfileNotFound
	}
	return nil
}

func (r *SearchProfileRepository) ListAll(ctx context.Context) ([]domain.OwnedSearchProfile, error) {
	rows, err := r.q.ListAllSearchProfiles(ctx)
	if err != nil {
		return nil, fmt.Errorf("db: list all search profiles: %w", err)
	}
	owned := make([]domain.OwnedSearchProfile, 0, len(rows))
	for _, row := range rows {
		p, err := rowToSearchProfile(row)
		if err != nil {
			return nil, err
		}
		userID, err := fromPgUUID(row.UserID)
		if err != nil {
			return nil, err
		}
		owned = append(owned, domain.OwnedSearchProfile{UserID: userID, Profile: p})
	}
	return owned, nil
}

func rowToSearchProfile(row sqlcgen.SearchProfile) (domain.SearchProfile, error) {
	id, err := fromPgUUID(row.ID)
	if err != nil {
		return domain.SearchProfile{}, err
	}
	return domain.SearchProfile{
		ID:          id,
		Name:        row.Name,
		RoleSlugs:   row.RoleSlugs,
		Location:    row.Location,
		RemoteTypes: fromSqlcRemoteTypes(row.RemoteTypes),
		MinSalary:   fromPgInt4(row.MinSalary),
		Keywords:    row.Keywords,
		Exclusions:  row.Exclusions,
	}, nil
}

// nonNilStrings guards against sending NULL for a not-null text[] column:
// a nil Go slice encodes as NULL, not the column's '{}' default — same
// class of bug as the listings.integrity_flags fix.
func nonNilStrings(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}

func toSqlcRemoteTypes(types []domain.RemoteType) []string {
	out := make([]string, len(types))
	for i, t := range types {
		out[i] = string(t)
	}
	return out
}

func fromSqlcRemoteTypes(types []string) []domain.RemoteType {
	out := make([]domain.RemoteType, len(types))
	for i, t := range types {
		out[i] = domain.RemoteType(t)
	}
	return out
}

func toPgInt4(n *int) pgtype.Int4 {
	if n == nil {
		return pgtype.Int4{}
	}
	return pgtype.Int4{Int32: int32(*n), Valid: true}
}

func fromPgInt4(v pgtype.Int4) *int {
	if !v.Valid {
		return nil
	}
	n := int(v.Int32)
	return &n
}
