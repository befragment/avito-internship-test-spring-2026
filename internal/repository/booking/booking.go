package booking

import (
	"context"
	"errors"
	"time"

	"github.com/Masterminds/squirrel"
	"github.com/avito-internships/test-backend-1-befragment/internal/domain"
	entity "github.com/avito-internships/test-backend-1-befragment/internal/repository/entities"
	"github.com/jackc/pgx/v5"
)

type BookingRepository struct {
	conn connection
	sb   squirrel.StatementBuilderType
}

func NewBookingRepository(conn connection) *BookingRepository {
	return &BookingRepository{
		conn: conn,
		sb:   squirrel.StatementBuilder.PlaceholderFormat(squirrel.Dollar),
	}
}

var bookingTable = "bookings"

func (r *BookingRepository) GetByID(ctx context.Context, bookingID string) (domain.Booking, error) {
	q := r.sb.
		Select("id", "user_id", "slot_id", "status", "conference_link", "created_at").
		From(bookingTable).
		Where(squirrel.Eq{"id": bookingID})

	query, args, err := q.ToSql()

	if err != nil {
		return domain.Booking{}, err
	}

	var b entity.BookingDB
	err = r.conn.QueryRow(ctx, query, args...).Scan(
		&b.ID,
		&b.UserID,
		&b.SlotID,
		&b.Status,
		&b.ConferenceLink,
		&b.CreatedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Booking{}, domain.ErrBookingNotFound
		}
		return domain.Booking{}, err
	}

	return b.ToModel(), nil
}

func (r *BookingRepository) GetFutureByUserID(
	ctx context.Context,
	userID string,
	now time.Time,
) ([]domain.Booking, error) {
	q := r.sb.
		Select(
			"b.id",
			"b.user_id",
			"b.slot_id",
			"b.status",
			"b.conference_link",
			"b.created_at",
		).
		From("bookings b").
		Join("slots s ON s.id = b.slot_id").
		Where(squirrel.Eq{
			"b.user_id": userID,
			"b.status":  domain.BookingStatusActive,
		}).
		Where(squirrel.Gt{"s.start": now}).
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

	var bookings []domain.Booking
	for rows.Next() {
		var bookingDB entity.BookingDB
		err = rows.Scan(
			&bookingDB.ID,
			&bookingDB.UserID,
			&bookingDB.SlotID,
			&bookingDB.Status,
			&bookingDB.ConferenceLink,
			&bookingDB.CreatedAt,
		)
		if err != nil {
			return nil, err
		}
		bookings = append(bookings, bookingDB.ToModel())
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return bookings, nil
}

func (r *BookingRepository) GetAllPaginated(
	ctx context.Context, limit, offset int,
) ([]domain.Booking, int, error) {
	total := 0
	qCount := r.sb.
		Select("COUNT(*)").
		From(bookingTable)

	query, args, err := qCount.ToSql()
	if err != nil {
		return []domain.Booking{}, 0, err
	}
	err = r.conn.QueryRow(ctx, query, args...).Scan(&total)
	if err != nil {
		return []domain.Booking{}, 0, err
	}
	if total == 0 {
		return []domain.Booking{}, 0, nil
	}
	qBookings := r.sb.
		Select("id", "user_id", "slot_id", "status", "conference_link", "created_at").
		From(bookingTable).
		Limit(uint64(limit)).
		Offset(uint64(offset)).
		OrderBy("created_at DESC")

	query, args, err = qBookings.ToSql()
	if err != nil {
		return []domain.Booking{}, 0, err
	}

	rows, err := r.conn.Query(ctx, query, args...)
	if err != nil {
		return []domain.Booking{}, 0, err
	}
	defer rows.Close()

	bookings := make([]domain.Booking, 0, min(limit, total))
	for rows.Next() {
		var bookingDB entity.BookingDB
		err = rows.Scan(
			&bookingDB.ID,
			&bookingDB.UserID,
			&bookingDB.SlotID,
			&bookingDB.Status,
			&bookingDB.ConferenceLink,
			&bookingDB.CreatedAt,
		)
		if err != nil {
			return []domain.Booking{}, 0, err
		}
		bookings = append(bookings, bookingDB.ToModel())
	}
	if err = rows.Err(); err != nil {
		return []domain.Booking{}, 0, err
	}

	return bookings, total, nil
}

func (r *BookingRepository) CreateActive(ctx context.Context, booking domain.Booking) error {
	q := r.sb.
		Insert(bookingTable).
		Columns("id", "slot_id", "user_id", "status", "conference_link", "created_at").
		Values(
			booking.ID,
			booking.SlotID,
			booking.UserID,
			booking.Status,
			booking.ConferenceLink,
			booking.CreatedAt,
		)

	query, args, err := q.ToSql()
	if err != nil {
		return err
	}

	_, err = r.conn.Exec(ctx, query, args...)
	return err
}

func (r *BookingRepository) GetActiveBySlotID(ctx context.Context, slotID string) (domain.Booking, error) {
	q := r.sb.
		Select("id", "user_id", "slot_id", "status", "conference_link", "created_at").
		From(bookingTable).
		Where(squirrel.Eq{"slot_id": slotID, "status": domain.BookingStatusActive}).
		Limit(1)

	query, args, err := q.ToSql()
	if err != nil {
		return domain.Booking{}, err
	}

	var b entity.BookingDB
	err = r.conn.QueryRow(ctx, query, args...).Scan(
		&b.ID,
		&b.UserID,
		&b.SlotID,
		&b.Status,
		&b.ConferenceLink,
		&b.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Booking{}, domain.ErrBookingNotFound
		}
		return domain.Booking{}, err
	}

	return b.ToModel(), nil
}

func (r *BookingRepository) Update(ctx context.Context, booking domain.Booking) error {
	q := r.sb.
		Update(bookingTable).
		Set("status", booking.Status).
		Set("conference_link", booking.ConferenceLink).
		Where(squirrel.Eq{"id": booking.ID})

	query, args, err := q.ToSql()
	if err != nil {
		return err
	}

	_, err = r.conn.Exec(ctx, query, args...)
	return err
}
