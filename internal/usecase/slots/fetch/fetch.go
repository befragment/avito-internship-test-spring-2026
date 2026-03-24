package fetch

import (
	"context"

	"github.com/avito-internships/test-backend-1-befragment/internal/domain"
	p "github.com/avito-internships/test-backend-1-befragment/pkg/auth/principal"
)

type FetchAvailiableSlotsUsecase struct {
	slotrepo slotRepository
	roomrepo roomRepository
}

func NewFetchAvailableSlotsUsecase(
	rr roomRepository,
	sr slotRepository,
) *FetchAvailiableSlotsUsecase {
	return &FetchAvailiableSlotsUsecase{
		roomrepo: rr,
		slotrepo: sr,
	}
}

func (uc *FetchAvailiableSlotsUsecase) Fetch(
	ctx context.Context,
	in FetchAvailableSlotsIn,
	actor p.Principal,
) ([]domain.Slot, error) {
	if actor.Role != domain.RoleAdmin && actor.Role != domain.RoleUser {
		return nil, domain.ErrForbidden
	}

	exists, err := uc.roomrepo.ExistsByID(ctx, in.RoomID)
	if err != nil {
		return nil, err
	}
	if !exists {
		return nil, domain.ErrRoomNotFound
	}

	slots, err := uc.slotrepo.GetAvailableByRoomAndDate(ctx, in.RoomID, in.Date.UTC())
	if err != nil {
		return nil, err
	}

	return slots, nil
}
