-- name: UpsertListingBySourceAndExternalID :one
insert into listings (
    source, external_id, job_key, title, company, location, remote_type,
    description, salary_min, salary_max, closing_date, posted_at, url, integrity_flags
)
values ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14)
on conflict (source, external_id) do update set
    job_key         = excluded.job_key,
    title           = excluded.title,
    company         = excluded.company,
    location        = excluded.location,
    remote_type     = excluded.remote_type,
    description     = excluded.description,
    salary_min      = excluded.salary_min,
    salary_max      = excluded.salary_max,
    closing_date    = excluded.closing_date,
    posted_at       = excluded.posted_at,
    url             = excluded.url,
    integrity_flags = excluded.integrity_flags,
    updated_at      = now()
returning *;

-- name: ListAllListings :many
select l.*,
    coalesce((
        select array_agg(r.slug order by r.slug)
        from listing_roles lr join roles r on r.id = lr.role_id
        where lr.listing_id = l.id
    ), '{}')::text[] as role_slugs
from listings l
order by l.created_at desc;

-- name: GetListing :one
select l.*,
    coalesce((
        select array_agg(r.slug order by r.slug)
        from listing_roles lr join roles r on r.id = lr.role_id
        where lr.listing_id = l.id
    ), '{}')::text[] as role_slugs
from listings l
where l.id = $1;
