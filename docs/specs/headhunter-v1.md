# Headhunter — v1 Spec

Status: in progress. This is the accepted spec, kept here as the knowledge-base copy; working tickets live in `.scratch/headhunter-v1/issues/` until closed.

**Superseded by ADR:** the DB testing approach described below (native Postgres + `auth` schema shim) is superseded by [ADR-0003](../adr/0003-sqlc-and-managed-supabase.md) — no local Postgres; tests connect to the real managed Supabase project via `DATABASE_URL`, and `sqlc` + `pgx/v5` generate all query code.

## Problem Statement

Ashley (and other self-hosted users) spend significant manual time searching multiple job boards, judging whether each listing is worth pursuing, tailoring a CV per application, and tracking what was sent where. The volume of relevant listings and the repetitive tailoring work outweigh the time available to do it by hand, and un-tailored, late, or missed applications cost opportunities.

## Solution

A self-hosted, multi-user web app where each user defines one or more job-search profiles (role, location, salary, keywords, exclusions). Listings are collected once (shared), tagged by role, and fanned out into each user's per-profile feed. An AI agent (BMO, via the `/hiring-manager` skill) scores feed listings against the user's CV versions, and tailors a CV to a chosen listing on demand. Users primarily apply manually, using the provided apply link and a downloaded tailored PDF; automatic submission is an explicit opt-in, added after the manual flow is solid, on sites whose terms permit it. A daily email summarizes each user's counts. All data is isolated per user under RLS, with POPIA/GDPR-compliant handling of CVs, consent and deletion.

## User Stories

