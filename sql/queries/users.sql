-- name: CreateUser :one
INSERT INTO users (id, created_at, updated_at, email, hashed_password)
VALUES (
    gen_random_uuid(),
    NOW(),
    NOW(),
    $1,
    $2
)
RETURNING *;

-- name: GetUserByID :one
select * from users
where id = $1;

-- name: GetUserByEmail :one
select * from users
where email = $1
limit 1;

-- name: DeleteUsers :exec
delete from users;

-- name: UpdateUserValues :exec
update users
set email = $2, hashed_password = $3
where id = $1;