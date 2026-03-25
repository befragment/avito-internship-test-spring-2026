-- +goose NO TRANSACTION
-- +goose Up
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_bookings_active_by_user
    ON bookings (user_id)
    WHERE status = 'active';

CREATE UNIQUE INDEX CONCURRENTLY IF NOT EXISTS uq_bookings_active_slot
    ON bookings (slot_id)
    WHERE status = 'active';

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_slots_room_start_end
    ON slots (room_id, start, "end");

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_bookings_created_at
    ON bookings (created_at DESC);

-- +goose Down
DROP INDEX CONCURRENTLY IF EXISTS idx_bookings_created_at;
DROP INDEX CONCURRENTLY IF EXISTS idx_slots_room_start_end;
DROP INDEX CONCURRENTLY IF EXISTS uq_bookings_active_slot;
DROP INDEX CONCURRENTLY IF EXISTS idx_bookings_active_by_user;