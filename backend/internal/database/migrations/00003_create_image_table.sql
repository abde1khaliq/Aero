-- +goose Up
SELECT 'up SQL query';

CREATE TABLE images (
    id SERIAL PRIMARY KEY,
    image_url VARCHAR(255) NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- +goose Down
SELECT 'down SQL query';

DROP TABLE images;
