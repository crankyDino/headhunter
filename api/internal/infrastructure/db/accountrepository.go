package db

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/crankyDino/headhunter/api/internal/domain"
)

// AccountRepository is the Postgres implementation of
// domain.AccountRepository.
type AccountRepository struct {
	pool *pgxpool.Pool
}

func NewAccountRepository(pool *pgxpool.Pool) *AccountRepository {
	return &AccountRepository{pool: pool}
}

var _ domain.AccountRepository = (*AccountRepository)(nil)

func (r *AccountRepository) DeleteAccount(ctx context.Context, userID uuid.UUID) error {
	// auth.users isn't a sqlc-managed table (it's Supabase Auth's own,
	// shared across schemas — see schema.sql's comment); every
	// user-owned table's "on delete cascade" FK does the rest.
	_, err := r.pool.Exec(ctx, `delete from auth.users where id = $1`, userID)
	if err != nil {
		return fmt.Errorf("db: delete account: %w", err)
	}
	return nil
}
