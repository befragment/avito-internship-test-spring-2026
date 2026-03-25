package backfill

import (
	"context"
	"time"
)

type BackfillUsecase struct {
	schedrepo scheduleRepository
	slotsvc   slotGenService
	clock     clock
	logger    logger
}

func NewBackfillUsecase(
	scheduleRepo scheduleRepository,
	slotSvc slotGenService,
	clock clock,
	log logger,
) *BackfillUsecase {
	return &BackfillUsecase{
		schedrepo: scheduleRepo,
		slotsvc:   slotSvc,
		clock:     clock,
		logger:    log,
	}
}

func (u *BackfillUsecase) Run(ctx context.Context, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	u.ensureAllSchedules(ctx)

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			u.ensureAllSchedules(ctx)
		}
	}
}

func (u *BackfillUsecase) ensureAllSchedules(ctx context.Context) {
	now := u.clock.Now().UTC()

	schedules, err := u.schedrepo.GetAll(ctx)
	if err != nil {
		u.logger.Warnf("slot backfill: failed to list schedules: %v", err)
		return
	}

	for _, sch := range schedules {
		if err := u.slotsvc.EnsureSlotsForNextDays(ctx, sch, now, 7); err != nil {
			u.logger.Warnf("slot backfill: failed to ensure slots for room %s: %v", sch.RoomID, err)
		}
	}
}
