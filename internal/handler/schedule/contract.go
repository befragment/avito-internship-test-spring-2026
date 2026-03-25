//go:generate mockgen -source ${GOFILE} -package ${GOPACKAGE}_test -destination mocks_test.go
package schedule

import (
	"context"

	"github.com/avito-internships/test-backend-1-befragment/internal/domain"
	schedulecreate "github.com/avito-internships/test-backend-1-befragment/internal/usecase/schedule/create"
	"github.com/avito-internships/test-backend-1-befragment/pkg/auth/principal"
)

type createScheduleUsecase interface {
	Create(
		ctx context.Context,
		in schedulecreate.ScheduleCreateIn,
		actor principal.Principal,
	) (domain.Schedule, error)
}
