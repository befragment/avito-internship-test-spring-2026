package schedule

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/avito-internships/test-backend-1-befragment/internal/domain"
)

type CreateScheduleRequest struct {
	ID         string `json:"id"`
	RoomID     string `json:"roomId"`
	DaysOfWeek []int  `json:"daysOfWeek"`
	StartTime  string `json:"startTime"`
	EndTime    string `json:"endTime"`
}

type Schedule struct {
	ID         string `json:"id"`
	RoomID     string `json:"roomId"`
	DaysOfWeek []int  `json:"daysOfWeek"`
	StartTime  string `json:"startTime"`
	EndTime    string `json:"endTime"`
}

type CreateScheduleResponse struct {
	Schedule Schedule `json:"schedule"`
}

func formatTimeOfDay(t domain.TimeOfDay) string {
	return fmt.Sprintf("%02d:%02d", t.Hour, t.Minute)
}

func toSchedule(s domain.Schedule) Schedule {
	return Schedule{
		ID:         s.ID,
		RoomID:     s.RoomID,
		DaysOfWeek: s.DaysOfWeek,
		StartTime:  formatTimeOfDay(s.StartTime),
		EndTime:    formatTimeOfDay(s.EndTime),
	}
}

func toCreateScheduleResponse(s domain.Schedule) CreateScheduleResponse {
	return CreateScheduleResponse{
		Schedule: toSchedule(s),
	}
}

func parseTimeOfDay(raw string) (domain.TimeOfDay, error) {
	parts := strings.Split(raw, ":")
	if len(parts) != 2 || len(parts[0]) == 0 || len(parts[1]) != 2 {
		return domain.TimeOfDay{}, domain.ErrInvalidScheduleWindow
	}

	hour, err := strconv.Atoi(parts[0])
	if err != nil {
		return domain.TimeOfDay{}, domain.ErrInvalidScheduleWindow
	}

	minute, err := strconv.Atoi(parts[1])
	if err != nil {
		return domain.TimeOfDay{}, domain.ErrInvalidScheduleWindow
	}

	return domain.TimeOfDay{
		Hour:   hour,
		Minute: minute,
	}, nil
}
