-- name: UpsertUserFeedEntry :one
insert into user_feed (user_id, search_profile_id, listing_id, salary_flagged)
values ($1, $2, $3, $4)
on conflict (search_profile_id, listing_id) do update set
    salary_flagged = excluded.salary_flagged
returning *;
