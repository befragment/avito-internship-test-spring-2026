package schedule

import (
	"context"
	"errors"
	"time"

	sq "github.com/Masterminds/squirrel"
	"github.com/avito-internships/test-backend-1-befragment/internal/domain"
	"github.com/jackc/pgx/v5"
)

type ScheduleRepository struct {
	conn connection
	sb   sq.StatementBuilderType
}

func NewScheduleRepository(conn connection) *ScheduleRepository {
	return &ScheduleRepository{
		conn: conn,
		sb:   sq.StatementBuilder.PlaceholderFormat(sq.Dollar),
	}
}

var scheduleTable = "schedules"

func (r *ScheduleRepository) Create(ctx context.Context, sch domain.Schedule) error {
	q := r.sb.
		Insert(scheduleTable).
		Columns("id", "room_id", "days_of_week", "start_time", "end_time").
		Values(
			sch.ID,
			sch.RoomID,
			intSliceToInt16Slice(sch.DaysOfWeek),
			timeOfDayToTime(sch.StartTime),
			timeOfDayToTime(sch.EndTime),
		)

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

func (r *ScheduleRepository) HasScheduleForRoom(ctx context.Context, roomID string) (bool, error) {
	q := r.sb.
		Select("1").
		From(scheduleTable).
		Where(sq.Eq{"room_id": roomID}).
		Limit(1)

	query, args, err := q.ToSql()
	if err != nil {
		return false, err
	}

	var one int
	err = r.conn.QueryRow(ctx, query, args...).Scan(&one)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return false, nil
		}
		return false, err
	}

	return true, nil
}

func (r *ScheduleRepository) GetAll(ctx context.Context) ([]domain.Schedule, error) {
	q := r.sb.
		Select("id", "room_id", "days_of_week", "start_time", "end_time").
		From(scheduleTable)

	query, args, err := q.ToSql()
	if err != nil {
		return nil, err
	}

	rows, err := r.conn.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var schedules []domain.Schedule

	for rows.Next() {
		var (
			id         string
			roomID     string
			daysOfWeek []int16
			startTime  time.Time
			endTime    time.Time
		)

		if err := rows.Scan(&id, &roomID, &daysOfWeek, &startTime, &endTime); err != nil {
			return nil, err
		}

		schedule, err := domain.NewSchedule(
			id,
			roomID,
			int16SliceToIntSlice(daysOfWeek),
			timeToTimeOfDay(startTime),
			timeToTimeOfDay(endTime),
		)
		if err != nil {
			return nil, err
		}

		schedules = append(schedules, schedule)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return schedules, nil
}

