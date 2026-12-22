package db_test

import (
	"context"
	"testing"

	"github.com/crankyDino/headhunter/api/internal/domain"
	"github.com/crankyDino/headhunter/api/internal/infrastructure/db"
)

func TestConsentRepository_HasConsent_DefaultsFalseWhenNoRecord(t *testing.T) {
	pool := requirePool(t)
	repo := db.NewConsentRepository(pool)
	ctx := context.Background()
	userID := createTestUser(t, pool)

	has, err := repo.HasConsent(ctx, userID, domain.ConsentTypeAutoApply)
	if err != nil {
		t.Fatalf("HasConsent with no record: %v", err)
	}
	if has {
		t.Fatal("got true with no consent record, want false")
	}
}

func TestConsentRepository_Grant_ThenHasConsentIsTrue(t *testing.T) {
	pool := requirePool(t)
	repo := db.NewConsentRepository(pool)
	ctx := context.Background()
	userID := createTestUser(t, pool)

	consent, err := repo.Grant(ctx, userID, domain.ConsentTypeAutoApply)
	if err != nil {
		t.Fatalf("Grant: %v", err)
	}
	if !consent.Granted || consent.GrantedAt == nil {
		t.Fatalf("got %+v, want Granted=true with a GrantedAt timestamp", consent)
	}

	has, err := repo.HasConsent(ctx, userID, domain.ConsentTypeAutoApply)
	if err != nil {
		t.Fatalf("HasConsent after grant: %v", err)
	}
	if !has {
		t.Fatal("got false after granting, want true")
	}
}

func TestConsentRepository_Revoke_AfterGrant_HasConsentIsFalse(t *testing.T) {
	pool := requirePool(t)
	repo := db.NewConsentRepository(pool)
	ctx := context.Background()
	userID := createTestUser(t, pool)

	if _, err := repo.Grant(ctx, userID, domain.ConsentTypeAutoApply); err != nil {
		t.Fatalf("Grant: %v", err)
	}
	revoked, err := repo.Revoke(ctx, userID, domain.ConsentTypeAutoApply)
	if err != nil {
		t.Fatalf("Revoke: %v", err)
	}
	if revoked.Granted || revoked.RevokedAt == nil {
		t.Fatalf("got %+v, want Granted=false with a RevokedAt timestamp", revoked)
	}

	has, err := repo.HasConsent(ctx, userID, domain.ConsentTypeAutoApply)
	if err != nil {
		t.Fatalf("HasConsent after revoke: %v", err)
	}
	if has {
		t.Fatal("got true after revoking, want false — this is the check that matters at submit time")
	}
}

func TestConsentRepository_IsScopedByUser(t *testing.T) {
	pool := requirePool(t)
	repo := db.NewConsentRepository(pool)
	ctx := context.Background()
	userA := createTestUser(t, pool)
	userB := createTestUser(t, pool)

	if _, err := repo.Grant(ctx, userA, domain.ConsentTypeAutoApply); err != nil {
		t.Fatalf("Grant for userA: %v", err)
	}

	hasB, err := repo.HasConsent(ctx, userB, domain.ConsentTypeAutoApply)
	if err != nil {
		t.Fatalf("HasConsent for userB: %v", err)
	}
	if hasB {
		t.Fatal("userA's consent leaked to userB")
	}
}
