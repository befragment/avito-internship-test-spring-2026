package domain

import (
	"errors"
)

type Schedule struct {
	ID         string
	RoomID     string
	DaysOfWeek []int
	StartTime  TimeOfDay
	EndTime    TimeOfDay
}

type TimeOfDay struct {
	Hour   int
	Minute int
}

func NewSchedule(ID, roomID string, daysOfWeek []int, start, end TimeOfDay) (Schedule, error) {
	if roomID == "" {
		return Schedule{}, ErrInvalidRoomID
	}
	if !validateDaysOfWeek(daysOfWeek) {
		return Schedule{}, ErrInvalidScheduleDaysRange
	}
	if err := validateScheduleTimeRange(start, end); err != nil {
		return Schedule{}, err
	}
	return Schedule{ID: ID, RoomID: roomID, DaysOfWeek: daysOfWeek, StartTime: start, EndTime: end}, nil
}

var (
	ErrInvalidScheduleDaysRange = errors.New("invalid days range")
	ErrInvalidScheduleWindow    = errors.New("invalid schedule window")
	ErrScheduleAlreadyExists    = errors.New("schedule already exists for this room")
)

func validateDaysOfWeek(days []int) bool {
	if len(days) == 0 {
		return false
	}

	seen := make(map[int]struct{}, len(days))
	for _, dayNum := range days {
		if dayNum < 1 || dayNum > 7 {
			return false
		}
		if _, ok := seen[dayNum]; ok {
			return false
		}
		seen[dayNum] = struct{}{}
	}

	return true
}

func validateScheduleTimeRange(start, end TimeOfDay) error {
	if start.Hour < 0 || start.Hour > 23 || end.Hour < 0 || end.Hour > 23 {
		return ErrInvalidScheduleWindow
	}
	if start.Minute < 0 || start.Minute > 59 || end.Minute < 0 || end.Minute > 59 {
		return ErrInvalidScheduleWindow
	}

	startMinutes := start.Hour*60 + start.Minute
	endMinutes := end.Hour*60 + end.Minute

	if startMinutes >= endMinutes {
		return ErrInvalidScheduleWindow
	}

	if (endMinutes-startMinutes)%30 != 0 {
		return ErrInvalidScheduleWindow
	}

	return nil
}
