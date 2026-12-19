-- 0002_roles_and_feed.sql
-- Ticket 05: role taxonomy, shared listings, per-user search profiles
-- (multiple feeds per user, listings tagged by role — see spec Round 1/2
-- decisions), and the user_feed table that holds each profile's matches.
--
-- Same bare-table-name convention as 0001_cvs.sql: this file applies
-- unchanged to prod or staging, whichever the connection's search_path
-- (set by api/cmd/migrate) resolves to.

create type remote_type as enum ('remote', 'hybrid', 'onsite', 'unknown');

-- roles: shared taxonomy, not user-owned, not sensitive (job-function
-- labels like "backend-engineer") — readable by anyone, no RLS needed.
create table if not exists roles (
    id      uuid primary key default gen_random_uuid(),
    slug    text not null unique,
    label   text not null
);

-- listings: shared data, one row per distinct job post regardless of how
-- many users' feeds it ends up in (see spec's shared-vs-user-data
-- decision). job_key is the canonical dedup key from domain.JobKey
-- (ticket 10) — the app computes it, not the database.
--
-- No RLS: this isn't personal/sensitive information (public job
-- postings), and the "never shown outside a user's filters" promise is a
-- feed-exposure/product decision mediated by the Go API's relevance
-- filter (domain.EvaluateMatch), not a data-confidentiality one. Flag
-- for review if that changes.
create table if not exists listings (
    id              uuid primary key default gen_random_uuid(),
    source          text not null,
    external_id     text not null,
    job_key         text not null,
    title           text not null,
    company         text not null,
    location        text not null default '',
    remote_type     remote_type not null default 'unknown',
    description     text not null default '',
    salary_min      integer,
    salary_max      integer,
    closing_date    date,
    posted_at       timestamptz,
    url             text not null,
    created_at      timestamptz not null default now(),
    updated_at      timestamptz not null default now(),
    unique (source, external_id)
);

create index if not exists listings_job_key_idx on listings (job_key);

create table if not exists listing_roles (
    listing_id  uuid not null references listings(id) on delete cascade,
    role_id     uuid not null references roles(id) on delete cascade,
    primary key (listing_id, role_id)
);

-- search_profiles: user-owned, same RLS shape as cvs. A user can have
-- several (one feed per profile).
create table if not exists search_profiles (
    id              uuid primary key default gen_random_uuid(),
    user_id         uuid not null references auth.users(id) on delete cascade,
    name            text not null,
    role_slugs      text[] not null default '{}',
    location        text not null default '',
    remote_types    remote_type[] not null default '{}',
    min_salary      integer,
    keywords        text[] not null default '{}',
    exclusions      text[] not null default '{}',
    created_at      timestamptz not null default now(),
    updated_at      timestamptz not null default now()
);

create index if not exists search_profiles_user_id_idx on search_profiles (user_id);

alter table search_profiles enable row level security;
alter table search_profiles force row level security;

create policy search_profiles_select_own on search_profiles
    for select
    using (user_id = auth.uid());

create policy search_profiles_insert_own on search_profiles
    for insert
    with check (user_id = auth.uid());

create policy search_profiles_update_own on search_profiles
    for update
    using (user_id = auth.uid())
    with check (user_id = auth.uid());

create policy search_profiles_delete_own on search_profiles
    for delete
    using (user_id = auth.uid());

-- user_feed: materialized matches per (user, search_profile, listing) —
-- populated by the application's relevance filter (domain.EvaluateMatch),
-- not computed live by a view, since the filter logic (keyword/exclusion
-- substring scanning, the salary "flag don't exclude" rule) doesn't map
-- cleanly onto a cheap SQL predicate. user_id is denormalized from
-- search_profiles for RLS and for cheap per-user queries without a join.
create table if not exists user_feed (
    id                  uuid primary key default gen_random_uuid(),
    user_id             uuid not null references auth.users(id) on delete cascade,
    search_profile_id   uuid not null references search_profiles(id) on delete cascade,
    listing_id          uuid not null references listings(id) on delete cascade,
    salary_flagged      boolean not null default false,
    created_at          timestamptz not null default now(),
    unique (search_profile_id, listing_id)
);

create index if not exists user_feed_user_id_idx on user_feed (user_id);

alter table user_feed enable row level security;
alter table user_feed force row level security;

create policy user_feed_select_own on user_feed
    for select
    using (user_id = auth.uid());

-- No insert/update/delete policies for direct clients: user_feed is
-- populated only by the service role (Go API running the relevance
-- filter), never written to directly by a user.
