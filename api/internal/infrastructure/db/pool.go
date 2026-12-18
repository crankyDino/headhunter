package db

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// NewPool opens a connection pool against the given Postgres URL, configured
// for Supabase's Supavisor/PgBouncer transaction-pooling mode. Every caller
// in this codebase (application code and tests alike) must use this
// constructor rather than pgxpool.New directly — see the comment on
// QueryExecModeSimpleProtocol in rlscontext_test.go for why.
func NewPool(ctx context.Context, databaseURL string) (*pgxpool.Pool, error) {
	cfg, err := pgxpool.ParseConfig(databaseURL)
	if err != nil {
		return nil, err
	}
	cfg.ConnConfig.DefaultQueryExecMode = pgx.QueryExecModeSimpleProtocol
	return pgxpool.NewWithConfig(ctx, cfg)
}
