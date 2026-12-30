-- name: AddSourceCompany :one
insert into source_companies (platform, company_slug)
values ($1, $2)
on conflict (platform, company_slug) do update set enabled = true
returning *;

-- name: ListEnabledSourceCompanies :many
select * from source_companies
where enabled
order by platform, company_slug;

-- name: ListSourceCompanies :many
-- All configured companies, enabled or not — for the "what sources are
-- configured" overview, as opposed to ListEnabledSourceCompanies which
-- is what actually gets ingested.
select * from source_companies
order by platform, company_slug;
