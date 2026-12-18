// Command migrate applies every .sql file in supabase/migrations/, in
// filename order, against the configured DATABASE_URL. It is the stand-in
// for the Supabase CLI (not installed on this host) and is intentionally
// minimal: no down-migrations, no local shadow database. It is
// infrastructure tooling, not application behavior — see AGENTS.md's
// exception for the composition root; this is its migration-runner sibling.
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

	if _, err := conn.Exec(ctx, `
		create table if not exists public.schema_migrations (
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
			`select exists(select 1 from public.schema_migrations where filename = $1)`, name,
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
		if _, err := tx.Exec(ctx, string(sqlBytes)); err != nil {
			_ = tx.Rollback(ctx)
			log.Fatalf("migrate: apply %s: %v", name, err)
		}
		if _, err := tx.Exec(ctx,
			`insert into public.schema_migrations (filename) values ($1)`, name,
		); err != nil {
			_ = tx.Rollback(ctx)
			log.Fatalf("migrate: record %s: %v", name, err)
		}
		if err := tx.Commit(ctx); err != nil {
			log.Fatalf("migrate: commit %s: %v", name, err)
		}
		fmt.Println("applied:", name)
	}
}
