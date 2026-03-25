//go:generate mockgen -source ${GOFILE} -package ${GOPACKAGE}_test -destination mocks_test.go
package slots

import (
	"context"

	"github.com/avito-internships/test-backend-1-befragment/internal/domain"
	fetch "github.com/avito-internships/test-backend-1-befragment/internal/usecase/slots/fetch"
	p "github.com/avito-internships/test-backend-1-befragment/pkg/auth/principal"
)

type fetchAvailableSlotsUsecase interface {
	Fetch(ctx context.Context, in fetch.FetchAvailableSlotsIn, actor p.Principal) ([]domain.Slot, error)
}
