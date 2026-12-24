-- 0011_jobs.sql
-- Async job queue for scoring/tailoring: the LLM-backed calls
-- previously ran synchronously inside the HTTP request, blocking the
-- UI on a live agent call. A job row is enqueued instead; cmd/worker
-- claims and runs it; the client polls GET /jobs/{id}.
--
-- Bare table name, same schema-isolation convention as every prior
-- migration — applies unchanged to prod or staging via search_path.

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

create index if not exists jobs_user_id_idx on jobs (user_id);
-- The worker's claim query scans for pending jobs ordered oldest-first;
-- this index makes that a cheap index scan instead of a seq scan as
-- the table grows.
create index if not exists jobs_status_created_at_idx on jobs (status, created_at) where status = 'pending';

alter table jobs enable row level security;
alter table jobs force row level security;

create policy jobs_select_own on jobs
    for select
    using (user_id = auth.uid());

-- No insert/update/delete policies: jobs are only ever written by the
-- Go API (service role, bypasses RLS) and the worker — never directly
-- by a client. A user can only ever read their own job's status.
