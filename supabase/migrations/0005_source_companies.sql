-- 0005_source_companies.sql
-- The configured list of (platform, company_slug) pairs to ingest.
-- Shared config, not user-owned — single-admin v1 (see spec) — no RLS
-- needed, same standing as roles/listings.
create table if not exists source_companies (
    id              uuid primary key default gen_random_uuid(),
    platform        text not null,
    company_slug    text not null,
    enabled         boolean not null default true,
    created_at      timestamptz not null default now(),
    unique (platform, company_slug)
);
