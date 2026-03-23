//go:generate mockgen -source ${GOFILE} -package ${GOPACKAGE}_test -destination mocks_test.go
package cancel

import (
	"context"

	"github.com/avito-internships/test-backend-1-befragment/internal/domain"
)

type bookingRepository interface {
	GetByID(ctx context.Context, bookingID string) (domain.Booking, error)
	GetMany(ctx context.Context) ([]domain.Booking, error)
	Update(ctx context.Context, booking domain.Booking) error
}
