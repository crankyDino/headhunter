package db

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/crankyDino/headhunter/api/internal/domain"
	"github.com/crankyDino/headhunter/api/internal/infrastructure/db/sqlcgen"
)

// RoleRepository is the Postgres implementation of domain.RoleRepository.
type RoleRepository struct {
	q *sqlcgen.Queries
}

func NewRoleRepository(pool *pgxpool.Pool) *RoleRepository {
	return &RoleRepository{q: sqlcgen.New(pool)}
}

var _ domain.RoleRepository = (*RoleRepository)(nil)

func (r *RoleRepository) ListAll(ctx context.Context) ([]domain.Role, error) {
	rows, err := r.q.ListAllRoles(ctx)
	if err != nil {
		return nil, fmt.Errorf("db: list all roles: %w", err)
	}
	roles := make([]domain.Role, 0, len(rows))
	for _, row := range rows {
		id, err := fromPgUUID(row.ID)
		if err != nil {
			return nil, err
		}
		roles = append(roles, domain.Role{
			ID:      id.String(),
			Slug:    row.Slug,
			Label:   row.Label,
			Aliases: row.Aliases,
		})
	}
	return roles, nil
}

func (r *RoleRepository) TagListing(ctx context.Context, listingID string, roleSlugs []string) error {
	id, err := uuid.Parse(listingID)
	if err != nil {
		return fmt.Errorf("db: tag listing: %w", err)
	}
	for _, slug := range roleSlugs {
		if err := r.q.TagListingWithRole(ctx, sqlcgen.TagListingWithRoleParams{
			ListingID: toPgUUID(id),
			Slug:      slug,
		}); err != nil {
			return fmt.Errorf("db: tag listing with role %q: %w", slug, err)
		}
	}
	return nil
}
