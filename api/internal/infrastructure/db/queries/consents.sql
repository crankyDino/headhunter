-- name: GrantConsent :one
insert into consents (user_id, consent_type, granted, granted_at)
values ($1, $2, true, now())
on conflict (user_id, consent_type) do update set
    granted = true,
    granted_at = now(),
    revoked_at = null,
    updated_at = now()
returning *;

-- name: RevokeConsent :one
insert into consents (user_id, consent_type, granted, revoked_at)
values ($1, $2, false, now())
on conflict (user_id, consent_type) do update set
    granted = false,
    revoked_at = now(),
    updated_at = now()
returning *;

-- name: GetConsent :one
select * from consents where user_id = $1 and consent_type = $2;
