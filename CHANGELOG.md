# Changelog

Project-specific changes live here, not in the host's system changelog
(that one tracks infra/install changes on the box this runs on — see
`/opt/data/system-changelog.md` for that, unrelated to this repo).

One entry per merged PR. Dates are the merge date (UTC).

## 2026-12-30

- **#PENDING-D** Found and fixed the actual "why is there no logging"
  gap: every HTTP handler's fallback 500 path (16 files, ~22 call
  sites) silently discarded the real error — never logged it
  server-side, never surfaced it anywhere — before returning a generic
  "internal error" to the client. One handler (`updateFeedStatusHandler`)
  was worse: it leaked the raw error text into the response body
  instead. Added a shared `writeInternalError` helper (logs via
  `log.Printf`, then writes the generic response) and routed every
  call site through it. Net effect: any future 500 on this app will
  now actually show up in Render's logs with the real underlying
  error, instead of showing nothing.

- **#36** Found and fixed the root cause of recurring "relation
  does not exist" errors (CI schema-drift flakiness, live 500s on
  ordinary GET endpoints): `DATABASE_URL` was pointed at Supabase's
  Supavisor pooler in **transaction mode** (port 6543), which silently
  drops session-level state — including our `SET search_path` — between
  transactions. Reproduced a 30% query failure rate under realistic
  concurrency on 6543, 0% on **session mode** (port 5432), same code.
  Fixed in `.env`/docs; **the live Render `DATABASE_URL` and the GitHub
  Actions `DATABASE_URL` secret still need the same port change — code
  can't do that part, only the dashboard/secrets settings can.** See
  `db/pool.go`'s doc comment for the full writeup.

- **#35** Two new ATS adapters: `adp-myjobs` (myjobs.adp.com,
  two-call orgoid-then-list dance) and `adp-workforcenow`
  (workforcenow.adp.com, a different API/schema despite the shared
  "ADP" name — company slug is a composite `cid:ccId` since one
  tenant can have several career centers under one `cid`). Both
  public, unauthenticated, vendor-exposed endpoints, same standing as
  Greenhouse/Lever/Ashby/Workable. Verified against real live boards
  (PepsiCo Beverages North America on myjobs, Klipboard's SA/Kenya
  career center on Workforce Now) via env-gated live tests, same
  pattern the other four adapters already use.
- **#34** `POST /ingest` + `GET /source-companies`: ingest every
  enabled source company via a dashboard button instead of only
  `cmd/ingest -all` from a shell. Normal session auth, not the
  internal-trigger secret — this is a user clicking a button, not a
  machine caller. One company failing doesn't stop the rest; each
  company's result (stored/flagged/error) is reported separately.
- **#34** Fixed a navigation bug: `/` was hardcoded to the login
  form regardless of session state, so the logo/footer links always
  bounced a logged-in user back to a bare login page. Moved the form
  to `/login` (which itself redirects to `/` if already signed in),
  made `/` the real dashboard (profiles overview, sources overview,
  "Pull now" button wired to the new `/ingest`), and moved the
  header/footer into the root layout so nav + a flush-bottom footer
  are present on every route, not just the authenticated group.

## 2026-12-28

- **#33** Search profile edit: `/profiles` now has Edit/Delete per
  profile (backend `PATCH`/`DELETE /search-profiles/{id}` already
  existed, frontend never called either). Also added the missing
  remote-type/min-salary/keywords/exclusions fields to the create
  form itself — without them, edit would've had nothing to edit on
  those fields either, since create never set them.
- **#32** Terms-of-use footer/page (informal DPA disclosure, since
  this is a personal/self-hosted tool, not a product — see PLAN.md's
  amended Risk 1), dashboard logo now links home, and a scaffold for
  Slice 11 (morning email): `GET /internal/digest/users` lists users
  eligible for a digest (has a search profile, not paused), always
  returning zeroed counts until the real per-profile aggregation is
  built. Same shared-secret auth as `/internal/jobs/process`.
