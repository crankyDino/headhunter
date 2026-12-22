package db_test

import (
	"context"
	"testing"

	"github.com/crankyDino/headhunter/api/internal/infrastructure/db"
)

func TestUserSettingsRepository_GetOrCreate_DefaultsToNotPaused(t *testing.T) {
	pool := requirePool(t)
	repo := db.NewUserSettingsRepository(pool)
	ctx := context.Background()
	userID := createTestUser(t, pool)

	settings, err := repo.GetOrCreate(ctx, userID)
	if err != nil {
		t.Fatalf("GetOrCreate: %v", err)
	}
	if settings.ProcessingPaused {
		t.Fatal("got ProcessingPaused=true on first access, want default false")
	}

	// Idempotent: calling again doesn't create a second row or change anything.
	again, err := repo.GetOrCreate(ctx, userID)
	if err != nil {
		t.Fatalf("GetOrCreate (second call): %v", err)
	}
	if again.ProcessingPaused {
		t.Fatal("second GetOrCreate call changed ProcessingPaused unexpectedly")
	}
}

func TestUserSettingsRepository_SetProcessingPaused_RoundTrips(t *testing.T) {
	pool := requirePool(t)
	repo := db.NewUserSettingsRepository(pool)
	ctx := context.Background()
	userID := createTestUser(t, pool)

	updated, err := repo.SetProcessingPaused(ctx, userID, true)
	if err != nil {
		t.Fatalf("SetProcessingPaused(true): %v", err)
	}
	if !updated.ProcessingPaused {
		t.Fatal("got ProcessingPaused=false after setting it true")
	}

	fetched, err := repo.GetOrCreate(ctx, userID)
	if err != nil {
		t.Fatalf("GetOrCreate after set: %v", err)
	}
	if !fetched.ProcessingPaused {
		t.Fatal("GetOrCreate didn't see the paused state set moments earlier")
	}

	unpaused, err := repo.SetProcessingPaused(ctx, userID, false)
	if err != nil {
		t.Fatalf("SetProcessingPaused(false): %v", err)
	}
	if unpaused.ProcessingPaused {
		t.Fatal("got ProcessingPaused=true after setting it false")
	}
}
