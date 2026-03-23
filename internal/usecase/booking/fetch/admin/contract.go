package fetch

import (
	"context"

	"github.com/avito-internships/test-backend-1-befragment/internal/domain"
)

type bookingRepository interface {
	GetAll(ctx context.Context, limit, offset int) ([]domain.Booking, int, error)
}
