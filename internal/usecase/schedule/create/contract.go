package create

import (
	"context"

	"github.com/avito-internships/test-backend-1-befragment/internal/domain"
)

type scheduleRepository interface {
	HasScheduleForRoom(ctx context.Context, roomID string) (bool, error)
	Create(ctx context.Context, schedule domain.Schedule) error
}

type uuidGen interface {
	New() string
}