1. As a user, I want to sign up and log in with email or OAuth, so that my data is private to my account.
2. As a user, I want to create multiple named search profiles (e.g. "Backend Go roles", "DevOps contracts"), each with its own role target, location, remote/hybrid preference, minimum salary, keywords and exclusions, so that I can run several distinct job searches at once.
3. As a user, I want each search profile to have its own feed and its own daily-email counts, so that unrelated searches don't blur together.
4. As a user, I want listings outside any of my profiles' filters to never appear in my feed, never be scored, and never be counted in my email, so that I'm not shown or billed attention for irrelevant noise.
5. As a user, I want to pin one CV as my master CV and store up to 4 supplementary CV versions (5 total), so that the agent tailors from one authoritative base while pulling extra material from the others instead of guessing which CV to use.
6. As a user, I want each feed listing to show an alignment score, the best-matching CV, salary, closing date, posting age, location, source and status, so that I can triage quickly.
7. As a user, I want the agent to show keyword gaps and suggested edits alongside the score, so that I understand why a listing scored the way it did.
8. As a user, I want to choose between a Handlebars (styled) template and a plain-text outline template when uploading my own CV template, so that I can either keep my personal design or get a no-frills, maximally ATS-parseable output.
9. As a user, I want a tailored CV rendered only when I download or submit it, so that the system doesn't store generated files I never use.
10. As a user, I want the tailored CV to only reorder or reword my real experience, never invent anything, so that I can trust what gets sent in my name.
11. As a user, I want an apply link and a one-click CV download for every listing, so that manual applying is fast even without auto-apply.
12. As a user, I want to mark a listing "applied" myself, so that my tracked status reflects reality even when I apply outside the app.
13. As a user, I want to opt in separately and explicitly to auto-apply, so that my CV is never submitted to a third party without my direct consent.
14. As a user with auto-apply enabled, I want the system to re-check my consent at the moment of submission (not just when the job was queued), so that revoking consent takes effect immediately.
15. As a user, when auto-apply fails or isn't supported on a site, I want to see the reason, the apply link, and a downloadable tailored CV, so that I always have a manual fallback and I'm never left wondering what happened.
16. As a user, I want a daily morning email with the count of relevant listings, the count above my threshold, and the count closing soon, with a threshold, closing window and send time I control, so that I get a digest instead of having to check the app constantly.
17. As a user, I want to opt out of the daily email at any time, so that I'm not forced into a notification I don't want.
18. As a user, I want to download all my personal data as JSON plus my rendered CVs, so that I can exercise my data-portability rights.
19. As a user, I want to edit any of my stored data in-app, so that corrections don't require contacting support.
20. As a user, I want to delete my account and have every row, storage object, queue job and Vault secret tied to me hard-deleted within 30 days (including on backup rotation), so that my data is actually gone.
21. As a user, I want to pause all processing (scoring, email, auto-apply) without deleting my account, so that I can step back from the search temporarily.
22. As a user, I want to be warned if my uploaded CV contains special personal information (ID number, race/EE status, health, religion, criminal record) and be offered an option to strip it, so that sensitive data isn't stored or sent to the LLM without my knowledge.
23. As a user who insists on keeping EE status, I want it stored only with my explicit separate consent and never sent to the LLM, so that I control that risk deliberately.
24. As a user, I want reference contact details in my CV to be optional, never scraped from anywhere, and used only to render my CV, so that third parties' information isn't repurposed.
25. As an administrator (Ashley), I want an audit log of admin access to user data and of all export/delete requests, so that there's accountability over sensitive operations.
26. As an administrator, I want MFA required for admin accounts, so that the most powerful accounts have the strongest protection.
27. As a job-site operator, I want the scraper/adapter to respect my site's robots.txt and rate limits and prefer an official API or feed when one exists, so that Headhunter doesn't behave like an abusive bot.
28. As a user, I want listings tagged by job role/position (not just matched by raw keyword), so that my profile's feed reflects the kind of role I'm actually looking for, even across differently worded titles.
29. As a user with a free-text target role, I want the system to map it to the nearest taxonomy role(s) and show me the mapping so I can confirm it, so that I'm not silently misfiled into the wrong feed.
30. As a user, I want my queued auto-apply job to use my stored job-site credentials only transiently inside the worker run, never logged, and deleted the moment I turn auto-apply off, so that my credentials aren't a standing liability.
31. As a user, I want the agent to never send my contact details or special personal information to the LLM, so that third-party model providers see only what scoring/tailoring actually needs.
32. As a user, I want my inactive account to get a warning email at 12 months and deletion at 13 months of inactivity, so that stale accounts don't persist indefinitely.
33. As a user, I want scraped listings to be purged 90 days after their closing date, so that stale shared data doesn't accumulate.
34. As a developer/operator, I want logs to contain no CV content, credentials or tokens (user_id only), retained 30 days, so that logs themselves are not a compliance risk.
35. As Ashley, I want the whole system to run lightly on the homelab (one shared headless Chromium instance, per-user rate limits on scoring and rendering), so that the LXC's limited RAM/disk isn't exhausted.

## Implementation Decisions

