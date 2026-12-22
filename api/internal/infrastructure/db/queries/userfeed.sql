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
       l.integrity_flags, uf.salary_flagged
from user_feed uf
join listings l on l.id = uf.listing_id
where uf.user_id = $1 and uf.search_profile_id = $2
order by l.posted_at desc nulls last;
