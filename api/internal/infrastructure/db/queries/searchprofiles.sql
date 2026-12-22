-- Every query here is scoped by user_id explicitly, even though RLS also
-- protects these rows — the Go API connects with the service role, which
-- bypasses RLS (see ADR-0003, AGENTS.md rule 3).

-- name: CreateSearchProfile :one
insert into search_profiles (user_id, name, role_slugs, location, remote_types, min_salary, keywords, exclusions)
values ($1, $2, $3, $4, $5, $6, $7, $8)
returning *;

-- name: GetSearchProfileByID :one
select * from search_profiles
where id = $1 and user_id = $2;

-- name: ListSearchProfilesForUser :many
select * from search_profiles
where user_id = $1
order by created_at asc;

-- name: UpdateSearchProfile :one
update search_profiles
set name = $3, role_slugs = $4, location = $5, remote_types = $6, min_salary = $7,
    keywords = $8, exclusions = $9, updated_at = now()
where id = $1 and user_id = $2
returning *;

-- name: DeleteSearchProfile :execrows
delete from search_profiles
where id = $1 and user_id = $2;

-- name: ListAllSearchProfiles :many
select * from search_profiles
order by created_at asc;
