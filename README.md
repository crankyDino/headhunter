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

## Draining the job queue (`POST /internal/jobs/process`)

Scoring and tailoring requests are queued (`jobs` table) and return `202 {job_id}` straight away; something then has to claim and run them against the Hermes API. There are two ways to do that, and they run the exact same claim-and-run code (`api/internal/application/jobs.Processor`):

- **`cmd/worker`** — an always-on process that polls the queue. Still in the codebase, but **parked** in `render.yaml`: an always-on process costs more than self-hosting can spare right now.
- **`POST /internal/jobs/process`** on the API — what's used for now. An external scheduler calls it on an interval. Each call claims and runs up to `limit` pending jobs synchronously, then returns a summary.

The two can run side by side (claiming uses `FOR UPDATE SKIP LOCKED`), so switching back to `cmd/worker` later just means uncommenting its block in `render.yaml`.

**Enabling it.** Set `HEADHUNTER_API_KEY` on the API (e.g. `openssl rand -hex 32`). If it's unset or empty, the endpoint is disabled and returns `404`, so it fails closed. Callers send the secret in the `X-Internal-Trigger-Secret` header. A missing or wrong value gets `401`. The endpoint deliberately doesn't accept a user's Supabase JWT.

**Request.** `POST /internal/jobs/process?limit=N` with no body. `limit` defaults to `5`, is capped at `20`, and a non-positive or non-integer value gets `400`. A call stops claiming new jobs once the queue is empty, `limit` jobs have been claimed, or a ~20s budget is spent, whichever comes first. A job that's already claimed always runs to completion and is written back, even if the caller hangs up. Each LLM call can take a while, so give the caller's HTTP timeout some headroom (e.g. 120s).

**Response** (`200`, `application/json`):

```json
{
  "claimed": 2,
  "succeeded": 1,
  "failed": 1,
  "results": [
    {"job_id": "…", "type": "score",  "status": "succeeded"},
    {"job_id": "…", "type": "tailor", "status": "failed"}
  ]
}
```

A `"failed"` result means that job's run failed and it's been marked `failed` in the queue. The batch call itself still succeeded. A `500` means the queue itself (the database) errored mid-batch. Jobs finished before that point are already written back.

**The endpoint isn't tied to any scheduler.** It's a plain authenticated POST with no caller-specific payload or headers, so any cron-like scheduler can drive it. From a crontab:

```sh
* * * * * curl -fsS -X POST -H "X-Internal-Trigger-Secret: $HEADHUNTER_API_KEY" "https://<api-host>/internal/jobs/process?limit=5"
```

**Example: n8n** (what this deployment uses; the same wiring works with Render Cron Jobs, GitHub Actions `schedule`, or anything else):

1. **Schedule Trigger** node: interval of your choice, e.g. every 1 minute.
2. **HTTP Request** node, connected to it:
   - Method: `POST`
   - URL: `https://<api-host>/internal/jobs/process?limit=5`
   - Authentication: *Generic Credential Type* → *Header Auth*, with Name `X-Internal-Trigger-Secret` and Value set to the secret. Keep it in an n8n credential, not inline in the workflow.
   - Options → Timeout: e.g. `120000` ms.
3. Optionally, branch on `{{$json.failed}} > 0` to send an alert.

If jobs pile up faster than one call per interval drains them, shorten the interval or raise `limit` (max 20).

## Pulling new listings — `POST /ingest`

`POST /ingest` runs ingestion for every enabled row in `source_companies`
(same thing as `cmd/ingest -all`, but as a dashboard button instead of a
CLI). Normal session auth, not the internal-trigger secret — this is a
user clicking a button, not a machine caller. One company failing
(rate limit, bad adapter) doesn't stop the rest; each company's result
is reported separately, errors included. `GET /source-companies` lists
every configured company (enabled or not) for an overview of what's
being pulled from. Add a new one with `cmd/ingest -add <platform>
<company-slug>` — there's no "add" endpoint yet, only a manual CLI
step.

## Morning email (Slice 11) — scaffold only, not built yet

`GET /internal/digest/users` exists ahead of the real feature: same auth as `/internal/jobs/process` (`X-Internal-Trigger-Secret` / `HEADHUNTER_API_KEY`, 404 when unset), returns `{"users": [{"user_id", "relevant", "above_threshold", "closing_soon"}, ...]}` for every user with at least one search profile who hasn't paused processing. The counts are always zero for now — the actual per-profile aggregation (relevant/above-threshold/closing-soon-window) hasn't been built. Not wired into an n8n workflow yet; do that once the counts are real.
