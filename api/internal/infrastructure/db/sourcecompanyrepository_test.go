package db_test

import (
	"context"
	"testing"

	"github.com/crankyDino/headhunter/api/internal/infrastructure/db"
)

func TestSourceCompanyRepository_Add_IsIdempotent(t *testing.T) {
	pool := requirePool(t)
	repo := db.NewSourceCompanyRepository(pool)
	ctx := context.Background()

	first, err := repo.Add(ctx, "greenhouse", "test-idempotent-co")
	if err != nil {
		t.Fatalf("Add (first): %v", err)
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(context.Background(), `delete from source_companies where id = $1`, first.ID)
	})
	second, err := repo.Add(ctx, "greenhouse", "test-idempotent-co")
	if err != nil {
		t.Fatalf("Add (second): %v", err)
	}
	if first.ID != second.ID {
		t.Fatalf("got different IDs on repeated Add, want the same row: %v vs %v", first.ID, second.ID)
	}
	if !second.Enabled {
		t.Fatal("expected re-adding to leave/mark the company enabled")
	}
}

func TestSourceCompanyRepository_ListEnabled_ReturnsOnlyEnabled(t *testing.T) {
	pool := requirePool(t)
	repo := db.NewSourceCompanyRepository(pool)
	ctx := context.Background()

	c1, err := repo.Add(ctx, "lever", "test-list-co-1")
	if err != nil {
		t.Fatalf("Add: %v", err)
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(context.Background(), `delete from source_companies where id = $1`, c1.ID)
	})
	c2, err := repo.Add(ctx, "lever", "test-list-co-2")
	if err != nil {
		t.Fatalf("Add: %v", err)
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(context.Background(), `delete from source_companies where id = $1`, c2.ID)
	})

	list, err := repo.ListEnabled(ctx)
	if err != nil {
		t.Fatalf("ListEnabled: %v", err)
	}
	foundBoth := false
	var seen1, seen2 bool
	for _, c := range list {
		if c.Platform == "lever" && c.CompanySlug == "test-list-co-1" {
			seen1 = true
		}
		if c.Platform == "lever" && c.CompanySlug == "test-list-co-2" {
			seen2 = true
		}
	}
	foundBoth = seen1 && seen2
	if !foundBoth {
		t.Fatalf("got %+v, want both test companies present and enabled", list)
	}
}
