package db

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// NewPool opens a connection pool against the given Postgres URL.
//
// DATABASE_URL must point at Supabase's Supavisor pooler in SESSION
// mode (port 5432), not transaction mode (port 6543) — this is a
// persistent backend (cmd/server, cmd/worker), which is exactly the
// case Supabase's own docs say belongs on session mode, not
// transaction mode (meant for serverless/edge functions opening many
// short-lived connections). Transaction mode silently drops
// session-level state between transactions — "SET search_path" is
// exactly that kind of state — so AfterConnect's search_path only
// sticks for the first transaction on a given physical connection and
// silently stops applying after that, causing intermittent
// "relation does not exist" errors under any concurrent load. Found
// and confirmed 2026-12-30: reproduced a 30% query failure rate on
// port 6543 under realistic concurrency, 0% on port 5432, same code,
// same queries. This explains both prior CI schema-drift flakiness
// and live 500s on ordinary GET endpoints — it was never a migration
// problem, it was this.
//
// QueryExecModeSimpleProtocol is kept anyway (prepared statements
// still aren't supported by the shared pooler's session mode in every
// client library path, and it's harmless here either way) — see the
// comment on it in rlscontext_test.go.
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
