package db_test

import (
	"context"
	"os"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/crankyDino/headhunter/api/internal/infrastructure/db"
)

// requirePool skips the test when DATABASE_URL isn't configured (e.g. CI
// without the secret, or a contributor's machine without .env). See
// ticket 02's open item about wiring DATABASE_URL into CI.
//
// QueryExecModeSimpleProtocol is required because Supabase's connection
// string here goes through Supavisor/PgBouncer in transaction-pooling mode:
// a session's "prepared" statement can be served by a different backend on
// the next call, so pgx's default server-side statement cache produces
// "prepared statement already exists" errors. Simple protocol sends every
// query as plain SQL, which transaction pooling supports.
func requirePool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		t.Skip("DATABASE_URL not set; skipping Supabase integration test")
	}
	pool, err := db.NewPool(context.Background(), url)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	t.Cleanup(pool.Close)
	return pool
}

// createTestUser inserts a minimal real auth.users row (RLS's auth.uid()
// only makes sense for a user that actually exists) and registers its
// deletion as test cleanup. Deleting it cascades to public.cvs.
func createTestUser(t *testing.T, pool *pgxpool.Pool) uuid.UUID {
	t.Helper()
	id := uuid.New()
	_, err := pool.Exec(context.Background(),
		`insert into auth.users (id, email, aud, role) values ($1, $2, 'authenticated', 'authenticated')`,
		id, id.String()+"@test.headhunter.invalid",
	)
	if err != nil {
		t.Fatalf("create test user: %v", err)
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(context.Background(), `delete from auth.users where id = $1`, id)
	})
	return id
}

// insertCVAsAdmin inserts a row using the raw (service-role) connection,
// which bypasses RLS — standing in for how the Go API's own repositories
// write data (see ADR-0003: service-role scoping is enforced by passing
// userID explicitly, not by RLS).
func insertCVAsAdmin(t *testing.T, pool *pgxpool.Pool, userID uuid.UUID, label string) uuid.UUID {
	t.Helper()
	var id uuid.UUID
	err := pool.QueryRow(context.Background(),
		`insert into public.cvs (user_id, label, data) values ($1, $2, '{}'::jsonb) returning id`,
		userID, label,
	).Scan(&id)
	if err != nil {
		t.Fatalf("insert as admin: %v", err)
	}
	return id
}

func TestCVs_RLS_UserCannotSeeAnotherUsersCV(t *testing.T) {
	pool := requirePool(t)
	ctx := context.Background()

	userA := createTestUser(t, pool)
	userB := createTestUser(t, pool)
	insertCVAsAdmin(t, pool, userA, "A's CV")
	insertCVAsAdmin(t, pool, userB, "B's CV")

	var countSeenByA int
	err := db.WithUser(ctx, pool, userA, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `select count(*) from public.cvs where user_id = $1`, userB).Scan(&countSeenByA)
	})
	if err != nil {
		t.Fatalf("query as user A: %v", err)
	}
	if countSeenByA != 0 {
		t.Fatalf("user A saw %d of user B's CVs, want 0 (RLS isolation broken)", countSeenByA)
	}

	var ownRows int
	err = db.WithUser(ctx, pool, userA, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `select count(*) from public.cvs where user_id = $1`, userA).Scan(&ownRows)
	})
	if err != nil {
		t.Fatalf("query own rows as user A: %v", err)
	}
	if ownRows != 1 {
		t.Fatalf("user A saw %d of their own CVs, want 1", ownRows)
	}
}

func TestCVs_RLS_UserCannotUpdateAnotherUsersCV(t *testing.T) {
	pool := requirePool(t)
	ctx := context.Background()

	userA := createTestUser(t, pool)
	userB := createTestUser(t, pool)
	bID := insertCVAsAdmin(t, pool, userB, "B's original label")

	err := db.WithUser(ctx, pool, userA, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `update public.cvs set label = 'hijacked' where id = $1`, bID)
		if err != nil {
			return err
		}
		if tag.RowsAffected() != 0 {
			t.Fatalf("user A's update affected %d rows of user B's CV, want 0", tag.RowsAffected())
		}
		return nil
	})
	if err != nil {
		t.Fatalf("update attempt as user A: %v", err)
	}
}

func TestCVs_RLS_AnonRoleSeesNothing(t *testing.T) {
	pool := requirePool(t)
	ctx := context.Background()

	userA := createTestUser(t, pool)
	insertCVAsAdmin(t, pool, userA, "A's CV")

	var count int
	err := db.WithAnon(ctx, pool, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `select count(*) from public.cvs`).Scan(&count)
	})
	if err != nil {
		t.Fatalf("query as anon: %v", err)
	}
	if count != 0 {
		t.Fatalf("anon role saw %d rows, want 0", count)
	}
}
