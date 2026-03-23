package create

import (
	"context"
	"errors"

	"github.com/avito-internships/test-backend-1-befragment/internal/domain"
	p "github.com/avito-internships/test-backend-1-befragment/pkg/auth/principal"
)

type BookingCreateUsecase struct {
	bookingrepo bookingRepository
	slotrepo    slotRepository
	uuidg       uuidGen
	clock       clock
}

func NewBookingCreateUsecase(br bookingRepository, sr slotRepository, ug uuidGen, c clock) *BookingCreateUsecase {
	return &BookingCreateUsecase{bookingrepo: br, slotrepo: sr, uuidg: ug, clock: c}
}

func (uc *BookingCreateUsecase) Create(ctx context.Context, slotID string, actor p.Principal) (domain.Booking, error) {
	if actor.Role != domain.RoleUser {
		return domain.Booking{}, domain.ErrNotAllowed
	}

	now := uc.clock.Now()

	slot, err := uc.slotrepo.GetByIDForUpdate(ctx, slotID)
	if err != nil {
		if errors.Is(err, domain.ErrSlotNotFound) {
			return domain.Booking{}, domain.ErrSlotNotFound
		}
		return domain.Booking{}, err
	}

	if slot.Start.Before(now) {
		return domain.Booking{}, domain.ErrSlotInPast
	}

	_, err = uc.bookingrepo.GetActiveBySlotID(ctx, slotID)
	if err == nil {
		return domain.Booking{}, domain.ErrSlotAlreadyBooked
	}
	if !errors.Is(err, domain.ErrBookingNotFound) {
		return domain.Booking{}, err
	}

	booking, err := domain.NewBooking(
		uc.uuidg.New(),
		slotID,
		actor.UserID,
		domain.BookingStatusActive,
		"",
		now,
	)
	if err != nil {
		return domain.Booking{}, err
	}

	if err := uc.bookingrepo.CreateActive(ctx, booking); err != nil {
		if errors.Is(err, domain.ErrSlotAlreadyBooked) {
			return domain.Booking{}, domain.ErrSlotAlreadyBooked
		}
		return domain.Booking{}, err
	}

	return booking, nil
}
