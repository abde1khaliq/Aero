-- +goose Up
SELECT 'up SQL query';

ALTER TABLE users ADD CONSTRAINT users_email_key UNIQUE (email);

-- +goose Down
SELECT 'down SQL query';

ALTER TABLE users DROP CONSTRAINT users_email_key;
