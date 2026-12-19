package db_test

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/crankyDino/headhunter/api/internal/infrastructure/db"
)

// insertSearchProfileAsAdmin inserts via the raw service-role connection,
// standing in for how the Go API writes search_profiles (same pattern as
// insertCVAsAdmin in rlscontext_test.go).
func insertSearchProfileAsAdmin(t *testing.T, pool *pgxpool.Pool, userID uuid.UUID, name string) uuid.UUID {
	t.Helper()
	var id uuid.UUID
	err := pool.QueryRow(context.Background(),
		`insert into search_profiles (user_id, name) values ($1, $2) returning id`,
		userID, name,
	).Scan(&id)
	if err != nil {
		t.Fatalf("insert search_profile as admin: %v", err)
	}
	return id
}

func TestSearchProfiles_RLS_UserCannotSeeAnotherUsersProfile(t *testing.T) {
	pool := requirePool(t)
	ctx := context.Background()

	userA := createTestUser(t, pool)
	userB := createTestUser(t, pool)
	insertSearchProfileAsAdmin(t, pool, userA, "A's profile")
	insertSearchProfileAsAdmin(t, pool, userB, "B's profile")

	var countSeenByA int
	err := db.WithUser(ctx, pool, userA, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `select count(*) from search_profiles where user_id = $1`, userB).Scan(&countSeenByA)
	})
	if err != nil {
		t.Fatalf("query as user A: %v", err)
	}
	if countSeenByA != 0 {
		t.Fatalf("user A saw %d of user B's search profiles, want 0 (RLS isolation broken)", countSeenByA)
	}
}

func TestSearchProfiles_RLS_UserCannotUpdateAnotherUsersProfile(t *testing.T) {
	pool := requirePool(t)
	ctx := context.Background()

	userA := createTestUser(t, pool)
	userB := createTestUser(t, pool)
	bID := insertSearchProfileAsAdmin(t, pool, userB, "B's original name")

	err := db.WithUser(ctx, pool, userA, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `update search_profiles set name = 'hijacked' where id = $1`, bID)
		if err != nil {
			return err
		}
		if tag.RowsAffected() != 0 {
			t.Fatalf("user A's update affected %d rows of user B's profile, want 0", tag.RowsAffected())
		}
		return nil
	})
	if err != nil {
		t.Fatalf("update attempt as user A: %v", err)
	}
}

func TestUserFeed_RLS_AnonRoleSeesNothing(t *testing.T) {
	pool := requirePool(t)
	ctx := context.Background()

	var count int
	err := db.WithAnon(ctx, pool, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `select count(*) from user_feed`).Scan(&count)
	})
	if err != nil {
		t.Fatalf("query as anon: %v", err)
	}
	if count != 0 {
		t.Fatalf("anon role saw %d rows, want 0", count)
	}
}
