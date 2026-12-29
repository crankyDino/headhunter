package db

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/crankyDino/headhunter/api/internal/domain"
	"github.com/crankyDino/headhunter/api/internal/infrastructure/db/sqlcgen"
)

// DigestRepository is the Postgres implementation of
// domain.DigestRepository.
type DigestRepository struct {
	q *sqlcgen.Queries
}

func NewDigestRepository(pool *pgxpool.Pool) *DigestRepository {
	return &DigestRepository{q: sqlcgen.New(pool)}
}

var _ domain.DigestRepository = (*DigestRepository)(nil)

func (r *DigestRepository) ListEligibleUserIDs(ctx context.Context) ([]uuid.UUID, error) {
	rows, err := r.q.ListDigestEligibleUserIDs(ctx)
	if err != nil {
		return nil, fmt.Errorf("db: list digest eligible user ids: %w", err)
	}
	ids := make([]uuid.UUID, 0, len(rows))
	for _, row := range rows {
		id, err := fromPgUUID(row)
		if err != nil {
			return nil, fmt.Errorf("db: digest eligible user id: %w", err)
		}
		ids = append(ids, id)
	}
	return ids, nil
}
