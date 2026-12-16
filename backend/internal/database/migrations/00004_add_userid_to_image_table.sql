-- +goose Up
SELECT 'up SQL query';

ALTER TABLE images
ADD COLUMN user_id INT NOT NULL REFERENCES users(id) ON DELETE CASCADE;

-- +goose Down
SELECT 'down SQL query';

ALTER TABLE images
DROP COLUMN user_id;
