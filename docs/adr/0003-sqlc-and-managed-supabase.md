# ADR-0003: sqlc + pgx against managed Supabase, no local database

## Status
Accepted

## Context
The spec originally proposed a native Postgres + `auth` schema shim for local/CI testing, with managed Supabase only for staging/production. Ashley has since provisioned the real Supabase project and asked to use it directly rather than standing up a local database, and asked for sqlc as the Go "ORM."

## Decision
- **No local Postgres, no podman/docker.** Tests and development connect to the managed Supabase project via `DATABASE_URL` (service role for fixture setup/teardown in integration tests, a user-scoped JWT role for RLS tests). This removes a whole piece of infrastructure (and its RAM/disk cost) on an already-constrained host.
- **sqlc generates all query code.** Hand-written SQL schema (`api/internal/infrastructure/db/schema.sql`, mirroring the Supabase migrations in `supabase/migrations/`) and queries (`api/internal/infrastructure/db/queries/*.sql`) are the source of truth; `sqlc generate` produces typed Go. Driver: `pgx/v5` (`sql_package: "pgx/v5"`).
- Generated code is never hand-edited. `schema.sql` must be regenerated/kept in sync whenever a migration changes the schema.
- **Service-role scoping stays enforced at the repository layer**, not by RLS, since the service role bypasses RLS: every sqlc query that touches a user-owned table takes `user_id` as a bound parameter, and every `domain` repository method that wraps it requires `userID` as an explicit Go parameter (see AGENTS.md rule 3).

## Consequences
- No separate `auth` schema shim to build or maintain; RLS tests run against the real thing.
- Running tests requires network access to Supabase and a valid `DATABASE_URL` — there is no fully offline test run for anything touching the database. Acceptable trade-off given the host's resource constraints; CI needs the same secret configured.
- A staging/dev Supabase project (not the eventual production one) should be used for development and CI once that distinction matters; until then, development happens directly against the project Ashley provisioned, with care taken never to seed destructive data without clear fixture boundaries.
