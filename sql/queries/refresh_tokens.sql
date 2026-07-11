-- name: CreateToken :one
INSERT INTO refresh_tokens (token, created_at, updated_at, user_id, expires_at)
VALUES (
    $1,
    NOW(),
    NOW(),
    $2,
    $3
)
RETURNING *;

-- name: GetToken :one
select * from refresh_tokens
where token = $1 and rf.expires_at > Now() and rf.revoked_at is null;

-- name: GetUserFromRefreshToken :one
select * from users u
inner join refresh_tokens rf on rf.user_id = u.id
where rf.token = $1 and rf.expires_at > Now() and rf.revoked_at is null
limit 1;

-- name: RevokeToken :exec
UPDATE refresh_tokens
SET revoked_at = Now(), updated_at = Now()
WHERE token = $1;