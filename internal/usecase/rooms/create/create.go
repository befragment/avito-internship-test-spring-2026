package create

import (
	"context"

	"github.com/avito-internships/test-backend-1-befragment/internal/domain"
	p "github.com/avito-internships/test-backend-1-befragment/pkg/auth/principal"
)

type CreateRoomUsecase struct {
	roomrepo roomRepository
	uuidg    uuidGen
	clock    clock
}

func NewCreateRoomUsecase(rr roomRepository, ug uuidGen, clk clock) *CreateRoomUsecase {
	return &CreateRoomUsecase{roomrepo: rr, uuidg: ug, clock: clk}
}

func (uc *CreateRoomUsecase) Create(ctx context.Context, in RoomCreateIn, actor p.Principal) (domain.Room, error) {
	if actor.Role != domain.RoleAdmin {
		return domain.Room{}, domain.ErrInvalidCredentials // TODO: fix
	}

	description := ""
	if in.Description != nil {
		description = *in.Description
	}

	capacity := 0
	if in.Capacity != nil {
		capacity = *in.Capacity
	}

	now := uc.clock.Now()
	room, err := domain.NewRoom(
		uc.uuidg.New(), in.Name, description, 
		capacity, now,
	)
	if err != nil {
		return domain.Room{}, err
	}
	
	err = uc.roomrepo.Create(ctx, room)
	if err != nil {
		return domain.Room{}, err
	}
	return room, nil
}