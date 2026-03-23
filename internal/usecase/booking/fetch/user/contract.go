//go:generate mockgen -source ${GOFILE} -package ${GOPACKAGE}_test -destination mocks_test.go
package fetch

import (
	"context"
	"time"

	"github.com/avito-internships/test-backend-1-befragment/internal/domain"
)

type bookingRepository interface {
	GetUpcomingByUserID(ctx context.Context, userID string, from time.Time) ([]domain.Booking, error)
}

type clock interface {
	Now() time.Time
}
