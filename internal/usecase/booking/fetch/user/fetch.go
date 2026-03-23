package fetch

import (
	"context"

	"github.com/avito-internships/test-backend-1-befragment/internal/domain"
	p "github.com/avito-internships/test-backend-1-befragment/pkg/auth/principal"
)

type FetchBookingsUserUsecase struct {
	bookingrepo bookingRepository
	clock       clock
}

func NewFetchBookingsUserUsecase(br bookingRepository, clock clock) *FetchBookingsUserUsecase {
	return &FetchBookingsUserUsecase{bookingrepo: br, clock: clock}
}

func (uc *FetchBookingsUserUsecase) FetchMany(ctx context.Context, actor p.Principal) ([]domain.Booking, error) {
	if actor.Role != domain.RoleUser {
		return nil, domain.ErrForbidden
	}

	now := uc.clock.Now()

	bookings, err := uc.bookingrepo.GetUpcomingByUserID(ctx, actor.UserID, now)
	if err != nil {
		return nil, err
	}
	return bookings, nil
}
