package db

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/crankyDino/headhunter/api/internal/domain"
	"github.com/crankyDino/headhunter/api/internal/infrastructure/db/sqlcgen"
)

// SourceCompanyRepository is the Postgres implementation of
// domain.SourceCompanyRepository.
type SourceCompanyRepository struct {
	q *sqlcgen.Queries
}

func NewSourceCompanyRepository(pool *pgxpool.Pool) *SourceCompanyRepository {
	return &SourceCompanyRepository{q: sqlcgen.New(pool)}
}

var _ domain.SourceCompanyRepository = (*SourceCompanyRepository)(nil)

func (r *SourceCompanyRepository) Add(ctx context.Context, platform, companySlug string) (domain.SourceCompany, error) {
	row, err := r.q.AddSourceCompany(ctx, sqlcgen.AddSourceCompanyParams{Platform: platform, CompanySlug: companySlug})
	if err != nil {
		return domain.SourceCompany{}, fmt.Errorf("db: add source company: %w", err)
	}
	return rowToSourceCompany(row)
}

func (r *SourceCompanyRepository) ListEnabled(ctx context.Context) ([]domain.SourceCompany, error) {
	rows, err := r.q.ListEnabledSourceCompanies(ctx)
	if err != nil {
		return nil, fmt.Errorf("db: list enabled source companies: %w", err)
	}
	companies := make([]domain.SourceCompany, 0, len(rows))
	for _, row := range rows {
		c, err := rowToSourceCompany(row)
		if err != nil {
			return nil, err
		}
		companies = append(companies, c)
	}
	return companies, nil
}

func (r *SourceCompanyRepository) List(ctx context.Context) ([]domain.SourceCompany, error) {
	rows, err := r.q.ListSourceCompanies(ctx)
	if err != nil {
		return nil, fmt.Errorf("db: list source companies: %w", err)
	}
	companies := make([]domain.SourceCompany, 0, len(rows))
	for _, row := range rows {
		c, err := rowToSourceCompany(row)
		if err != nil {
			return nil, err
		}
		companies = append(companies, c)
	}
	return companies, nil
}

func rowToSourceCompany(row sqlcgen.SourceCompany) (domain.SourceCompany, error) {
	id, err := fromPgUUID(row.ID)
	if err != nil {
		return domain.SourceCompany{}, err
	}
	return domain.SourceCompany{
		ID:          id,
		Platform:    row.Platform,
		CompanySlug: row.CompanySlug,
		Enabled:     row.Enabled,
	}, nil
}