- **Monorepo layout:** `/web` (Svelte + TypeScript + Tailwind, built with Bun — swapped from Angular per Ashley's decision; Go backend and Bun/TS workers are unaffected), `/api` (Go), `/workers` (Bun/TS: scraping/ingestion, auto-apply via Playwright, CV rendering via Handlebars + headless Chromium → PDF), `/supabase` (migrations, RLS policies). Managed Supabase instance (EU region, confirmed) — no local Supabase; local/dev tests run against native Postgres with a minimal `auth` schema shim (`auth.users`, `auth.uid()` reading a JWT claim setting, roles `anon`/`authenticated`/`service_role`), with a smoke test applying migrations to a dedicated staging Supabase project before release.
- **Auth:** Supabase Auth (email + Google OAuth, confirmed), MFA available for users, required for admin accounts. A single admin account (Ashley) for v1; multi-admin support is deferred, not designed against. Go verifies Supabase JWTs (JWKS) and puts `userID` in request context.
- **Service-role scoping:** Go and workers use the service role key (bypasses RLS) and MUST filter every query by `userID` explicitly. The repository layer's API shape makes it structurally hard to query without a `userID` parameter (e.g. every repo method requires it as the first argument).
- **Workers have no direct DB access.** They receive jobs and submit results only through the Go API or the Postgres-backed queue, which workers reach only via the API client, not direct SQL.
- **Multiple feeds per user — search profiles:** new `search_profiles` table (user_id, name, target role input, location, remote/hybrid, min salary, keywords, exclusions, threshold, active). `user_feed` is keyed `(user_id, search_profile_id, listing_id)`. Scoring, dashboard and email counts are all per profile; a listing matching 2+ profiles for the same user counts once toward that user's email total.
- **Listing role tagging (shared, done once, no user data involved):**
  1. `roles` taxonomy table (slug, name, parent, aliases) + `listing_roles` (listing_id, role_id, confidence, method).
  2. Tier 1: deterministic normalized-title + alias match.
  3. Tier 2: pgvector embedding of title+summary vs role descriptions, threshold-gated.
  4. Tier 3: LLM fallback only for listings tiers 1–2 can't place; LLM sees listing text only (no user data).
  5. A user's free-text target role is mapped to nearest taxonomy role(s) at profile-save time, shown back to the user for confirmation.
- **Users never read the shared `listings` table directly** — only through their `user_feed` (a view/join scoped to their profiles). This structurally enforces "never show/score/count outside a user's filters."
- **CV data model:** stored as structured JSONB, not files. Schema has no fields for ID number, race/EE status, health, religion, criminal record. Upload flow scans text for these patterns and offers to strip them. EE status, if a user insists, is stored only behind a separate explicit consent flag and is excluded from every payload sent to the LLM regardless of that flag. Reference contact details are optional fields used only for CV rendering, never scraped, never sent elsewhere.
- **Strip-before-LLM:** a single `StripForLLM(cv)` function (and its SQL/query-side equivalent for listings' recruiter contact info) is the one chokepoint every LLM-bound payload passes through. No other code path is allowed to build an LLM payload directly from raw CV/listing records.
- **Queue:** Postgres-backed `jobs` table using `FOR UPDATE SKIP LOCKED` claims, retry with backoff, dead-letter after N attempts, per-user rate limiting for scoring and rendering jobs, every job payload carries `user_id`.
- **Scoring/tailoring via BMO:** Go calls Hermes's local API (`127.0.0.1:8642`) through a narrow, swappable `Agent` adapter interface (so the transport can change without touching callers). The `/hiring-manager` skill is ported into Hermes's skills. Scoring runs only against feed-scoped listings. Tailoring is reorder/reword only of existing CV data — no invented experience, no added employers/skills/degrees.
- **Rendering:** Handlebars templates (uploaded to Supabase Storage) are filled from CV JSONB and rendered via headless Chromium → PDF, on demand (download or submit) only — never pre-rendered or stored ahead of use. One shared Chromium instance, queued, to respect the homelab's resource limits. Templates are treated as untrusted input (sandboxed render: no network access, no remote resource loading).
- **Sources / ingestion** (supersedes a plain scraper): a `Source` adapter interface behind which multiple ingestion strategies plug in:
  1. Official/aggregator job-board APIs or feeds where available (preferred, fully testable, no browser needed).
  2. Email job-alert parsing (user's own LinkedIn/Indeed/Careers24 alert emails parsed by Go).
  3. "Add by URL / paste" — user supplies a link or raw text; Go extracts/normalizes it. This is also the practical apply-research route for LinkedIn and Indeed, whose robots.txt and ToS prohibit automated scraping (confirmed by checking robots.txt directly).
  4. A Playwright scraper adapter, used only for sources whose robots.txt/ToS confirmably allow it. Careers24's robots.txt blocks a named list of crawlers with `Disallow: /`; the generic (`*`) rule and the ToS still need a full read before deciding if/how it can be used.
  Every adapter runs listings through the integrity/injection gate below before anything downstream sees them.
- **Listing integrity gate:** before a scraped/pasted/emailed listing is stored or scored, it passes a deterministic gate that strips hidden text/invisible characters and flags instruction-shaped lines (prompt-injection defense), borrowing the approach — not the code — from the `ai-job-search-dev/ai-job-search` project's `posting_guard.py`. Flagged listings are stored with a flag and surfaced to the user rather than silently dropped or blindly trusted.
- **Dedup:** a canonical job key (normalized company + title slug, extended with a content hash as a fallback) identifies the same listing seen via multiple sources/adapters, borrowing the idea from that project's `job_key.py`.
- **Manual apply (core v1 path):** every feed item carries an apply URL (if known) and a render-on-demand tailored CV download. The user can mark a listing "applied" themselves at any time, independent of auto-apply.
- **Auto-apply (v1.1, after manual apply is solid):** only for a user with active, explicit, separately-revocable consent, checked both when the job is queued and again immediately before submission. Job-site credentials live in Supabase Vault, decrypted only transiently inside the worker process, never logged, deleted the moment auto-apply is disabled. On any failure (CAPTCHA, unsupported flow, changed DOM, consent withdrawn), the job always resolves to status `manual` with a reason, apply link, and CV download — never a silent failure. Idempotent: never double-submits to the same listing. Dry-run is the default outside production. Prototyped first on exactly one site confirmed to permit it.
- **Privacy/data-subject endpoints:** export (JSON + rendered CVs), in-app correction (standard CRUD), account deletion (hard delete across DB, storage, Vault secrets and queue — no soft-delete for personal data — within 30 days, survives backup rotation), pause-processing (skips scoring/email/auto-apply without deleting the account), consent grant/withdraw with history (withdrawing auto-apply consent also deletes stored credentials).
- **Retention jobs:** scraped listings purged 90 days post-closing-date; inactive-account warning at 12 months, deletion at 13; application/tailored-CV payloads kept until user- or account-deleted; logs capped at 30 days and contain only `user_id`, never CV content/credentials/tokens.
- **Morning email:** Go exposes a per-user payload endpoint (one user at a time, never a bulk cross-user payload) that n8n loops over, respecting each user's threshold, closing window, send time (converted to their timezone) and opt-out/pause state.
- **Security:** TLS end-to-end (Cloudflare tunnel, dedicated subdomain for Headhunter only), encryption at rest (Supabase default), service role key server-side only (frontend uses anon key + user JWT), admin access and all export/delete requests audit-logged, encrypted backups with restore re-applying pending deletions.
- **LLM provider:** flagged as a launch blocker, not solved by this spec — Hermes currently runs via a Claude subscription (Agent SDK), which likely doesn't meet the brief's "DPA, no training on API data" requirement for real users' CVs. Development proceeds with synthetic CV fixtures; before any real user's CV reaches the LLM, the provider/plan must be revisited.

## Testing Decisions

- TDD throughout: one failing test per behavior, run and watched to fail for the right reason, then minimal code, then refactor. Vertical tracer-bullet slices (one end-to-end behavior per cycle), never a batch of tests followed by a batch of implementation.
- Mocks are used only at true external edges: the LLM, target job sites, and the email provider. Postgres, RLS, and the queue run for real (native Postgres + auth shim locally; real managed Supabase in a staging smoke test).
- **Cross-cutting invariant suite** (written early, runs on every commit, never regresses):
  1. Isolation — two test users, every user-owned table/route/job type: A can never read, write, score, tailor or email using B's data.
  2. Service-role scoping — every repository method requires `userID`; a reflection/lint test enumerates repo methods to catch one that doesn't.
  3. LLM payload firewall — golden/fuzz tests assert payloads sent to the LLM never contain contact details or special personal information, using SA-realistic CV fixtures (ID-number pattern, phone formats, etc.).
  4. No-secret logging — canary strings planted in CV/credential/token inputs during integration tests must never appear in captured logs.
  5. Consent at submit time — revoking auto-apply consent after a job is queued but before it runs blocks the submission.
  6. Hard delete — after account deletion, a sweep across every table, storage bucket and queue finds zero rows for that user_id.
  7. Feed gate — listings outside a user's search-profile filters are never scored, shown, or counted for that profile/user.
  8. No invented experience — tailored CV output is validated as a subset/reorder/reword of the source CV's facts (employers, titles, dates, skills); any addition not present in source data fails the test.
  9. Never fail silently — every auto-apply failure path resolves to a reason + apply link + downloadable CV, asserted for each known failure mode (CAPTCHA, unsupported, DOM change, consent revoked).
- Per-layer testing: pgTAP (and Go integration tests using a user JWT role) for RLS; Go table-driven tests for the relevance filter, strip-before-LLM, queue claim semantics, job-key dedup, and the integrity gate; `bun test` + Playwright-against-local-fixture-servers for ingestion adapters and the render worker (never against live job sites in CI); Vitest + Playwright e2e for the Svelte dashboard; an OpenAPI-driven contract test between Go and the generated TS client so drift fails a test rather than surfacing at runtime.
- Prior-art reference for test shape: the integrity-gate and job-key dedup tests should mirror the kind of fixture-driven, adversarial-input testing used by `ai-job-search-dev/ai-job-search`'s `posting_guard.py`/`job_key.py`, reimplemented locally rather than imported.

## Out of Scope

- Cover letter generation (possible v2, same template approach).
- Interview scheduling and tracking employer replies.
- Teams/organisations, shared CVs, recruiter accounts.
- Billing/subscriptions.
- Mobile app.
- Users under 18.
- Auto-apply at initial launch (ships as v1.1 after manual apply is proven).
- Any direct scraping of LinkedIn or Indeed (robots.txt/ToS prohibit it); Careers24 scraping pending a full ToS/robots review.
- Adopting or forking the `ai-job-search-dev/ai-job-search` project as a base — it's a single-user, file-based, Claude-Code-terminal workflow with no multi-user isolation or compliance handling; only specific patterns (integrity gate, job key, fit-evaluation framework, drafter/reviewer validation, PDF-verification idea) are being reimplemented, not its code.

## Further Notes

- Compliance documents (privacy notice, ToS, RoPA, DPIA, PAIA manual, Information Officer registration, breach runbook) and the job-site ToS/robots review are a parallel, non-code track that gates real users going live; they don't block early engineering slices (schema, auth, CV model, relevance filter).
- Suggested build order: foundations + test harness → schema/RLS → Go API/JWT → CV model/strip-before-LLM → roles taxonomy + search profiles + feed → queue → one source adapter (API or email-alert, not a scraper) → scoring via BMO → dashboard → templates/tailoring/render → manual apply → privacy endpoints → morning email → hardening → (v1.1) auto-apply.
- Null-salary matching: resolved — a listing with no salary is included in a profile's feed but flagged, never silently excluded.

## Round 2 Amendments (grilling session, after /wayfinder)

### Decisions confirmed
- **Frontend swapped Angular → Svelte.** Go backend and Bun/TS workers (ingestion, auto-apply, rendering) are unaffected; this was a frontend-only change, not a broader shift of orchestration into n8n.
- **n8n stays scoped to the morning email only**, as in the original brief. No custom Go mailer is being built — not worth the deliverability burden for one daily digest (see Mailer decision below).
- **OAuth:** Google, confirmed.
- **Admin model:** single admin account (Ashley) for v1.
- **Email counts, confirmed definitions:** "relevant" = everything in a search profile's feed (passed filters); "above threshold" = feed items with alignment score ≥ the profile's threshold.
- **Closing-soon window:** 7-day default, user-overridable per search profile; the underlying `closing_date` is sourced immutably from the listing and is never user-editable.
- **CV model — master + supplementary, not auto-best-pick:** a user pins exactly one CV as their **master CV**; up to 4 additional CVs are supplementary. Tailoring uses the master CV as the base (identity, core narrative) and pulls supplementary material (extra skills/projects/roles) from the other CVs only where it helps fit a listing. Cap: 4 supplementary + 1 master = 5 total per user. This replaces the earlier "score every CV, pick the highest" idea.
- **CV templates — two types:** `cv_templates.template_type` is `handlebars` (styled render via Chromium) or `plain_text` (ATS-friendly outline, skips the Chromium render path). Both fill from the same CV JSONB + tailoring pipeline. Upload size/format cap applies to both (e.g. 2MB, `.hbs`/`.html` or `.txt`/plain template syntax).
- **Remote/hybrid matching:** a controlled enum on listings (`remote` / `hybrid` / `onsite` / `unknown`), normalized by each ingestion adapter; a listing an adapter can't classify gets `unknown` and is still shown, flagged rather than dropped. The enum's values are intended to live in a DB-managed table (same pattern as the roles taxonomy), not hardcoded, so it can be extended without a deploy.
- **Status transitions:** strict state machine for agent-driven changes (e.g. `new → tailored → applied`), but the user can manually override a listing to any status at any time — the tracker reflects reality, it doesn't enforce a workflow on the user.
- **Mailer, modular:** one `Mailer` interface in Go backing n8n's send step, implemented once against standard SMTP (host/port/auth/TLS from config) so a transactional provider (Resend, default) or a self-hosted relay are both just config, not separate code paths. **Self-hosting the outbound SMTP server itself is paused/declined**: the setup is cheap, but reliable deliverability (SPF/DKIM/DMARC, reverse-DNS/PTR matching the sending host, IP reputation, port-25 blocking common on non-datacenter IPs) is an ongoing operational burden disproportionate to sending one daily digest. Default to the provider; the self-hosted path stays wired but unused unless revisited later.

### Research findings
- **Adzuna ZA coverage — confirmed.** Adzuna's official API/SDK lists `za` as a supported country code alongside `gb, us, au, de, ...`. Adzuna is the first candidate `Source` adapter for South African listings.
- **Careers24 scraping legality — still open.** robots.txt blocks only a named list of crawlers (Scrapy, Yandex, Baiduspider, etc.) with no blanket `Disallow: /`, so a generic UA isn't blocked by robots.txt itself. The reachable Jobseeker Terms page says nothing about scraping/automated access (it governs profile uploads, not site access). Careers24's general Terms of Use / Recruiter Terms (a separate document) haven't been read yet and are where a scraping clause would typically live — this stays an open item before building a Careers24 adapter.
- **ATS-platform mapping for the extended target list** (Greenhouse, Lever, Workable + GitLab, Automattic, Zapier, HubSpot, Atlassian, Twilio, Dropbox, Cloudflare, Mozilla, Canva, Buffer, Deel, Remote, Aha!, Wikimedia Foundation, Doist): live-tested against public, unauthenticated job-board APIs.
  - **Confirmed on Greenhouse** (`boards-api.greenhouse.io/v1/boards/<slug>/jobs`, HTTP 200 with real data): GitLab, Twilio, Dropbox, Cloudflare, Remote, Mozilla, Aha!, Wikimedia.
  - **Not resolved** (404 on Greenhouse and Lever with guessed slugs; SmartRecruiters returned a false-positive 200 with empty results even for a made-up company, so that check doesn't count as evidence): Zapier, HubSpot, Canva, Deel, Atlassian, Automattic, Buffer, Doist. These need a real look at each company's careers page to fingerprint the actual ATS (likely Workable, Ashby, SmartRecruiters, or fully custom) before an adapter can be written.
  - **Architecture consequence:** build ingestion as **one adapter per ATS platform** (Greenhouse, Lever, and whichever covers the unresolved group), not one per company — each ATS adapter then covers every company on that platform for free. This is a better-leveraged v1 source than any single-site scraper, including Careers24.

### Ingestion rollout order (decided 2026-12-19)

**Open now — build these first, ATS-adapter pattern, one adapter per platform:**
- **Greenhouse** — `boards-api.greenhouse.io/v1/boards/<slug>/jobs`. Confirmed live: GitLab, Twilio, Dropbox, Cloudflare, Remote, Mozilla, Aha!, Wikimedia.
- **Lever** — `api.lever.co/v0/postings/<slug>?mode=json`. Confirmed live: `syw.com` (HTTP 200, real postings).
- **Ashby** — `api.ashbyhq.com/posting-api/job-board/<slug>`. Confirmed live: Zapier.
- **Workable** — `apply.workable.com/api/v1/widget/accounts/<slug>`. Confirmed live: `starling-bank` (HTTP 200, real postings with `telecommuting`/location/date fields).

All four are public, unauthenticated, vendor-documented widget/API endpoints that exist specifically so a company's careers page (and anyone else) can pull its own listing data — this is "prefer APIs over scraping" in its purest form, not a ToS gray area. Building the ingestion adapter interface and the first worker end to end against these four, starting with Greenhouse (most companies confirmed, simplest shape).

**Deferred — revisit later, each for a different reason, not ticketed yet:**
- **LinkedIn, Indeed** — robots.txt/ToS explicitly prohibit automated access. Excluded, not just delayed; only viable route is "add by URL/paste" or the user's own email alert parsing (already in the Sources/ingestion adapter list above).
- **Careers24** — robots.txt blocks only a named crawler list (no blanket `Disallow: /`), but the general Terms of Use/Recruiter Terms (where a scraping clause would live) haven't been read yet. Also likely multi-tenant (HR reps self-posting could mean per-listing ATS variation underneath, not one site-wide answer). Needs that ToS read before any adapter work starts.
- **HubSpot, Canva, Deel, Atlassian, Automattic, Buffer, Doist** — ATS unresolved; all load their job boards via client-side JS, so static fetch/curl can't fingerprint them (no headless browser on this host). Revisit if/when that constraint changes, or by asking the companies' own public API docs directly rather than reverse-engineering the careers page.

### Still open (fog, not yet ticketed)
- **ATS fingerprinting, round 2 — confirmed Ashby.** Static-HTML inspection (not just slug-guessing) found Zapier runs on **Ashby**, with a working public API (`api.ashbyhq.com/posting-api/job-board/<slug>`) — a 4th adapter candidate alongside Greenhouse/Lever. HubSpot's raw HTML contained a `greenhouse.io` reference but the real Greenhouse slug 404s, so that lead was a false positive; still unresolved. Canva, Deel, Atlassian, Automattic, Buffer, Doist all load their job boards via client-side JavaScript — a plain HTTP fetch only returns the page shell, not the ATS links, so these need a real rendered browser (not available on this host) to inspect network calls. **Phase 2 roadmap item:** redo ATS fingerprinting for these 7 with a headless-browser pass once one is available. Not blocking — Greenhouse (8 companies) + Ashby (Zapier) already give the first adapter build real multi-company coverage.
- **Design implication confirmed:** a company's careers page is not a reliable proxy for "the site's ATS" — Zapier's own domain redirects to Ashby, not something hosted at zapier.com. Fingerprinting must be done per company explicitly, never assumed from a parent site, and the same applies in reverse: a multi-tenant job board that lets HR reps self-post (e.g. Careers24) can plausibly have per-listing ATS/provider variation underneath, so ingestion there needs a per-listing source check, not a single assumed pipeline.
- Careers24 general Terms of Use / Recruiter Terms review, to settle whether any scraping is permissible there at all.
- Exact plain-text template syntax/engine (still Handlebars variables rendered as text, or a separate lightweight templating approach) — functionally decided (two `template_type`s) but not yet specified at the implementation level.
