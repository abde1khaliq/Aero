-- name: CreateImage :one
INSERT INTO images (storage_key, user_id)
VALUES ($1, $2)
RETURNING *;

-- name: GetImageByIDAndUser :one
SELECT * FROM images WHERE id = $1 AND user_id = $2;

-- name: GetImagesForUser :many
SELECT * FROM images WHERE user_id = $1;

-- name: DeleteImageByIDAndUser :one
DELETE FROM images
WHERE id = $1 AND user_id = $2
RETURNING storage_key;
