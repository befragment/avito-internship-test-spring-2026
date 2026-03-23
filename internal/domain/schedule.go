package domain

import (
	"errors"
	"time"
)

type Schedule struct {
	ID         string
	RoomID     string
	DaysOfWeek []int
	StartTime  time.Time
	EndTime    time.Time
}

func NewSchedule(ID, roomID string, daysOfWeek []int, start, end time.Time) (Schedule, error) {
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
	for _, dayNum := range days {
		if dayNum < 1 || dayNum > 7 {
			return false
		}
	}
	return true
}

func validateScheduleTimeRange(start, end time.Time) error {
	if !start.Before(end) {
		return ErrInvalidScheduleWindow
	}
	if end.Sub(start)%(30*time.Minute) != 0 {
		return ErrInvalidScheduleWindow
	}
	return nil
}
