-- name: CreateImage :one
INSERT INTO images (storage_key, user_id)
VALUES ($1, $2)
RETURNING *;
