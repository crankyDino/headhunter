-- 0001_cvs.sql
-- First user-owned table, to prove the RLS pattern before the rest of the
-- schema (search_profiles, listings, etc. — see spec) follows the same shape.
--
-- Table names are bare (not "public."-qualified) so this file applies
-- unchanged to either the production schema or the staging schema (see
-- ADR-0003's amendment on schema-level test isolation) — the connection's
-- search_path, set by api/cmd/migrate, decides which schema it lands in.
-- auth.users is always explicitly "auth."-qualified because Auth is
-- project-wide, shared by both schemas, never duplicated.

create table if not exists cvs (
    id              uuid primary key default gen_random_uuid(),
    user_id         uuid not null references auth.users(id) on delete cascade,
    label           text not null,
    is_master       boolean not null default false,
    data            jsonb not null,
    created_at      timestamptz not null default now(),
    updated_at      timestamptz not null default now()
);

create index if not exists cvs_user_id_idx on cvs (user_id);

-- At most one master CV per user (enforced in addition to the application-
-- layer cap of 1 master + 4 supplementary = 5 total; see spec Round 2
-- Amendments, CV model decision).
create unique index if not exists cvs_one_master_per_user_idx
    on cvs (user_id)
    where is_master;

alter table cvs enable row level security;
alter table cvs force row level security;

create policy cvs_select_own on cvs
    for select
    using (user_id = auth.uid());

create policy cvs_insert_own on cvs
    for insert
    with check (user_id = auth.uid());

create policy cvs_update_own on cvs
    for update
    using (user_id = auth.uid())
    with check (user_id = auth.uid());

create policy cvs_delete_own on cvs
    for delete
    using (user_id = auth.uid());
