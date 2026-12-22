-- 0006_user_settings.sql
-- Per-user settings, starting with processing_paused — the spec's
-- objection/restriction right (GDPR Art. 21, POPIA s71): pause all
-- processing (scoring, email, auto-apply) without deleting the account.
-- Same RLS shape as cvs/search_profiles.
create table if not exists user_settings (
    id                  uuid primary key default gen_random_uuid(),
    user_id             uuid not null unique references auth.users(id) on delete cascade,
    processing_paused   boolean not null default false,
    created_at          timestamptz not null default now(),
    updated_at          timestamptz not null default now()
);

alter table user_settings enable row level security;
alter table user_settings force row level security;

create policy user_settings_select_own on user_settings
    for select
    using (user_id = auth.uid());

create policy user_settings_insert_own on user_settings
    for insert
    with check (user_id = auth.uid());

create policy user_settings_update_own on user_settings
    for update
    using (user_id = auth.uid())
    with check (user_id = auth.uid());
