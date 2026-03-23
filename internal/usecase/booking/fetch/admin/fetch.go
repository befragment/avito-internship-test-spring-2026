package fetch

import (
	"context"

	"github.com/avito-internships/test-backend-1-befragment/internal/domain"
	p "github.com/avito-internships/test-backend-1-befragment/pkg/auth/principal"
)

type FetchBookingAdminUsecase struct {
	bookingrepo bookingRepository
}

func NewFetchBookingAdminUsecase(br bookingRepository) *FetchBookingAdminUsecase {
	return &FetchBookingAdminUsecase{bookingrepo: br}
}

func (uc *FetchBookingAdminUsecase) FetchMany(ctx context.Context, actor p.Principal, in FetchBookingsAdminIn) (FetchBookingsAdminOut, error) {
	if actor.Role != domain.RoleAdmin {
		return FetchBookingsAdminOut{}, domain.ErrNotAllowedToFetchBookings
	}

	limit := in.Page
	offset := (in.Page - 1) * in.PageSize

	bookings, total, err := uc.bookingrepo.GetAll(ctx, limit, offset)
	if err != nil {
		return FetchBookingsAdminOut{}, err
	}

	return FetchBookingsAdminOut{
		Total:    total,
		Bookings: bookings,
	}, nil
}
