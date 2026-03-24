package create

import (
	"context"

	"github.com/avito-internships/test-backend-1-befragment/internal/domain"
	p "github.com/avito-internships/test-backend-1-befragment/pkg/auth/principal"
)

type ScheduleCreateUsecase struct {
	schedrepo scheduleRepository
	uuidg     uuidGen
}

func NewScheduleCreateUsecase(sr scheduleRepository, ug uuidGen) *ScheduleCreateUsecase {
	return &ScheduleCreateUsecase{schedrepo: sr, uuidg: ug}
}

func (uc *ScheduleCreateUsecase) Create(ctx context.Context, in ScheduleCreateIn, actor p.Principal) (domain.Schedule, error) {
	if actor.Role != domain.RoleAdmin {
		return domain.Schedule{}, domain.ErrForbidden
	}

	sch, err := domain.NewSchedule(uc.uuidg.New(), in.RoomID, in.DaysOfWeek, in.StartTime, in.EndTime)
	if err != nil {
		return domain.Schedule{}, err
	}

	exists, err := uc.schedrepo.HasScheduleForRoom(ctx, in.RoomID)
	if err != nil {
		return domain.Schedule{}, err
	}
	if exists {
		return domain.Schedule{}, domain.ErrScheduleAlreadyExists
	}

	if err := uc.schedrepo.Create(ctx, sch); err != nil {
		return domain.Schedule{}, err
	}

	// TODO: create slots here
	return sch, nil
}
