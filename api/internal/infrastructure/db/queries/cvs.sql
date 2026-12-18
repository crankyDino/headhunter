-- Every query here is scoped by user_id explicitly, even though RLS also
-- protects these rows — the Go API connects with the service role, which
-- bypasses RLS (see ADR-0003, AGENTS.md rule 3).

-- name: CreateCV :one
insert into public.cvs (user_id, label, is_master, data)
values ($1, $2, $3, $4)
returning *;

-- name: GetCVByID :one
select * from public.cvs
where id = $1 and user_id = $2;

-- name: ListCVsForUser :many
select * from public.cvs
where user_id = $1
order by is_master desc, created_at asc;

-- name: UpdateCVLabel :one
update public.cvs
set label = $3, updated_at = now()
where id = $1 and user_id = $2
returning *;

-- name: DeleteCV :exec
delete from public.cvs
where id = $1 and user_id = $2;