- **#31** Taxonomy Tier 1 missed common synonyms ("developer" vs
  "engineer") — `NO TAXONOMY MATCH` on inputs like the UI's own
  placeholder text. Added `Developer`/other synonym aliases
  (`0012_role_developer_synonyms.sql`, additive — appends via
  `array_agg(distinct ...)`, doesn't overwrite hand-added aliases) and
  fixed the misleading placeholder. Also adds a `migrate-prod` CI job
  that runs `cmd/migrate` against the `prod` schema on every push to
  `master`, replacing the manual step. Known gap: it races Render's
  own deploy webhook (both fire off the same push, no ordering
  guarantee) — every migration so far is additive, so the realistic
  worst case is a few seconds of failed requests on a feature needing
  a not-yet-applied column, not data loss. `cmd/migrate` is
  idempotent either way.
- **#27** `render.yaml`: `headhunter-api`/`headhunter-web` switched to
  the `free` compute plan (`starter` requires a card on file).
- **#26** Scheduler-triggered job-queue drain: new
  `POST /internal/jobs/process?limit=N` claims and runs up to N
  pending scoring/tailoring jobs per call (default 5, max 20, ~20s
  claim budget). It's authenticated by an `X-Internal-Trigger-Secret`
  shared secret (`HEADHUNTER_API_KEY`) and disabled (404) when
  that's unset. The claim-and-run logic moved out of `cmd/worker`
  into `application/jobs.Processor`, which both paths now share.
  `headhunter-worker` is parked (commented out) in `render.yaml`.

## 2026-12-25

- **#24** Async job queue for scoring and tailoring. `POST .../score`
  and `.../tailor` now return `202 {job_id}` immediately instead of
  blocking the request on a live LLM call; `GET /jobs/{id}` polls the
  result. New `cmd/worker` process claims and runs jobs against the
  real Hermes API. Postgres-backed queue (`jobs` table, `FOR UPDATE
  SKIP LOCKED` claiming).
- **#25** (open, not yet merged) Render deployment: `api/Dockerfile`,
  `api/Dockerfile.worker`, `web/Dockerfile`, `render.yaml` Blueprint
  for all three services.

## 2026-12-24

- **#23** Role-mapping preview, CV content entry (`PATCH
  /cvs/{id}/content`, `POST /cvs` now accepts full content), roles
  suggest/list UI wiring.
- **#22** CV tailoring: reorders/rewords an existing CV to match a
  listing — never invents experience.
- **#21** Role taxonomy Tier 1 (seeded roles + aliases, auto-tagging
  on ingest), CI secrets wired to real DB/Supabase, CI Chromium fix
  (workers job).
- **#20** Real login working end to end: JWKS auth, CORS, a frontend
  `fetch` binding fix, tactile UI pass.
- **#19** Manual feed status: `PATCH /feed/{id}/status`.

## 2026-12-23 and earlier

- **#18** Frontend scaffold: SvelteKit + Tailwind + Supabase Auth,
  login/profiles pages.
- **#17** CV rendering: `GET /cv-templates/{id}/render?cv_id=X`.
- **#16** Alignment scoring: `POST
  /cvs/{cv_id}/listings/{listing_id}/score` (sync at the time — see
  #24 for the async rework).
- **#15** CV template upload: `POST /cv-templates` via Supabase
  Storage.
- **#14** Consent recording: `POST /me/consents/{type}/grant|revoke`.
- **#13** Pause processing: `GET/PATCH /me/settings` (GDPR Art.21,
  POPIA s71).
- **#12** Hard-delete account: `DELETE /me` (GDPR Art.17, POPIA s24).
- **#11** Data export right: `GET /me/export` (GDPR Art.15/20, POPIA
  s23).
- **#10** `GET /search-profiles/{id}/feed`.
- **#9** Feed population: `EvaluateMatch` against real listings.
- **#8** Configured company list: `source_companies` +
  `cmd/ingest -add/-all`.
- **#7** Source registry + `cmd/ingest` manual trigger CLI.
- **#6** Lever, Ashby, Workable source adapters.
- **#5** Ticket 08: ingestion use case, listing repository, end-to-end
  proof.
- **#4** Ingestion rollout order + Greenhouse source adapter.
- **#3** SearchProfile vertical slice: repository, mediator, HTTP
  CRUD.
- **#2** Ticket 05: roles/listings/search-profiles schema + relevance
  filter.
- **#1** CV vertical slice: repository, mediator, HTTP API, JWT auth.
