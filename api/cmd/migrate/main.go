// Command migrate applies every .sql file in supabase/migrations/, in
// filename order, against the configured DATABASE_URL. It is the stand-in
// for the Supabase CLI (not installed on this host) and is intentionally
// minimal: no down-migrations, no local shadow database. It is
// infrastructure tooling, not application behavior — see AGENTS.md's
// exception for the composition root; this is its migration-runner sibling.
//
// Usage: migrate [dir] [schema]
//
// schema (default "public") lets the same migration files apply to a
// "staging" schema for tests, sharing the project's one DATABASE_URL and
// Auth — see ADR-0003's amendment on schema-level test isolation. Each
// schema tracks its own schema_migrations independently.
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sort"

	"github.com/jackc/pgx/v5"
)

func main() {
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		log.Fatal("migrate: DATABASE_URL is not set")
	}
	dir := "../supabase/migrations"
	if len(os.Args) > 1 {
		dir = os.Args[1]
	}
	// "prod" (not Postgres' default "public") holds real application data;
	// "staging" is for tests. public stays untouched/reserved. See
	// ADR-0003's amendment on schema-level isolation.
	schema := "prod"
	if len(os.Args) > 2 {
		schema = os.Args[2]
	}

	ctx := context.Background()
	cfg, err := pgx.ParseConfig(url)
	if err != nil {
		log.Fatalf("migrate: parse config: %v", err)
	}
	// Supabase's pooler runs in transaction mode: a "prepared" statement can
	// be served by a different backend on the next query, so pgx's default
	// server-side statement cache fails on the second query of a session.
	// Simple protocol avoids server-side prepare entirely. See the matching
	// comment in internal/infrastructure/db/pool.go.
	cfg.DefaultQueryExecMode = pgx.QueryExecModeSimpleProtocol
	conn, err := pgx.ConnectConfig(ctx, cfg)
	if err != nil {
		log.Fatalf("migrate: connect: %v", err)
	}
	defer func() {
		if cerr := conn.Close(ctx); cerr != nil {
			log.Printf("migrate: close connection: %v", cerr)
		}
	}()

	ident := pgx.Identifier{schema}.Sanitize()
	if _, err := conn.Exec(ctx, fmt.Sprintf(`create schema if not exists %s`, ident)); err != nil {
		log.Fatalf("migrate: ensure schema %s: %v", schema, err)
	}
	if _, err := conn.Exec(ctx, fmt.Sprintf(`set search_path to %s`, ident)); err != nil {
		log.Fatalf("migrate: set search_path to %s: %v", schema, err)
	}

	// Unlike "public" (which Supabase's own project bootstrap grants to
	// anon/authenticated/service_role automatically), a schema we create
	// ourselves starts with none of that: anon/authenticated can't even see
	// a table here without explicit USAGE on the schema — attempting to
	// query it looks exactly like the table doesn't exist. Grant once per
	// schema, and set default privileges so every future migration's new
	// tables inherit the same grants without this needing to be repeated.
	grants := []string{
		fmt.Sprintf(`grant usage on schema %s to anon, authenticated, service_role`, ident),
		fmt.Sprintf(`grant all on all tables in schema %s to service_role`, ident),
		fmt.Sprintf(`grant select, insert, update, delete on all tables in schema %s to authenticated`, ident),
		// anon gets SELECT only, matching Supabase's own default on
		// "public": RLS (not a missing grant) is what makes an
		// unauthenticated request see zero rows.
		fmt.Sprintf(`grant select on all tables in schema %s to anon`, ident),
		fmt.Sprintf(`alter default privileges in schema %s grant all on tables to service_role`, ident),
		fmt.Sprintf(`alter default privileges in schema %s grant select, insert, update, delete on tables to authenticated`, ident),
		fmt.Sprintf(`alter default privileges in schema %s grant select on tables to anon`, ident),
	}
	for _, stmt := range grants {
		if _, err := conn.Exec(ctx, stmt); err != nil {
			log.Fatalf("migrate: grant on schema %s: %v", schema, err)
		}
	}

	if _, err := conn.Exec(ctx, `
		create table if not exists schema_migrations (
			filename   text primary key,
			applied_at timestamptz not null default now()
		)`); err != nil {
		log.Fatalf("migrate: ensure schema_migrations: %v", err)
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		log.Fatalf("migrate: read dir %s: %v", dir, err)
	}
	var files []string
	for _, e := range entries {
		if !e.IsDir() && filepath.Ext(e.Name()) == ".sql" {
			files = append(files, e.Name())
		}
	}
	sort.Strings(files)

	for _, name := range files {
		var already bool
		if err := conn.QueryRow(ctx,
			`select exists(select 1 from schema_migrations where filename = $1)`, name,
		).Scan(&already); err != nil {
			log.Fatalf("migrate: check %s: %v", name, err)
		}
		if already {
			fmt.Println("skip (already applied):", name)
			continue
		}

		sqlBytes, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			log.Fatalf("migrate: read %s: %v", name, err)
		}

		tx, err := conn.Begin(ctx)
		if err != nil {
			log.Fatalf("migrate: begin %s: %v", name, err)
		}
		if _, err := tx.Exec(ctx, fmt.Sprintf("set local search_path to %s", pgx.Identifier{schema}.Sanitize())); err != nil {
			_ = tx.Rollback(ctx)
			log.Fatalf("migrate: set local search_path for %s: %v", name, err)
		}
		if _, err := tx.Exec(ctx, string(sqlBytes)); err != nil {
			_ = tx.Rollback(ctx)
			log.Fatalf("migrate: apply %s: %v", name, err)
		}
		if _, err := tx.Exec(ctx,
			`insert into schema_migrations (filename) values ($1)`, name,
		); err != nil {
			_ = tx.Rollback(ctx)
			log.Fatalf("migrate: record %s: %v", name, err)
		}
		if err := tx.Commit(ctx); err != nil {
			log.Fatalf("migrate: commit %s: %v", name, err)
		}
		fmt.Printf("applied: %s (schema: %s)\n", name, schema)
	}
}
