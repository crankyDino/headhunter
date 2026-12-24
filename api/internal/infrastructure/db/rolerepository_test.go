package db_test

import (
	"context"
	"testing"

	"github.com/google/uuid"

	"github.com/crankyDino/headhunter/api/internal/domain"
	"github.com/crankyDino/headhunter/api/internal/infrastructure/db"
)

func TestRoleRepository_ListAll_IncludesSeededRoles(t *testing.T) {
	pool := requirePool(t)
	repo := db.NewRoleRepository(pool)

	roles, err := repo.ListAll(context.Background())
	if err != nil {
		t.Fatalf("ListAll: %v", err)
	}
	if len(roles) == 0 {
		t.Fatal("got no roles, want the seeded starter taxonomy (migration 0010)")
	}

	found := false
	for _, r := range roles {
		if r.Slug == "backend-engineer" {
			found = true
			if r.Label != "Backend Engineer" {
				t.Fatalf("got label %q, want %q", r.Label, "Backend Engineer")
			}
		}
	}
	if !found {
		t.Fatal("seeded role 'backend-engineer' not found")
	}
}

func TestRoleRepository_TagListing_IsIdempotentAndRoundTrips(t *testing.T) {
	pool := requirePool(t)
	listingRepo := db.NewListingRepository(pool)
	roleRepo := db.NewRoleRepository(pool)
	ctx := context.Background()

	listing, err := listingRepo.Upsert(ctx, domain.Listing{
		Source: "greenhouse", ExternalID: uuid.NewString(), JobKey: "rk1",
		Title: "Senior Backend Engineer", Company: "Co", URL: "https://example.invalid/role1",
	})
	if err != nil {
		t.Fatalf("Upsert listing: %v", err)
	}

	if err := roleRepo.TagListing(ctx, listing.ID.String(), []string{"backend-engineer"}); err != nil {
		t.Fatalf("TagListing: %v", err)
	}
	// Re-tagging must not duplicate.
	if err := roleRepo.TagListing(ctx, listing.ID.String(), []string{"backend-engineer"}); err != nil {
		t.Fatalf("TagListing (second call): %v", err)
	}

	got, err := listingRepo.Get(ctx, listing.ID)
	if err != nil {
		t.Fatalf("Get listing: %v", err)
	}
	if len(got.RoleSlugs) != 1 || got.RoleSlugs[0] != "backend-engineer" {
		t.Fatalf("got RoleSlugs %v, want exactly [backend-engineer] (no duplicates)", got.RoleSlugs)
	}
}
