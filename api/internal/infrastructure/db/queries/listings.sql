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
select * from listings
order by created_at desc;

-- name: GetListing :one
select * from listings where id = $1;
