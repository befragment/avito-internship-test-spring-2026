package user

import (
	"context"
	"errors"

	"github.com/Masterminds/squirrel"
	"github.com/avito-internships/test-backend-1-befragment/internal/domain"
	e "github.com/avito-internships/test-backend-1-befragment/internal/repository/entities"
	"github.com/jackc/pgconn"
	"github.com/jackc/pgx/v5"
)

type UserRepository struct {
	conn connection
	sb   squirrel.StatementBuilderType
}

func NewUserRepository(conn connection) *UserRepository {
	return &UserRepository{
		conn: conn,
		sb:   squirrel.StatementBuilder.PlaceholderFormat(squirrel.Dollar),
	}
}

func (r *UserRepository) GetByEmail(ctx context.Context, email string) (domain.User, error) {
	var u e.UserDB

	q := r.sb.
		Select("id", "email", "role", "password_hash", "registered_at").
		From("users").
		Where(squirrel.Eq{"email": email})

	sql, args, err := q.ToSql()
	if err != nil {
		return domain.User{}, err
	}

	err = r.conn.QueryRow(ctx, sql, args...).Scan(
		&u.ID,
		&u.Email,
		&u.Role,
		&u.PasswordHash,
		&u.RegisteredAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.User{}, domain.ErrUserNotFound
		}
		return domain.User{}, err
	}

	return domain.User{
		ID:           u.ID,
		Email:        u.Email,
		Role:         u.Role,
		PasswordHash: u.PasswordHash,
		CreatedAt:    u.RegisteredAt,
	}, nil
}

func (r *UserRepository) GetByID(ctx context.Context, userID string) (domain.User, error) {
	var u e.UserDB

	q := r.sb.
		Select("id", "email", "role", "password_hash", "registered_at").
		From("users").
		Where(squirrel.Eq{"id": userID}).
		Limit(1)

	sql, args, err := q.ToSql()
	if err != nil {
		return domain.User{}, err
	}

	err = r.conn.QueryRow(ctx, sql, args...).Scan(
		&u.ID,
		&u.Email,
		&u.Role,
		&u.PasswordHash,
		&u.RegisteredAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.User{}, domain.ErrUserNotFound
		}
		return domain.User{}, err
	}

	return u.ToModel(), nil
}

func (r *UserRepository) Create(ctx context.Context, user domain.User) error {
	q := r.sb.
		Insert("users").
		Columns("id", "email", "role", "password_hash", "registered_at").
		Values(user.ID, user.Email, user.Role, user.PasswordHash, user.CreatedAt)

	sql, args, err := q.ToSql()
	if err != nil {
		return err
	}

	_, err = r.conn.Exec(ctx, sql, args...)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" { // unique_violation
			return domain.ErrUserAlreadyExists
		}
		return err
	}

	return nil
}
