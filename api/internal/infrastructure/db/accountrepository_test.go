package db_test

import (
	"context"
	"testing"

	"github.com/google/uuid"

	"github.com/crankyDino/headhunter/api/internal/domain"
	"github.com/crankyDino/headhunter/api/internal/infrastructure/db"
)

func TestAccountRepository_DeleteAccount_CascadesToOwnedData(t *testing.T) {
	pool := requirePool(t)
	accountRepo := db.NewAccountRepository(pool)
	cvRepo := db.NewCVRepository(pool)
	spRepo := db.NewSearchProfileRepository(pool)
	ctx := context.Background()

	// Not using createTestUser here: its own t.Cleanup would try to
	// delete the same row again, which is fine (idempotent), but we
	// want this test to prove deletion itself, not rely on cleanup.
	userID := createTestUser(t, pool)

	if _, err := cvRepo.Create(ctx, userID, domain.CV{Label: "Will be deleted"}); err != nil {
		t.Fatalf("seed CV: %v", err)
	}
	if _, err := spRepo.Create(ctx, userID, domain.SearchProfile{Name: "Will be deleted"}); err != nil {
		t.Fatalf("seed search profile: %v", err)
	}

	if err := accountRepo.DeleteAccount(ctx, userID); err != nil {
		t.Fatalf("DeleteAccount: %v", err)
	}

	cvs, err := cvRepo.List(ctx, userID)
	if err != nil {
		t.Fatalf("List CVs after delete: %v", err)
	}
	if len(cvs) != 0 {
		t.Fatalf("got %d CVs after account deletion, want 0 (cascade should have removed them)", len(cvs))
	}
	profiles, err := spRepo.List(ctx, userID)
	if err != nil {
		t.Fatalf("List search profiles after delete: %v", err)
	}
	if len(profiles) != 0 {
		t.Fatalf("got %d search profiles after account deletion, want 0", len(profiles))
	}
}

func TestAccountRepository_DeleteAccount_NonexistentUser_IsNotAnError(t *testing.T) {
	pool := requirePool(t)
	accountRepo := db.NewAccountRepository(pool)
	ctx := context.Background()

	if err := accountRepo.DeleteAccount(ctx, uuid.New()); err != nil {
		t.Fatalf("DeleteAccount for a nonexistent user: %v (want idempotent no-op)", err)
	}
}
