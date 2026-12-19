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
