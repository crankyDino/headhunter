-- name: ListAllRoles :many
select id, slug, label, aliases from roles order by slug;

-- name: TagListingWithRole :exec
-- Idempotent: re-tagging an unchanged listing with the same role
-- doesn't duplicate the row.
insert into listing_roles (listing_id, role_id)
select $1, id from roles where slug = $2
on conflict (listing_id, role_id) do nothing;

-- name: ListRoleSlugsForListing :many
select r.slug from listing_roles lr
join roles r on r.id = lr.role_id
where lr.listing_id = $1
order by r.slug;
