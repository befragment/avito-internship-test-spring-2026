package fetch

import (
	"context"

	"github.com/avito-internships/test-backend-1-befragment/internal/domain"
	p "github.com/avito-internships/test-backend-1-befragment/pkg/auth/principal"
)

type FetchRoomUsecase struct {
	roomrepo roomRepository
}

func NewFetchRoomUsecase(rr roomRepository) *FetchRoomUsecase {
	return &FetchRoomUsecase{roomrepo: rr}
}

func (uc *FetchRoomUsecase) Fetch(ctx context.Context, actor p.Principal) ([]domain.Room, error) {
	if actor.Role != domain.RoleAdmin && actor.Role != domain.RoleUser {
		return nil, domain.ErrNotAllowed
	}
	rooms, err := uc.roomrepo.GetAll(ctx)
	if err != nil {
		return nil, err
	}
	return rooms, nil
}
