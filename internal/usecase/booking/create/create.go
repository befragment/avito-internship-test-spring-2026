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
	txmanager   txmanager
}

func NewBookingCreateUsecase(br bookingRepository, sr slotRepository, ug uuidGen, c clock, tm txmanager) *BookingCreateUsecase {
	return &BookingCreateUsecase{bookingrepo: br, slotrepo: sr, uuidg: ug, clock: c, txmanager: tm}
}

func (uc *BookingCreateUsecase) Create(ctx context.Context, slotID string, actor p.Principal) (domain.Booking, error) {
	if actor.Role != domain.RoleUser {
		return domain.Booking{}, domain.ErrForbidden
	}
	
	var res domain.Booking
	err := uc.txmanager.InTransaction(ctx , func(ctx context.Context) error {
		now := uc.clock.Now()
		slot, err := uc.slotrepo.GetByIDForUpdate(ctx, slotID)
		if err != nil {
			return err
		}

		if !slot.Start.After(now) { // блокируем слот, если бронь прямо сейчас
			return domain.ErrSlotInPast
		}

		_, err = uc.bookingrepo.GetActiveBySlotID(ctx, slotID)
		if err == nil {
			return domain.ErrSlotAlreadyBooked
		}
		if !errors.Is(err, domain.ErrBookingNotFound) {
			return err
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
			return err
		}

		if err := uc.bookingrepo.CreateActive(ctx, booking); err != nil {
			if errors.Is(err, domain.ErrSlotAlreadyBooked) {
				return domain.ErrSlotAlreadyBooked
			}
			return err
		}
		res = booking
		return nil
	})

	if err != nil {
		return domain.Booking{}, err
	}

	return res, nil
}
