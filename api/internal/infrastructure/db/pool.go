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
//
// Connections resolve to the "prod" schema — a dedicated schema, not
// Postgres' default "public" — so Supabase's own default (public) stays
// untouched. See ADR-0003's amendment on schema-level isolation: public is
// reserved, prod holds real application data, staging holds test data, all
// three sharing one project/credentials/Auth.
func NewPool(ctx context.Context, databaseURL string) (*pgxpool.Pool, error) {
	return newPoolWithSchema(ctx, databaseURL, "prod")
}

// NewTestPool opens a pool identical to NewPool, except every physical
// connection resolves to the "staging" schema instead of "prod". Same
// Supabase project, same credentials, same Auth — only the
// application-data schema differs, so test writes never touch production
// rows.
func NewTestPool(ctx context.Context, databaseURL string) (*pgxpool.Pool, error) {
	return newPoolWithSchema(ctx, databaseURL, "staging")
}

// newPoolWithSchema sets search_path via AfterConnect (once per physical
// connection, not per request) because it's a session-level setting —
// unlike the RLS context in WithUser/WithAnon, which must be SET LOCAL
// per-transaction since pooled connections are reused across different
// logical users.
func newPoolWithSchema(ctx context.Context, databaseURL, schema string) (*pgxpool.Pool, error) {
	cfg, err := pgxpool.ParseConfig(databaseURL)
	if err != nil {
		return nil, err
	}
	cfg.ConnConfig.DefaultQueryExecMode = pgx.QueryExecModeSimpleProtocol
	cfg.AfterConnect = func(ctx context.Context, conn *pgx.Conn) error {
		_, err := conn.Exec(ctx, "set search_path to "+pgx.Identifier{schema}.Sanitize())
		return err
	}
	return pgxpool.NewWithConfig(ctx, cfg)
}
