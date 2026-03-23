package create

import "time"

type ScheduleCreateIn struct {
	RoomID     string
	DaysOfWeek []int
	StartTime  time.Time
	EndTime    time.Time
}
