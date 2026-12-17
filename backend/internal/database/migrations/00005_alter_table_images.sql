-- +goose Up
SELECT 'up SQL query';

ALTER TABLE images RENAME COLUMN image_url TO storage_key;

-- +goose Down
SELECT 'down SQL query';

ALTER TABLE images RENAME COLUMN storage_key TO image_url;
