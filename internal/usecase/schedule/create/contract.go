package create

import (
	"context"
	"time"

	"github.com/avito-internships/test-backend-1-befragment/internal/domain"
)

type scheduleRepository interface {
	HasScheduleForRoom(ctx context.Context, roomID string) (bool, error)
	Create(ctx context.Context, sch domain.Schedule) error
}

type slotService interface {
	EnsureSlotsForNextDays(ctx context.Context, sch domain.Schedule, now time.Time, daysForward int) error
}

type uuidGen interface {
	New() string
}

type clock interface {
	Now() time.Time
}

type txManager interface {
	WithinTransaction(ctx context.Context, fn func(ctx context.Context) error) error
}
