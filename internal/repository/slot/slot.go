package slot

import (
	"context"
	"time"

	"github.com/Masterminds/squirrel"
	"github.com/avito-internships/test-backend-1-befragment/internal/domain"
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
		var (
			id        string
			roomIDDB  string
			startTime time.Time
			endTime   time.Time
		)

		if err := rows.Scan(&id, &roomIDDB, &startTime, &endTime); err != nil {
			return nil, err
		}

		slot, err := domain.NewSlot(id, roomIDDB, startTime, endTime)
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

func (r *SlotRepository) CreateMany(ctx context.Context, slots []domain.Slot) error {
	if len(slots) == 0 {
		return nil
	}

	q := r.sb.
		Insert(slotTable).
		Columns("id", "room_id", "start", `"end"`)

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
		var (
			id        string
			roomIDDB  string
			startTime time.Time
			endTime   time.Time
		)

		if err := rows.Scan(&id, &roomIDDB, &startTime, &endTime); err != nil {
			return nil, err
		}

		slot, err := domain.NewSlot(id, roomIDDB, startTime, endTime)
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
