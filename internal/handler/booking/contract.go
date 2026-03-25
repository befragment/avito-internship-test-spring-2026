//go:generate mockgen -source ${GOFILE} -package ${GOPACKAGE}_test -destination mocks_test.go
package booking

import (
	"context"

	"github.com/avito-internships/test-backend-1-befragment/internal/domain"
	fetch "github.com/avito-internships/test-backend-1-befragment/internal/usecase/booking/fetch/admin"
	p "github.com/avito-internships/test-backend-1-befragment/pkg/auth/principal"
)

type cancelUsecase interface {
	Cancel(ctx context.Context, bookingID string, actor p.Principal) (domain.Booking, error)
}

type fetchadminUsecase interface {
	FetchMany(ctx context.Context, actor p.Principal, in fetch.FetchBookingsAdminIn) (fetch.FetchBookingsAdminOut, error)
}

type fetchuserUsecase interface {
	FetchMany(ctx context.Context, actor p.Principal) ([]domain.Booking, error)
}

type createUsecase interface {
	Create(ctx context.Context, slotID string, actor p.Principal) (domain.Booking, error)
}
