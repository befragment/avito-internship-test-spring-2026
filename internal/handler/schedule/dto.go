package schedule

import "github.com/avito-internships/test-backend-1-befragment/internal/domain"

type TimeOfDay struct {
	Hour   int `json:"hour"`
	Minute int `json:"minute"`
}

type CreateScheduleRequest struct {
	RoomID     string    `json:"roomId"`
	DaysOfWeek []int     `json:"daysOfWeek"`
	StartTime  TimeOfDay `json:"startTime"`
	EndTime    TimeOfDay `json:"endTime"`
}

type Schedule struct {
	ID         string    `json:"id"`
	RoomID     string    `json:"roomId"`
	DaysOfWeek []int     `json:"daysOfWeek"`
	StartTime  TimeOfDay `json:"startTime"`
	EndTime    TimeOfDay `json:"endTime"`
}

type CreateScheduleResponse struct {
	Schedule Schedule `json:"schedule"`
}

func toTimeOfDay(t domain.TimeOfDay) TimeOfDay {
	return TimeOfDay{
		Hour:   t.Hour,
		Minute: t.Minute,
	}
}

func toSchedule(s domain.Schedule) Schedule {
	return Schedule{
		ID:         s.ID,
		RoomID:     s.RoomID,
		DaysOfWeek: s.DaysOfWeek,
		StartTime:  toTimeOfDay(s.StartTime),
		EndTime:    toTimeOfDay(s.EndTime),
	}
}

func toCreateScheduleResponse(s domain.Schedule) CreateScheduleResponse {
	return CreateScheduleResponse{
		Schedule: toSchedule(s),
	}
}
