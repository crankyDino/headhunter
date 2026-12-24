-- name: UpsertUserFeedEntry :one
insert into user_feed (user_id, search_profile_id, listing_id, salary_flagged)
values ($1, $2, $3, $4)
on conflict (search_profile_id, listing_id) do update set
    salary_flagged = excluded.salary_flagged
returning *;

-- name: ListFeedForProfile :many
select l.id, l.source, l.external_id, l.job_key, l.title, l.company,
       l.location, l.remote_type, l.description, l.salary_min,
       l.salary_max, l.closing_date, l.posted_at, l.url,
       l.integrity_flags, uf.id as feed_entry_id, uf.salary_flagged, uf.status,
       coalesce((
           select array_agg(r.slug order by r.slug)
           from listing_roles lr join roles r on r.id = lr.role_id
           where lr.listing_id = l.id
       ), '{}')::text[] as role_slugs
from user_feed uf
join listings l on l.id = uf.listing_id
where uf.user_id = $1 and uf.search_profile_id = $2
order by l.posted_at desc nulls last;

-- name: UpdateUserFeedStatus :one
-- Scoped by user_id (ADR-0003/AGENTS.md rule 3) so a user can never
-- touch another user's feed entry even though the id itself is
-- globally unique — returns no row (caller treats as not-found) if
-- the (id, user_id) pair doesn't match.
update user_feed
set status = $3
where id = $1 and user_id = $2
returning *;
