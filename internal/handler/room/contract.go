//go:generate mockgen -source ${GOFILE} -package ${GOPACKAGE}_test -destination mocks_test.go
package room

import (
	"context"

	"github.com/avito-internships/test-backend-1-befragment/internal/domain"
	roomcreate "github.com/avito-internships/test-backend-1-befragment/internal/usecase/rooms/create"
	"github.com/avito-internships/test-backend-1-befragment/pkg/auth/principal"
)

type fetchRoomUsecase interface {
	Fetch(ctx context.Context, actor principal.Principal) ([]domain.Room, error)
}

type createRoomUsecase interface {
	Create(ctx context.Context, in roomcreate.RoomCreateIn, actor principal.Principal) (domain.Room, error)
}
