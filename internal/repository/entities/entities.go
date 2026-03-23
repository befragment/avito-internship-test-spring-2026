package entity

import (
	"time"

	"github.com/avito-internships/test-backend-1-befragment/internal/domain"
)

type UserDB struct {
	ID           string    `db:"id"`
	Email        string    `db:"email"`
	Role         string    `db:"role"`
	PasswordHash string    `db:"password_hash"`
	RegisteredAt time.Time `db:"registered_at"`
}

type RoomDB struct {
	ID          string    `db:"id"`
	Name        string    `db:"name"`
	Description *string   `db:"description"`
	Capacity    *int      `db:"capacity"`
	CreatedAt   time.Time `db:"created_at"`
}

func (r *RoomDB) ToModel() domain.Room{
	return domain.Room{
		ID: r.ID,
		Name: r.Name,
		Description: *r.Description,
		Capacity: *r.Capacity,
		CreatedAt: r.CreatedAt,
	}
}

type ScheduleDB struct {
	ID        string    `db:"id"`
	RoomID    string    `db:"room_id"`
	CreatedAt time.Time `db:"created_at"`
}

type ScheduleRuleDB struct {
	ID         string    `db:"id"`
	ScheduleID string    `db:"schedule_id"`
	DayOfWeek  int16     `db:"day_of_week"`
	StartTime  time.Time `db:"start_time"`
	EndTime    time.Time `db:"end_time"`
}

type SlotDB struct {
	ID         string    `db:"id"`
	RoomID     string    `db:"room_id"`
	ScheduleID string    `db:"schedule_id"`
	StartAt    time.Time `db:"start_at"`
	EndAt      time.Time `db:"end_at"`
	CreatedAt  time.Time `db:"created_at"`
}

type BookingDB struct {
	ID             string     `db:"id"`
	UserID         string     `db:"user_id"`
	SlotID         string     `db:"slot_id"`
	Status         string     `db:"status"`
	ConferenceLink *string    `db:"conference_link"`
	CreatedAt      time.Time  `db:"created_at"`
	CancelledAt    *time.Time `db:"cancelled_at"`
}
