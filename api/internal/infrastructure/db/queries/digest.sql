-- name: ListDigestEligibleUserIDs :many
-- Scaffold for Slice 11 (morning email). A user is eligible for a
-- digest if they have at least one search profile and haven't paused
-- processing (default false — a user with no settings row yet counts
-- as not paused, same default as GetOrCreateUserSettings).
select distinct sp.user_id
from search_profiles sp
left join user_settings us on us.user_id = sp.user_id
where coalesce(us.processing_paused, false) = false;
