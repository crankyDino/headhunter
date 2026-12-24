-- Mirrors supabase/migrations/*.sql for sqlc's type-checking only. This file
-- is never applied to a real database (supabase/migrations/ is the source
-- of truth, applied via api/cmd/migrate) — see ADR-0003. It must be kept in
-- sync whenever a migration changes the schema.
--
-- Table names are bare (not schema-qualified) because the real schema
-- (public for production, staging for tests) is resolved by the live
-- connection's search_path, not hardcoded — see ADR-0003's amendment on
-- schema-level test isolation.

-- Minimal stub of Supabase's auth.users, just enough for sqlc to resolve the
-- foreign key type below. The real table (and its ~30 other columns) lives
-- in the managed Supabase project, not here. auth.users is always
-- explicitly "auth."-qualified: Auth is project-wide, shared by every
-- schema, never duplicated.
create schema if not exists auth;
create table if not exists auth.users (
    id uuid primary key
);

-- Mirrors supabase/migrations/0001_cvs.sql
create table if not exists cvs (
    id              uuid primary key default gen_random_uuid(),
    user_id         uuid not null references auth.users(id) on delete cascade,
    label           text not null,
    is_master       boolean not null default false,
    data            jsonb not null,
    created_at      timestamptz not null default now(),
    updated_at      timestamptz not null default now()
);

-- Mirrors supabase/migrations/0002_roles_and_feed.sql
create type remote_type as enum ('remote', 'hybrid', 'onsite', 'unknown');

-- Mirrors supabase/migrations/0010_role_aliases_and_seed.sql's added column
create table if not exists roles (
    id      uuid primary key default gen_random_uuid(),
    slug    text not null unique,
    label   text not null,
    aliases text[] not null default '{}'
);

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
    integrity_flags text[] not null default '{}', -- see migration 0004
    created_at      timestamptz not null default now(),
    updated_at      timestamptz not null default now()
);

create table if not exists listing_roles (
    listing_id  uuid not null references listings(id) on delete cascade,
    role_id     uuid not null references roles(id) on delete cascade,
    primary key (listing_id, role_id)
);

create table if not exists search_profiles (
    id              uuid primary key default gen_random_uuid(),
    user_id         uuid not null references auth.users(id) on delete cascade,
    name            text not null,
    role_slugs      text[] not null default '{}',
    location        text not null default '',
    remote_types    text[] not null default '{}', -- see migration 0003
    min_salary      integer,
    keywords        text[] not null default '{}',
    exclusions      text[] not null default '{}',
    created_at      timestamptz not null default now(),
    updated_at      timestamptz not null default now()
);

-- Mirrors supabase/migrations/0005_source_companies.sql
create table if not exists source_companies (
    id              uuid primary key default gen_random_uuid(),
    platform        text not null,
    company_slug    text not null,
    enabled         boolean not null default true,
    created_at      timestamptz not null default now()
);

-- Mirrors supabase/migrations/0006_user_settings.sql
create table if not exists user_settings (
    id                  uuid primary key default gen_random_uuid(),
    user_id             uuid not null unique references auth.users(id) on delete cascade,
    processing_paused   boolean not null default false,
    created_at          timestamptz not null default now(),
    updated_at          timestamptz not null default now()
);

-- Mirrors supabase/migrations/0007_consents.sql
create table if not exists consents (
    id              uuid primary key default gen_random_uuid(),
    user_id         uuid not null references auth.users(id) on delete cascade,
    consent_type    text not null,
    granted         boolean not null,
    granted_at      timestamptz,
    revoked_at      timestamptz,
    created_at      timestamptz not null default now(),
    updated_at      timestamptz not null default now(),
    unique (user_id, consent_type)
);

-- Mirrors supabase/migrations/0008_cv_templates.sql
create table if not exists cv_templates (
    id              uuid primary key default gen_random_uuid(),
    user_id         uuid not null references auth.users(id) on delete cascade,
    name            text not null,
    template_type   text not null check (template_type in ('handlebars', 'plain_text')),
    storage_path    text not null,
    created_at      timestamptz not null default now()
);

create type feed_status as enum ('new', 'tailored', 'applied');

-- Mirrors supabase/migrations/0009_user_feed_status.sql's added column
create table if not exists user_feed (
    id                  uuid primary key default gen_random_uuid(),
    user_id             uuid not null references auth.users(id) on delete cascade,
    search_profile_id   uuid not null references search_profiles(id) on delete cascade,
    listing_id          uuid not null references listings(id) on delete cascade,
    salary_flagged      boolean not null default false,
    status              feed_status not null default 'new',
    created_at          timestamptz not null default now()
);

-- Mirrors supabase/migrations/0011_jobs.sql
create type job_type as enum ('score', 'tailor');
create type job_status as enum ('pending', 'running', 'done', 'failed');

create table if not exists jobs (
    id           uuid primary key default gen_random_uuid(),
    user_id      uuid not null references auth.users(id) on delete cascade,
    type         job_type not null,
    payload      jsonb not null,
    status       job_status not null default 'pending',
    result       jsonb,
    error        text,
    created_at   timestamptz not null default now(),
    claimed_at   timestamptz,
    completed_at timestamptz
);
