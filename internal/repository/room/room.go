package room

import (
	"context"
	"errors"

	"github.com/Masterminds/squirrel"
	"github.com/avito-internships/test-backend-1-befragment/internal/domain"
	entity "github.com/avito-internships/test-backend-1-befragment/internal/repository/entities"
	"github.com/jackc/pgx/v5"
)

type RoomRepository struct {
	conn connection
	sb   squirrel.StatementBuilderType
}

func NewRoomRepository(conn connection) *RoomRepository {
	return &RoomRepository{
		conn: conn,
		sb:   squirrel.StatementBuilder.PlaceholderFormat(squirrel.Dollar),
	}
}

var roomTable = "rooms"

func (r *RoomRepository) GetAll(ctx context.Context) ([]domain.Room, error) {
	q := r.sb.
		Select("id", "name", "description", "capacity", "created_at").
		From(roomTable)

	query, args, err := q.ToSql()
	if err != nil {
		return nil, err
	}

	rows, err := r.conn.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var rooms []domain.Room
	for rows.Next() {
		var rdb entity.RoomDB
		err = rows.Scan(&rdb.ID, &rdb.Name, &rdb.Description, &rdb.Capacity, &rdb.CreatedAt)
		if err != nil {
			return nil, err
		}
		rooms = append(rooms, rdb.ToModel())
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return rooms, nil
}

func (r *RoomRepository) Create(ctx context.Context, room domain.Room) error {
	q := r.sb.
		Insert(roomTable).
		Columns("id", "name", "description", "capacity", "created_at").
		Values(room.ID, room.Name, room.Description, room.Capacity, room.CreatedAt)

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

func (r *RoomRepository) ExistsByID(ctx context.Context, roomID string) (bool, error) {
	q := r.sb.
		Select("1").
		From(roomTable).
		Where(squirrel.Eq{"id": roomID}).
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

