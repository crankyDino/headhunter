package db_test

import (
	"context"
	"testing"

	"github.com/google/uuid"

	"github.com/crankyDino/headhunter/api/internal/domain"
	"github.com/crankyDino/headhunter/api/internal/infrastructure/db"
)

func sampleListing(externalID string) domain.Listing {
	return domain.Listing{
		Source:     "greenhouse",
		ExternalID: externalID,
		JobKey:     "acme-corp::senior-go-engineer",
		Title:      "Senior Go Engineer",
		Company:    "Acme Corp",
		Location:   "Remote",
		RemoteType: domain.RemoteTypeRemote,
		URL:        "https://example.invalid/jobs/" + externalID,
	}
}

func TestListingRepository_Upsert_CreatesThenUpdatesSameRow(t *testing.T) {
	pool := requirePool(t)
	repo := db.NewListingRepository(pool)
	ctx := context.Background()

	created, err := repo.Upsert(ctx, sampleListing("ext-1"))
	if err != nil {
		t.Fatalf("Upsert (create): %v", err)
	}
	if created.Title != "Senior Go Engineer" {
		t.Fatalf("got %+v", created)
	}

	updated := sampleListing("ext-1")
	updated.Title = "Staff Go Engineer"
	result, err := repo.Upsert(ctx, updated)
	if err != nil {
		t.Fatalf("Upsert (update): %v", err)
	}
	if result.ID != created.ID {
		t.Fatalf("got a different row ID on second upsert: %v vs %v (want the same row updated, not duplicated)", result.ID, created.ID)
	}
	if result.Title != "Staff Go Engineer" {
		t.Fatalf("got title %q, want the updated title", result.Title)
	}
}

func TestListingRepository_Upsert_UnsetRemoteType_DefaultsToUnknown(t *testing.T) {
	pool := requirePool(t)
	repo := db.NewListingRepository(pool)
	ctx := context.Background()

	listing := sampleListing("ext-remote-type-default")
	listing.RemoteType = "" // zero value — must not hit the DB as an invalid enum literal

	result, err := repo.Upsert(ctx, listing)
	if err != nil {
		t.Fatalf("Upsert with unset RemoteType: %v", err)
	}
	if result.RemoteType != domain.RemoteTypeUnknown {
		t.Fatalf("got RemoteType %q, want %q", result.RemoteType, domain.RemoteTypeUnknown)
	}
}

func TestListingRepository_Get_FetchesByID(t *testing.T) {
	pool := requirePool(t)
	repo := db.NewListingRepository(pool)
	ctx := context.Background()

	created, err := repo.Upsert(ctx, sampleListing("ext-get"))
	if err != nil {
		t.Fatalf("Upsert: %v", err)
	}

	fetched, err := repo.Get(ctx, created.ID)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if fetched.Title != created.Title || fetched.ID != created.ID {
		t.Fatalf("got %+v, want the same listing fetched by ID", fetched)
	}
}

func TestListingRepository_Get_NotFound(t *testing.T) {
	pool := requirePool(t)
	repo := db.NewListingRepository(pool)
	ctx := context.Background()

	if _, err := repo.Get(ctx, uuid.New()); err != domain.ErrListingNotFound {
		t.Fatalf("got %v, want ErrListingNotFound", err)
	}
}

func TestListingRepository_Upsert_PersistsIntegrityFlags(t *testing.T) {
	pool := requirePool(t)
	repo := db.NewListingRepository(pool)
	ctx := context.Background()

	listing := sampleListing("ext-2")
	listing.IntegrityFlags = []string{"invisible characters found and stripped"}

	result, err := repo.Upsert(ctx, listing)
	if err != nil {
		t.Fatalf("Upsert: %v", err)
	}
	if len(result.IntegrityFlags) != 1 || result.IntegrityFlags[0] != "invisible characters found and stripped" {
		t.Fatalf("got %+v, want the integrity flag round-tripped", result.IntegrityFlags)
	}
}
