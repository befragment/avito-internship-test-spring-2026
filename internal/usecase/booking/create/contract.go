//go:generate mockgen -source ${GOFILE} -package ${GOPACKAGE}_test -destination mocks_test.go
package create

import (
	"context"
	"time"

	"github.com/avito-internships/test-backend-1-befragment/internal/domain"
)

type bookingRepository interface {
	CreateActive(ctx context.Context, booking domain.Booking) error
	GetActiveBySlotID(ctx context.Context, slotID string) (domain.Booking, error)
}

type slotRepository interface {
	GetByIDForUpdate(ctx context.Context, slotID string) (domain.Slot, error)
}

type uuidGen interface {
	New() string
}

type clock interface {
	Now() time.Time
}

type txmanager interface {
	InTransaction(ctx context.Context, fn func(ctx context.Context) error) error
}
