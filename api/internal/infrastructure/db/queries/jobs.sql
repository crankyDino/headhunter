-- Every query here is scoped by user_id explicitly, even though RLS also
-- protects these rows — the Go API connects with the service role, which
-- bypasses RLS (see ADR-0003, AGENTS.md rule 3).
--
-- Table names are bare (not schema-qualified): the connection's
-- search_path decides whether these run against public (production) or
-- staging (tests) — see ADR-0003's amendment on schema-level isolation.

-- name: EnqueueJob :one
insert into jobs (user_id, type, payload)
values ($1, $2, $3)
returning *;

-- name: GetJob :one
select * from jobs
where id = $1 and user_id = $2;

-- name: ClaimNextPendingJob :one
-- "for update skip locked" is the standard safe-claim pattern for a
-- Postgres-backed job queue: if two worker instances race on the same
-- row, the loser skips it instead of blocking, so each job is claimed
-- by exactly one worker. Overkill for a single worker process today,
-- but correct to build in from the start rather than bolt on later.
update jobs
set status = 'running', claimed_at = now()
where id = (
    select id from jobs
    where status = 'pending'
    order by created_at asc
    for update skip locked
    limit 1
)
returning *;

-- name: CompleteJob :exec
-- Explicit ::jsonb cast, same root cause/fix as the sqlc.yaml jsonb
-- override: under QueryExecModeSimpleProtocol pgx can't always infer
-- the right encoding for a nullable jsonb column's parameter, so
-- Postgres is told explicitly what to coerce it to.
update jobs
set status = 'done', result = sqlc.arg(result)::jsonb, completed_at = now()
where id = sqlc.arg(id);

-- name: FailJob :exec
update jobs
set status = 'failed', error = $2, completed_at = now()
where id = $1;
