-- +goose Up
SELECT 'up SQL query';

CREATE TABLE images (
    id SERIAL PRIMARY KEY,
    storage_key VARCHAR(255) NOT NULL,
    user_id INT NOT NULL REFERENCES users(id) ON DELETE CASCADE
);

-- +goose Down
SELECT 'down SQL query';

DROP TABLE images;
