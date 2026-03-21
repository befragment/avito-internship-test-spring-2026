-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS users (
    id             UUID PRIMARY KEY,
    email          TEXT NOT NULL UNIQUE,
    role           TEXT NOT NULL,
    password_hash  TEXT NOT NULL,
    registered_at  TIMESTAMPTZ NOT NULL
);

CREATE TABLE IF NOT EXISTS rooms (
    id           UUID PRIMARY KEY,
    name         TEXT NOT NULL,
    description  TEXT,
    capacity     INTEGER,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS schedules (
    id          UUID PRIMARY KEY,
    room_id     UUID NOT NULL UNIQUE REFERENCES rooms(id) ON DELETE CASCADE,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS schedule_rules (
    id           UUID PRIMARY KEY,
    schedule_id  UUID NOT NULL REFERENCES schedules(id) ON DELETE CASCADE,
    day_of_week  SMALLINT NOT NULL,
    start_time   TIME NOT NULL,
    end_time     TIME NOT NULL,
);

CREATE TABLE IF NOT EXISTS slots (
    id           UUID PRIMARY KEY,
    room_id      UUID NOT NULL REFERENCES rooms(id) ON DELETE CASCADE,
    schedule_id  UUID NOT NULL REFERENCES schedules(id) ON DELETE CASCADE,
    start_at     TIMESTAMPTZ NOT NULL,
    end_at       TIMESTAMPTZ NOT NULL,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
);

CREATE TABLE IF NOT EXISTS bookings (
    id              UUID PRIMARY KEY,
    user_id         UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    slot_id         UUID NOT NULL REFERENCES slots(id) ON DELETE RESTRICT,
    status          TEXT NOT NULL,
    conference_link TEXT,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    cancelled_at    TIMESTAMPTZ
);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS users;
DROP TABLE IF EXISTS rooms;
DROP TABLE IF EXISTS schedules;
DROP TABLE IF EXISTS schedule_rules;
DROP TABLE IF EXISTS slots;
DROP TABLE IF EXISTS bookings;
-- +goose StatementEnd
