# Headhunter

Self-hosted, multi-user job-search assistant: per-user relevance feeds, CV alignment scoring, CV tailoring, and apply tracking (manual-first, auto-apply as an explicit opt-in later).

Full spec: [`docs/specs/headhunter-v1.md`](docs/specs/headhunter-v1.md)

## Layout

- `web/` — Svelte + TypeScript + Tailwind, built with Bun.
- `api/` — Go backend. Clean architecture: `domain` → `application` → `infrastructure`/`interfaces`. See [ADR-0001](docs/adr/0001-clean-architecture.md).
- `workers/` — Bun/TS workers (ingestion, CV rendering, auto-apply). Playwright/Chromium are added only when their slice starts (not yet installed).
- `supabase/` — migrations and RLS policies, applied to a managed Supabase project (no local Supabase instance).

## Working on this repo

- Work happens on branch `bmo`. PRs target `master`. Nothing is committed to `master` directly.
- `make test` — run every suite (Go + web + workers).
- `make lint` — golangci-lint (Go) + lint configs for web/workers once they exist.
- `make generate` — regenerate sqlc code from `api/internal/infrastructure/db/schema.sql` + `queries/*.sql`.
- See `AGENTS.md` for agent-facing conventions (TDD, architecture boundaries, secrets handling).
