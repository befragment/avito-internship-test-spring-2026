package genservice

import (
	"context"
	"time"

	"github.com/avito-internships/test-backend-1-befragment/internal/domain"
)


type SlotGenService struct {
	slotrepo slotRepository
	uuidg    uuidGen
}

func NewSlotGenService(slotrepo slotRepository, uuidg uuidGen) *SlotGenService {
	return &SlotGenService{
		slotrepo: slotrepo,
		uuidg:    uuidg,
	}
}

func (s *SlotGenService) EnsureSlotsForNextDays(
	ctx context.Context,
	sch domain.Schedule,
	now time.Time,
	daysForward int,
) error {
	if daysForward <= 0 {
		return nil
	}

	windowEnd := now.AddDate(0, 0, daysForward)

	existingSlots, err := s.slotrepo.GetByRoomAndRange(ctx, sch.RoomID, now, windowEnd)
	if err != nil {
		return err
	}

	existing := make(map[string]struct{}, len(existingSlots))
	for _, slot := range existingSlots {
		existing[slotKey(slot.RoomID, slot.Start, slot.End)] = struct{}{}
	}

	expectedSlots, err := s.GenerateExpectedSlots(sch, now, daysForward)
	if err != nil {
		return err
	}

	var missing []domain.Slot
	for _, slot := range expectedSlots {
		key := slotKey(slot.RoomID, slot.Start, slot.End)
		if _, ok := existing[key]; ok {
			continue
		}
		missing = append(missing, slot)
	}

	if len(missing) == 0 {
		return nil
	}

	return s.slotrepo.CreateMany(ctx, missing)
}

func (s *SlotGenService) GenerateExpectedSlots(
	sch domain.Schedule,
	now time.Time,
	daysForward int,
) ([]domain.Slot, error) {
	startHour, startMinute := sch.StartTime.Hour, sch.StartTime.Minute
	endHour, endMinute := sch.EndTime.Hour, sch.EndTime.Minute

	var result []domain.Slot

	for i := 0; i < daysForward; i++ {
		day := now.AddDate(0, 0, i)

		if !containsDay(sch.DaysOfWeek, isoWeekday(day)) {
			continue
		}

		dayStart := time.Date(
			day.Year(), day.Month(), day.Day(),
			startHour, startMinute, 0, 0,
			time.UTC,
		)
		dayEnd := time.Date(
			day.Year(), day.Month(), day.Day(),
			endHour, endMinute, 0, 0,
			time.UTC,
		)

		for current := dayStart; current.Before(dayEnd); current = current.Add(30 * time.Minute) {
			slotEnd := current.Add(30 * time.Minute)
			if slotEnd.After(dayEnd) {
				break
			}

			if current.Before(now) {
				continue
			}

			slot, err := domain.NewSlot(
				s.uuidg.New(),
				sch.RoomID,
				current,
				slotEnd,
			)
			if err != nil {
				return nil, err
			}

			result = append(result, slot)
		}
	}

	return result, nil
}

func containsDay(days []int, want int) bool {
	for _, d := range days {
		if d == want {
			return true
		}
	}
	return false
}

func isoWeekday(t time.Time) int {
	if t.Weekday() == time.Sunday {
		return 7
	}
	return int(t.Weekday())
}

func slotKey(roomID string, start, end time.Time) string {
	return roomID + "|" + start.UTC().Format(time.RFC3339) + "|" + end.UTC().Format(time.RFC3339)
}