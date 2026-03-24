package slot

import (
	"context"
	"errors"
	"time"

	"github.com/Masterminds/squirrel"
	"github.com/avito-internships/test-backend-1-befragment/internal/domain"
	"github.com/jackc/pgx/v5"
)

type SlotRepository struct {
	conn connection
	sb   squirrel.StatementBuilderType
}

func NewSlotRepository(conn connection) *SlotRepository {
	return &SlotRepository{
		conn: conn,
		sb:   squirrel.StatementBuilder.PlaceholderFormat(squirrel.Dollar),
	}
}

var slotTable = "slots"

// GetByRoomAndRange returns all slots for a room in [from, to), ordered by start time.
// Нужен для backfill: понять, какие слоты в окне уже существуют.
func (r *SlotRepository) GetByRoomAndRange(
	ctx context.Context,
	roomID string,
	from, to time.Time,
) ([]domain.Slot, error) {
	q := r.sb.
		Select("id", "room_id", "start", `"end"`).
		From(slotTable).
		Where(squirrel.Eq{"room_id": roomID}).
		Where(squirrel.GtOrEq{"start": from}).
		Where(squirrel.Lt{"start": to}).
		OrderBy("start ASC")

	query, args, err := q.ToSql()
	if err != nil {
		return nil, err
	}

	rows, err := r.conn.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var slots []domain.Slot
	for rows.Next() {
		slot, err := scanSlot(rows)
		if err != nil {
			return nil, err
		}
		slots = append(slots, slot)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return slots, nil
}

// CreateMany inserts many slots at once.
// ON CONFLICT DO NOTHING нужен для backfill по тикеру:
// если слот уже был создан раньше, повторная вставка не должна падать.
func (r *SlotRepository) CreateMany(ctx context.Context, slots []domain.Slot) error {
	if len(slots) == 0 {
		return nil
	}

	q := r.sb.
		Insert(slotTable).
		Columns("id", "room_id", "start", `"end"`).
		Suffix(`ON CONFLICT (room_id, start, "end") DO NOTHING`)

	for _, slot := range slots {
		q = q.Values(slot.ID, slot.RoomID, slot.Start, slot.End)
	}

	query, args, err := q.ToSql()
	if err != nil {
		return err
	}

	_, err = r.conn.Exec(ctx, query, args...)
	if err != nil {
		return err
	}

	return nil
}

// GetAvailableByRoomAndDate returns only slots that are not occupied by an active booking.
// Это репозиторный метод под самый нагруженный endpoint /rooms/{roomId}/slots/list.
func (r *SlotRepository) GetAvailableByRoomAndDate(
	ctx context.Context,
	roomID string,
	date time.Time,
) ([]domain.Slot, error) {
	dayStart := time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, time.UTC)
	dayEnd := dayStart.AddDate(0, 0, 1)

	q := r.sb.
		Select(`s.id`, `s.room_id`, `s.start`, `s."end"`).
		From(`slots s`).
		LeftJoin(`bookings b ON b.slot_id = s.id AND b.status = 'active'`).
		Where(squirrel.Eq{"s.room_id": roomID}).
		Where(squirrel.GtOrEq{"s.start": dayStart}).
		Where(squirrel.Lt{"s.start": dayEnd}).
		Where("b.id IS NULL").
		OrderBy("s.start ASC")

	query, args, err := q.ToSql()
	if err != nil {
		return nil, err
	}

	rows, err := r.conn.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var slots []domain.Slot
	for rows.Next() {
		slot, err := scanSlot(rows)
		if err != nil {
			return nil, err
		}
		slots = append(slots, slot)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return slots, nil
}

// GetByID returns slot by id.
// Нужен для создания брони.
func (r *SlotRepository) GetByID(ctx context.Context, slotID string) (domain.Slot, error) {
	q := r.sb.
		Select("id", "room_id", "start", `"end"`).
		From(slotTable).
		Where(squirrel.Eq{"id": slotID}).
		Limit(1)

	query, args, err := q.ToSql()
	if err != nil {
		return domain.Slot{}, err
	}

	var (
		id        string
		roomID    string
		startTime time.Time
		endTime   time.Time
	)

	err = r.conn.QueryRow(ctx, query, args...).Scan(&id, &roomID, &startTime, &endTime)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Slot{}, domain.ErrSlotNotFound
		}
		return domain.Slot{}, err
	}

	slot, err := domain.NewSlot(id, roomID, startTime, endTime)
	if err != nil {
		return domain.Slot{}, err
	}

	return slot, nil
}

// GetByIDForUpdate returns slot by id with row lock.
// Используй только внутри транзакции, если хочешь явно лочить слот при бронировании.
func (r *SlotRepository) GetByIDForUpdate(ctx context.Context, slotID string) (domain.Slot, error) {
	q := r.sb.
		Select("id", "room_id", "start", `"end"`).
		From(slotTable).
		Where(squirrel.Eq{"id": slotID}).
		Suffix("FOR UPDATE").
		Limit(1)

	query, args, err := q.ToSql()
	if err != nil {
		return domain.Slot{}, err
	}

	var (
		id        string
		roomID    string
		startTime time.Time
		endTime   time.Time
	)

	err = r.conn.QueryRow(ctx, query, args...).Scan(&id, &roomID, &startTime, &endTime)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Slot{}, domain.ErrSlotNotFound
		}
		return domain.Slot{}, err
	}

	slot, err := domain.NewSlot(id, roomID, startTime, endTime)
	if err != nil {
		return domain.Slot{}, err
	}

	return slot, nil
}

func scanSlot(row interface {
	Scan(dest ...any) error
}) (domain.Slot, error) {
	var (
		id        string
		roomID    string
		startTime time.Time
		endTime   time.Time
	)

	if err := row.Scan(&id, &roomID, &startTime, &endTime); err != nil {
		return domain.Slot{}, err
	}

	return domain.NewSlot(id, roomID, startTime, endTime)
}
