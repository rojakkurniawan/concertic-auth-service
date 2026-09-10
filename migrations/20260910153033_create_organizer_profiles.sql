-- +goose Up
CREATE TABLE organizer_profiles (
    id UUID PRIMARY KEY,
    user_id UUID NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    organizer_name VARCHAR(100) NOT NULL,
    instagram VARCHAR(100),
    twitter VARCHAR(100),
    tiktok VARCHAR(100),
    website VARCHAR(255),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ
);

-- A user keeps at most one active profile; soft-deleted rows are retained as archives.
CREATE UNIQUE INDEX organizer_profiles_user_id_active_idx
    ON organizer_profiles (user_id)
    WHERE deleted_at IS NULL;

CREATE INDEX organizer_profiles_user_id_idx ON organizer_profiles (user_id);

-- +goose Down
DROP TABLE IF EXISTS organizer_profiles;
