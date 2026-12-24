-- Every query here is scoped by user_id explicitly, even though RLS also
-- protects these rows — the Go API connects with the service role, which
-- bypasses RLS (see ADR-0003, AGENTS.md rule 3).
--
-- Table names are bare (not schema-qualified): the connection's
-- search_path decides whether these run against public (production) or
-- staging (tests) — see ADR-0003's amendment on schema-level isolation.

-- name: CreateCV :one
insert into cvs (user_id, label, is_master, data)
values ($1, $2, $3, $4)
returning *;

-- name: GetCVByID :one
select * from cvs
where id = $1 and user_id = $2;

-- name: ListCVsForUser :many
select * from cvs
where user_id = $1
order by is_master desc, created_at asc;

-- name: UpdateCVLabel :one
update cvs
set label = $3, updated_at = now()
where id = $1 and user_id = $2
returning *;

-- name: UpdateCVContent :one
update cvs
set data = $3, updated_at = now()
where id = $1 and user_id = $2
returning *;

-- name: DeleteCV :execrows
delete from cvs
where id = $1 and user_id = $2;

-- name: CountCVsForUser :one
select count(*) from cvs
where user_id = $1;

-- name: UserHasMasterCV :one
select exists(
    select 1 from cvs where user_id = $1 and is_master
);
