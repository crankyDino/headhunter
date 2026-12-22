-- 0007_consents.sql
-- Separate, explicit, revocable consent per purpose — distinct from the
-- general ToS-based lawful basis for CVs/preferences. v1's only
-- consent_type is 'auto_apply' (not built yet, deferred to v1.1), but
-- the mechanism is built now so "consent re-checked at submit time"
-- has something real to check against once auto-apply exists.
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

alter table consents enable row level security;
alter table consents force row level security;

create policy consents_select_own on consents
    for select
    using (user_id = auth.uid());

create policy consents_insert_own on consents
    for insert
    with check (user_id = auth.uid());

create policy consents_update_own on consents
    for update
    using (user_id = auth.uid())
    with check (user_id = auth.uid());
