package db_test

import (
	"context"
	"os"
	"testing"

	"github.com/crankyDino/headhunter/api/internal/infrastructure/db"
)

func TestNewPool_ConnectsAndRunsTwoSequentialQueries(t *testing.T) {
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		t.Skip("DATABASE_URL not set; skipping Supabase integration test")
	}

	pool, err := db.NewPool(context.Background(), url)
	if err != nil {
		t.Fatalf("NewPool: %v", err)
	}
	defer pool.Close()

	// Two sequential simple queries on a transaction-pooled connection is
	// exactly what broke before NewPool forced simple protocol (see
	// rlscontext_test.go's comment on QueryExecModeSimpleProtocol).
	for i := 0; i < 2; i++ {
		var one int
		if err := pool.QueryRow(context.Background(), "select 1").Scan(&one); err != nil {
			t.Fatalf("query %d: %v", i, err)
		}
		if one != 1 {
			t.Fatalf("query %d: got %d, want 1", i, one)
		}
	}
}

func TestNewPool_ConnectionsResolveToProdSchema(t *testing.T) {
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		t.Skip("DATABASE_URL not set; skipping Supabase integration test")
	}

	pool, err := db.NewPool(context.Background(), url)
	if err != nil {
		t.Fatalf("NewPool: %v", err)
	}
	defer pool.Close()

	var searchPath string
	if err := pool.QueryRow(context.Background(), "show search_path").Scan(&searchPath); err != nil {
		t.Fatalf("show search_path: %v", err)
	}
	if searchPath != "prod" {
		t.Fatalf("got search_path %q, want %q", searchPath, "prod")
	}
}

func TestNewTestPool_ConnectionsResolveToStagingSchema(t *testing.T) {
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		t.Skip("DATABASE_URL not set; skipping Supabase integration test")
	}

	pool, err := db.NewTestPool(context.Background(), url)
	if err != nil {
		t.Fatalf("NewTestPool: %v", err)
	}
	defer pool.Close()

	var searchPath string
	if err := pool.QueryRow(context.Background(), "show search_path").Scan(&searchPath); err != nil {
		t.Fatalf("show search_path: %v", err)
	}
	if searchPath != "staging" {
		t.Fatalf("got search_path %q, want %q", searchPath, "staging")
	}
}
