package create

import (
	"context"

	"github.com/avito-internships/test-backend-1-befragment/internal/domain"
	p "github.com/avito-internships/test-backend-1-befragment/pkg/auth/principal"
)

type ScheduleCreateUsecase struct {
	schedrepo scheduleRepository
	slotsvc   slotService
	uuidg     uuidGen
	clock     clock
	txm       txManager
}

func NewScheduleCreateUsecase(
	sr scheduleRepository,
	ss slotService,
	ug uuidGen,
	cl clock,
	txm txManager,
) *ScheduleCreateUsecase {
	return &ScheduleCreateUsecase{
		schedrepo: sr,
		slotsvc:   ss,
		uuidg:     ug,
		clock:     cl,
		txm:       txm,
	}
}

func (uc *ScheduleCreateUsecase) Create(
	ctx context.Context,
	in ScheduleCreateIn,
	actor p.Principal,
) (domain.Schedule, error) {
	if actor.Role != domain.RoleAdmin {
		return domain.Schedule{}, domain.ErrForbidden
	}

	sch, err := domain.NewSchedule(
		uc.uuidg.New(),
		in.RoomID,
		in.DaysOfWeek,
		in.StartTime,
		in.EndTime,
	)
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

	now := uc.clock.Now().UTC()

	err = uc.txm.WithinTransaction(ctx, func(txCtx context.Context) error {
		if err := uc.schedrepo.Create(txCtx, sch); err != nil {
			return err
		}

		if err := uc.slotsvc.EnsureSlotsForNextDays(txCtx, sch, now, 7); err != nil {
			return err
		}

		return nil
	})
	if err != nil {
		return domain.Schedule{}, err
	}

	return sch, nil
}
