-- +goose Up
-- +goose StatementBegin
INSERT INTO users (id, email, role, password_hash, registered_at)
VALUES
    (
        '11111111-1111-1111-1111-111111111111',
        'dummy-user@example.com',
        'user',
        'dummy-hash',
        NOW()
    ),
    (
        '22222222-2222-2222-2222-222222222222',
        'dummy-admin@example.com',
        'admin',
        'dummy-hash',
        NOW()
    )
ON CONFLICT (id) DO NOTHING;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DELETE FROM users
WHERE id IN (
    '11111111-1111-1111-1111-111111111111',
    '22222222-2222-2222-2222-222222222222'
);
-- +goose StatementEnd
