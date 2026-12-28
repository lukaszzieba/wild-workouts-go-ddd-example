-- name: GetUser :one
SELECT * FROM users.users WHERE id = $1;

-- name: GetUserForUpdate :one
SELECT * FROM users.users WHERE id = $1 FOR UPDATE;

-- name: GetUserByEmail :one
SELECT * FROM users.users WHERE email = $1;

-- name: CreateUserIfNotExists :exec
INSERT INTO users.users (id, email, password_hash, display_name, role)
VALUES ($1, $2, $3, $4, $5)
ON CONFLICT DO NOTHING;

-- name: UpdateBalance :exec
UPDATE users.users SET balance = $2 WHERE id = $1;

-- name: UpdateLastIP :exec
UPDATE users.users SET last_ip = $2 WHERE id = $1;
