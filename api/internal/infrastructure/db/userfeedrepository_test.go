package db_test

import (
	"context"
	"testing"

	"github.com/google/uuid"

	"github.com/crankyDino/headhunter/api/internal/domain"
	"github.com/crankyDino/headhunter/api/internal/infrastructure/db"
)

func TestUserFeedRepository_ListForProfile_ReturnsOnlyThatProfilesEntries(t *testing.T) {
	pool := requirePool(t)
	listingRepo := db.NewListingRepository(pool)
	spRepo := db.NewSearchProfileRepository(pool)
	feedRepo := db.NewUserFeedRepository(pool)
	ctx := context.Background()

	userID := createTestUser(t, pool)
	profile, err := spRepo.Create(ctx, userID, domain.SearchProfile{Name: "Test profile"})
	if err != nil {
		t.Fatalf("Create profile: %v", err)
	}
	otherProfile, err := spRepo.Create(ctx, userID, domain.SearchProfile{Name: "Other profile"})
	if err != nil {
		t.Fatalf("Create other profile: %v", err)
	}

	listing, err := listingRepo.Upsert(ctx, domain.Listing{
		Source: "greenhouse", ExternalID: uuid.NewString(), JobKey: "k1", Title: "Role", Company: "Co", URL: "https://example.invalid/1",
	})
	if err != nil {
		t.Fatalf("Upsert listing: %v", err)
	}

	if _, err := feedRepo.Upsert(ctx, domain.UserFeedEntry{
		UserID: userID, SearchProfileID: profile.ID, ListingID: listing.ID, SalaryFlagged: true,
	}); err != nil {
		t.Fatalf("Upsert feed entry: %v", err)
	}

	items, err := feedRepo.ListForProfile(ctx, userID, profile.ID)
	if err != nil {
		t.Fatalf("ListForProfile: %v", err)
	}
	if len(items) != 1 || items[0].Listing.ID != listing.ID || !items[0].SalaryFlagged {
		t.Fatalf("got %+v, want exactly the one entry for this profile, salary-flagged", items)
	}

	otherItems, err := feedRepo.ListForProfile(ctx, userID, otherProfile.ID)
	if err != nil {
		t.Fatalf("ListForProfile (other): %v", err)
	}
	if len(otherItems) != 0 {
		t.Fatalf("got %d items for the other profile, want 0", len(otherItems))
	}
}
