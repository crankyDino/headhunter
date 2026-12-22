-- 0008_cv_templates.sql
-- CV template metadata. The actual template file lives in Supabase
-- Storage (bucket "cv-templates"); this table is just the pointer +
-- user-facing metadata, same split as every other Storage-backed
-- table in this project. template_type: 'handlebars' (styled, Chromium
-- render) or 'plain_text' (ATS-friendly, no Chromium) — see the spec.
create table if not exists cv_templates (
    id              uuid primary key default gen_random_uuid(),
    user_id         uuid not null references auth.users(id) on delete cascade,
    name            text not null,
    template_type   text not null check (template_type in ('handlebars', 'plain_text')),
    storage_path    text not null,
    created_at      timestamptz not null default now()
);

alter table cv_templates enable row level security;
alter table cv_templates force row level security;

create policy cv_templates_select_own on cv_templates
    for select
    using (user_id = auth.uid());

create policy cv_templates_insert_own on cv_templates
    for insert
    with check (user_id = auth.uid());

create policy cv_templates_delete_own on cv_templates
    for delete
    using (user_id = auth.uid());
