package fetch

import (
	"context"

	"github.com/avito-internships/test-backend-1-befragment/internal/domain"
)

type bookingRepository interface {
	GetManyByUserID(ctx context.Context, userID string) ([]domain.Booking, error)
}

