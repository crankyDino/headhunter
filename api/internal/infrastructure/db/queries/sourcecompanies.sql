-- name: AddSourceCompany :one
insert into source_companies (platform, company_slug)
values ($1, $2)
on conflict (platform, company_slug) do update set enabled = true
returning *;

-- name: ListEnabledSourceCompanies :many
select * from source_companies
where enabled
order by platform, company_slug;
