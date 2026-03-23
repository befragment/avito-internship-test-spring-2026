package cancel

import (
	"context"
	"errors"

	"github.com/avito-internships/test-backend-1-befragment/internal/domain"
	p "github.com/avito-internships/test-backend-1-befragment/pkg/auth/principal"
)

type BookingCancelUsecase struct {
	bookingrepo bookingRepository
}

func NewBookingCancelUsecase(br bookingRepository) *BookingCancelUsecase {
	return &BookingCancelUsecase{bookingrepo: br}
}

func (uc *BookingCancelUsecase) Cancel(ctx context.Context, bookingID string, actor p.Principal) (domain.Booking, error) {
	if actor.Role != domain.RoleUser {
		return domain.Booking{}, domain.ErrForbidden
	}

	booking, err := uc.bookingrepo.GetByID(ctx, bookingID)
	if err != nil {
		if errors.Is(err, domain.ErrBookingNotFound) {
			return domain.Booking{}, domain.ErrBookingNotFound
		}
		return domain.Booking{}, err
	}

	if booking.UserID != actor.UserID {
		return domain.Booking{}, domain.ErrNotYourBooking
	}

	changed := booking.Cancel()
	if changed {
		if err := uc.bookingrepo.Update(ctx, booking); err != nil {
			return domain.Booking{}, err
		}
	}

	return booking, nil
}
