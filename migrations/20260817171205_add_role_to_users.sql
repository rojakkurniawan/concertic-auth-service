-- +goose Up
ALTER TABLE users
    ADD COLUMN role VARCHAR(50) NOT NULL DEFAULT 'user';

ALTER TABLE users
    ADD CONSTRAINT users_role_check
    CHECK (role IN ('user', 'organizer', 'admin'));

-- +goose Down
ALTER TABLE users
    DROP CONSTRAINT IF EXISTS users_role_check;

ALTER TABLE users
    DROP COLUMN IF EXISTS role;