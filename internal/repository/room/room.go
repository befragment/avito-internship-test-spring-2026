package room

import (
	"context"

	"github.com/Masterminds/squirrel"
	"github.com/avito-internships/test-backend-1-befragment/internal/domain"
	entity "github.com/avito-internships/test-backend-1-befragment/internal/repository/entities"
	"github.com/jackc/pgx/v5/pgxpool"
)

type RoomRepository struct {
	conn *pgxpool.Pool
	sb   squirrel.StatementBuilderType
}

func NewRoomRepository(conn *pgxpool.Pool) *RoomRepository {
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