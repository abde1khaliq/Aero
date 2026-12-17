-- name: UploadImage :one
INSERT INTO images (image_url, user_id)
VALUES ($1, $2)
RETURNING *;
