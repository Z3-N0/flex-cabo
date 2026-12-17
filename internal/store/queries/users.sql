-- name: CreateUser :one
INSERT INTO users (name, pw_hash, created_at) VALUES (?, ?, ?)
RETURNING *;

-- name: UserByName :one
SELECT * FROM users WHERE name = ?;
