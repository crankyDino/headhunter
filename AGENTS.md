# AGENTS.md

Conventions for any agent (human or AI) working in this repo. Read this before writing code.

## Golden rules

1. **TDD, no exceptions.** No production code without a failing test first, watched to fail for the right reason, then minimal code to pass. Vertical tracer-bullet slices — never write a pile of tests then a pile of implementation.
2. **Clean architecture boundaries are enforced by `golangci-lint`'s `depguard`, not by convention.** If a boundary violation gets flagged, fix the dependency direction — do not suppress the lint.
3. **Service-role DB access must always be scoped by `user_id`.** Every repository method that touches a user-owned table takes `userID` as an explicit parameter. See ADR-0003.
4. **Nothing sent to the LLM** may contain contact details or special personal information (ID number, race/EE status, health, religion, criminal record). This goes through `StripForLLM` only — no other path builds an LLM payload.
5. **Never log** CV contents, credentials, or tokens. `user_id` only in logs.
6. **Secrets never touch git.** `.env` is gitignored; only `.env.example` (no real values) is committed. The Supabase DB password lives in `.env` / the shell environment, never pasted into a file this repo tracks.
7. **No AI attribution trailers in commit messages** (`Co-Authored-By: Claude ...`, `Generated with ...`, etc.). A coding agent delegated a commit is still Ashley's commit. Checked in CI (`commit-hygiene` job) — fix the commit message, don't suppress the check.

## Architecture (Go API, `api/`)

Layered, dependencies point inward only:

```
interfaces (HTTP handlers, router)
        ↓
application (use cases: mediator commands/queries + handlers)
        ↓
domain (entities, value objects, repository interfaces — no external deps)
        ↑
infrastructure (sqlc-generated DB code, config, Supabase/JWT clients) implements domain interfaces
```

- `domain` imports nothing from this module except other `domain` packages. It defines repository/service **interfaces**; it never imports `infrastructure`.
- `application` depends only on `domain` interfaces, never concrete `infrastructure` types. Each use case is a mediator request + handler (see `internal/platform/mediator`).
- `infrastructure` implements `domain` interfaces (repositories, external clients) and owns all sqlc-generated code.
- `interfaces/http` wires everything together at the composition root (`cmd/server/main.go`) via plain constructor injection — no DI framework/container. Handlers depend on the `Mediator`, not on infrastructure directly.
- These boundaries are checked by `depguard` rules in `.golangci.yml`, run in CI on every push. A failing `depguard` check means the code is in the wrong layer, not that the rule needs an exception.

## DI and the mediator pattern

- **DI = explicit constructor injection**, wired once in `cmd/server/main.go`. No reflection-based container (`wire`/`fx`) — this is a deliberate choice for a small Go service on a resource-constrained host; see ADR-0002.
- **Mediator** (`internal/platform/mediator`): generic `Send[TReq, TResp]` dispatches a request to its registered `Handler[TReq, TResp]`. HTTP handlers call `mediator.Send(ctx, SomeQuery{...})`; they never call application or infrastructure code directly. This decouples `interfaces` from `application` and keeps every use case independently testable.

## Database

- **Managed Supabase only.** No local Postgres instance, no podman/docker. Tests that need a real database connect to the project's Supabase instance via `DATABASE_URL` (service role for integration tests that must bypass RLS to set up fixtures; a user-scoped JWT role for RLS tests).
- **sqlc generates all query code.** Hand-written SQL lives in `api/internal/infrastructure/db/schema.sql` (mirrors Supabase migrations) and `api/internal/infrastructure/db/queries/*.sql`. Run `make generate` after editing either. Never hand-edit generated files (`*.sql.go`, `models.go`, `db.go`).
- Driver: `pgx/v5` (`sql_package: "pgx/v5"` in `sqlc.yaml`).
- Supabase migrations (`supabase/migrations/`) are the source of truth for the live schema; `schema.sql` must be kept in sync with them for sqlc.

## Testing

- Go: table-driven tests next to the code they test (`_test.go`), `httptest` for HTTP handlers, real Supabase connection (via `DATABASE_URL`) for repository/RLS integration tests — no mocked DB.
- Mocks only at true external edges: the LLM, job sites, the email provider. Everything else runs for real.
- `make test` runs the full suite. `make lint` runs golangci-lint. Both run in CI (`.github/workflows/ci.yml`) on every push to `bmo` and on PRs into `master`. A separate `migrate-prod` job runs only on a push that actually lands on `master` (a merge), applying any new migration to the live `prod` schema.

## Changelog

- Every merged PR gets one entry in `CHANGELOG.md` (what changed, PR number, one line). This repo's history goes there — not in any system-level changelog on the host this runs on, which tracks infra/install changes unrelated to this project.

## Resource constraints

This runs on a small self-hosted LXC (started at 2GB RAM / ~6GB disk, since doubled). Keep dependencies lean: no DI/ORM frameworks, no containers, Playwright/Chromium installed only when the slice that needs them starts.
