package backfill

import (
	"context"
	"time"

	"github.com/avito-internships/test-backend-1-befragment/internal/domain"
)

type scheduleRepository interface {
	GetAll(ctx context.Context) ([]domain.Schedule, error)
}

type clock interface {
	Now() time.Time
}

type slotGenService interface {
	EnsureSlotsForNextDays(
		ctx context.Context, sch domain.Schedule, now time.Time, daysForward int) error
}

type logger interface {
	Warnf(format string, args ...interface{})
}
