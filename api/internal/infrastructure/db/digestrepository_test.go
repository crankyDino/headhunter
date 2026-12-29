package db_test

import (
	"context"
	"testing"

	"github.com/crankyDino/headhunter/api/internal/domain"
	"github.com/crankyDino/headhunter/api/internal/infrastructure/db"
)

func TestDigestRepository_ListEligibleUserIDs_OnlyUsersWithASearchProfile(t *testing.T) {
	pool := requirePool(t)
	digestRepo := db.NewDigestRepository(pool)
	spRepo := db.NewSearchProfileRepository(pool)
	ctx := context.Background()

	withProfile := createTestUser(t, pool)
	withoutProfile := createTestUser(t, pool)
	if _, err := spRepo.Create(ctx, withProfile, domain.SearchProfile{Name: "Eligible"}); err != nil {
		t.Fatalf("Create search profile: %v", err)
	}

	ids, err := digestRepo.ListEligibleUserIDs(ctx)
	if err != nil {
		t.Fatalf("ListEligibleUserIDs: %v", err)
	}

	var sawWith, sawWithout bool
	for _, id := range ids {
		if id == withProfile {
			sawWith = true
		}
		if id == withoutProfile {
			sawWithout = true
		}
	}
	if !sawWith {
		t.Error("user with a search profile missing from eligible list")
	}
	if sawWithout {
		t.Error("user with no search profile at all should not be eligible")
	}
}

func TestDigestRepository_ListEligibleUserIDs_ExcludesPausedUsers(t *testing.T) {
	pool := requirePool(t)
	digestRepo := db.NewDigestRepository(pool)
	spRepo := db.NewSearchProfileRepository(pool)
	settingsRepo := db.NewUserSettingsRepository(pool)
	ctx := context.Background()

	paused := createTestUser(t, pool)
	if _, err := spRepo.Create(ctx, paused, domain.SearchProfile{Name: "Paused user's profile"}); err != nil {
		t.Fatalf("Create search profile: %v", err)
	}
	if _, err := settingsRepo.SetProcessingPaused(ctx, paused, true); err != nil {
		t.Fatalf("SetProcessingPaused: %v", err)
	}

	ids, err := digestRepo.ListEligibleUserIDs(ctx)
	if err != nil {
		t.Fatalf("ListEligibleUserIDs: %v", err)
	}
	for _, id := range ids {
		if id == paused {
			t.Error("a user who paused processing should not be in the eligible list")
		}
	}
}
