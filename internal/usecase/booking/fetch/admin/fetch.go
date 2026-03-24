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
		return FetchBookingsAdminOut{}, domain.ErrForbidden
	}

	page := in.Page
	if page <= 0 {
		page = 1
	}

	pageSize := in.PageSize
	if pageSize <= 0 {
		pageSize = 20
	}
	if pageSize > 100 {
		return FetchBookingsAdminOut{}, domain.ErrInvalidPagination
	}

	limit := pageSize
	offset := (page - 1) * pageSize

	bookings, total, err := uc.bookingrepo.GetAllPaginated(ctx, limit, offset)
	if err != nil {
		return FetchBookingsAdminOut{}, err
	}

	return FetchBookingsAdminOut{
		Total:    total,
		Page:     page,
		PageSize: pageSize,
		Bookings: bookings,
	}, nil
}
