package db_test

import (
	"context"
	"testing"
)

// TestEveryUserOwnedTableHasRLSEnabled is invariant 7's structural guard:
// as the schema grows (search_profiles, applications, ...), a table with a
// user_id column and no RLS would silently let the service-role connection
// read/write across users via any bug that forgets to filter by userID.
// This fails loudly the moment that happens, instead of relying on every
// future migration's author remembering to enable it.
//
// Checks the "staging" schema (same migration files as "prod" — see
// ADR-0003's amendment on schema-level isolation — so this stands in for
// both), not Postgres' default "public", which is reserved/untouched here.
func TestEveryUserOwnedTableHasRLSEnabled(t *testing.T) {
	pool := requirePool(t)
	ctx := context.Background()

	rows, err := pool.Query(ctx, `
		select c.relname, c.relrowsecurity, c.relforcerowsecurity
		from pg_class c
		join pg_namespace n on n.oid = c.relnamespace
		join information_schema.columns col
			on col.table_schema = n.nspname and col.table_name = c.relname
		where n.nspname = 'staging'
		  and c.relkind = 'r'
		  and col.column_name = 'user_id'
	`)
	if err != nil {
		t.Fatalf("query pg_class: %v", err)
	}
	defer rows.Close()

	found := 0
	for rows.Next() {
		var name string
		var rls, force bool
		if err := rows.Scan(&name, &rls, &force); err != nil {
			t.Fatalf("scan: %v", err)
		}
		found++
		if !rls {
			t.Errorf("table %q has a user_id column but row level security is not enabled", name)
		}
		if !force {
			t.Errorf("table %q has RLS enabled but not FORCEd — the table owner (our service-role connection) would bypass it unless the role also has BYPASSRLS, which it may not always", name)
		}
	}
	if found == 0 {
		t.Fatal("found no user_id-owned tables — this test's query is broken, or the migration hasn't been applied")
	}
}
