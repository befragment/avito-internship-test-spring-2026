package backfill

import (
	"context"
	"log"
	"time"
)

type BackfillUsecase struct {
	schedrepo scheduleRepository
	slotsvc   slotGenService
	clock     clock
}

func NewBackfillUsecase(
	scheduleRepo scheduleRepository,
	slotSvc slotGenService,
	clock clock,
) *BackfillUsecase {
	return &BackfillUsecase{
		schedrepo: scheduleRepo,
		slotsvc:   slotSvc,
		clock:     clock,
	}
}

func (u *BackfillUsecase) Run(ctx context.Context, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			now := u.clock.Now().UTC()

			schedules, err := u.schedrepo.GetAll(ctx)
			if err != nil {
				log.Printf("failed to get schedules: %v", err)
				continue
			}

			for _, sch := range schedules {
				if err := u.slotsvc.EnsureSlotsForNextDays(ctx, sch, now, 7); err != nil {
					log.Printf("failed to ensure slots for room %s: %v", sch.RoomID, err)
					continue
				}
			}
		}
	}
}
