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

## Amendment: schema-level isolation instead of a second project (2026-12-19)

A full second Supabase project was considered for test isolation but needs its own complete credential set (DB password, anon/service-role keys, JWT secret/JWKS) and its own Auth setup — real overhead for a "just for now" need. Ashley opted for the cheaper option instead:

- **Three schemas, one project, one set of credentials:** `public` stays exactly as Supabase provisions it — untouched, reserved. `prod` holds real application data. `staging` holds test data. All three share the same `DATABASE_URL`, service role, and Auth (`auth.users` is project-wide and cannot be schema-scoped — tests still create and delete real `auth.users` rows, same as before this amendment; this isolates *application data*, not Auth).
- **Migration files are schema-agnostic**: table names are bare, never `public.`-qualified (except `auth.users`, which is always explicit since Auth is shared). `api/cmd/migrate [dir] [schema]` creates the target schema if missing and sets `search_path` before applying, defaulting to `prod`.
- **`db.NewPool` resolves to `prod`; `db.NewTestPool` resolves to `staging`** — both via `pgxpool.Config.AfterConnect` (session-level, once per physical connection), never `SET LOCAL` (that's reserved for the RLS-context role/claims switch in `WithUser`/`WithAnon`, which genuinely is per-transaction).
- **Found and fixed along the way:** a schema `CREATE`d by us (unlike Supabase's own `public`) starts with zero grants to `anon`/`authenticated`/`service_role` — those roles can't even see a table without explicit schema `USAGE`, which surfaces as "relation does not exist," not a permission error, so it's easy to misdiagnose. `cmd/migrate` now grants `USAGE` on the target schema plus appropriate table privileges (`service_role`: all; `authenticated`: select/insert/update/delete; `anon`: select only, so RLS — not a missing grant — is what makes an unauthenticated request see zero rows, matching Supabase's own default on `public`), and sets default privileges so future tables in that schema inherit the same grants automatically.
