// Package db holds infrastructure that talks to the managed Supabase
// Postgres instance directly via pgx. See ADR-0003.
//
// Direct connections bypass PostgREST, which is what normally sets the
// Postgres GUCs Supabase's RLS policies read (request.jwt.claims, and the
// anon/authenticated role). WithUser and WithAnon reproduce that per-request
// context inside a single transaction, scoped with SET LOCAL so it never
// leaks to other connections pulled from the pool.
package db

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// WithUser runs fn inside a transaction whose session acts as the given
// user would through Supabase's authenticated role: auth.uid() resolves to
// userID and RLS policies apply as they would for that user's own request.
func WithUser(ctx context.Context, pool *pgxpool.Pool, userID uuid.UUID, fn func(tx pgx.Tx) error) error {
	return withRole(ctx, pool, "authenticated", fmt.Sprintf(`{"sub":"%s","role":"authenticated"}`, userID), fn)
}

// WithAnon runs fn inside a transaction whose session acts as an
// unauthenticated request: the anon role, no sub claim, auth.uid() is null.
func WithAnon(ctx context.Context, pool *pgxpool.Pool, fn func(tx pgx.Tx) error) error {
	return withRole(ctx, pool, "anon", `{"role":"anon"}`, fn)
}

func withRole(ctx context.Context, pool *pgxpool.Pool, role, claims string, fn func(tx pgx.Tx) error) error {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("db: begin: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if _, err := tx.Exec(ctx, fmt.Sprintf("set local role %s", role)); err != nil {
		return fmt.Errorf("db: set local role %s: %w", role, err)
	}
	if _, err := tx.Exec(ctx, "select set_config('request.jwt.claims', $1, true)", claims); err != nil {
		return fmt.Errorf("db: set request.jwt.claims: %w", err)
	}

	if err := fn(tx); err != nil {
		return err
	}
	return tx.Commit(ctx)
}
