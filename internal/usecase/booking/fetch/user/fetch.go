package fetch

import (
	"context"

	"github.com/avito-internships/test-backend-1-befragment/internal/domain"
	p "github.com/avito-internships/test-backend-1-befragment/pkg/auth/principal"
)

type FetchBookingsUserUsecase struct {
	bookingrepo bookingRepository
}

func NewFetchBookingsUserUsecase(br bookingRepository) *FetchBookingsUserUsecase {
	return &FetchBookingsUserUsecase{bookingrepo: br}
}

func (uc *FetchBookingsUserUsecase) FetchMany(ctx context.Context, actor p.Principal) ([]domain.Booking, error) {
	if actor.Role != domain.RoleUser {
		return nil, domain.ErrNotAllowedToFetchBookings
	}
	bookings, err := uc.bookingrepo.GetManyByUserID(ctx, actor.UserID)
	if err != nil {
		return nil, err
	}
	return bookings, nil
}
