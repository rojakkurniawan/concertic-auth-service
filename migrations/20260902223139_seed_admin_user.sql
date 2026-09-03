-- +goose Up
INSERT INTO users (
    id,
    email,
    full_name,
    password_hash,
    role,
    created_at,
    updated_at
) VALUES (
    '33559015-6cbc-4bf4-9a6b-5b4bfba8b4cc',
    'admin@example.com',
    'Admin',
    '$2y$10$z/Wa9q5eggLjwJ5xkQnMAO8V7JD2syheQrVw6yUpQSPI4JWcTUfdu',
    'admin',
    NOW(),
    NOW()
);

-- +goose Down
DELETE FROM users
WHERE id = '33559015-6cbc-4bf4-9a6b-5b4bfba8b4cc';