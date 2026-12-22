-- name: GetOrCreateUserSettings :one
insert into user_settings (user_id)
values ($1)
on conflict (user_id) do update set updated_at = user_settings.updated_at
returning *;

-- name: SetProcessingPaused :one
insert into user_settings (user_id, processing_paused)
values ($1, $2)
on conflict (user_id) do update set
    processing_paused = excluded.processing_paused,
    updated_at = now()
returning *;
