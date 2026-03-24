package create

import (
	"github.com/avito-internships/test-backend-1-befragment/internal/domain"
)

type ScheduleCreateIn struct {
	RoomID     string
	DaysOfWeek []int
	StartTime  domain.TimeOfDay
	EndTime    domain.TimeOfDay
}
