package domain_test

import (
	"errors"
	"reflect"
	"testing"

	"github.com/avito-internships/test-backend-1-befragment/internal/domain"
)

func TestNewSchedule(t *testing.T) {
	t.Parallel()

	start := domain.TimeOfDay{Hour: 9, Minute: 0}
	end := domain.TimeOfDay{Hour: 10, Minute: 0} // multiple of 30 minutes

	tests := []struct {
		tname        string
		id           string
		roomID       string
		daysOfWeek   []int
		start        domain.TimeOfDay
		end          domain.TimeOfDay
		wantSchedule domain.Schedule
		wantErr      error
	}{
		{
			tname:      "success: valid schedule created",
			id:         "schedule-1",
			roomID:     "room-1",
			daysOfWeek: []int{1, 2, 7},
			start:      start,
			end:        end,
			wantSchedule: domain.Schedule{
				ID:         "schedule-1",
				RoomID:     "room-1",
				DaysOfWeek: []int{1, 2, 7},
				StartTime:  start,
				EndTime:    end,
			},
		},
		{
			tname:        "fail: invalid room id",
			id:           "schedule-2",
			roomID:       "",
			daysOfWeek:   []int{1, 2},
			start:        start,
			end:          end,
			wantErr:      domain.ErrInvalidRoomID,
			wantSchedule: domain.Schedule{},
		},
		{
			tname:        "fail: invalid days range - empty",
			id:           "schedule-3",
			roomID:       "room-3",
			daysOfWeek:   []int{},
			start:        start,
			end:          end,
			wantErr:      domain.ErrInvalidScheduleDaysRange,
			wantSchedule: domain.Schedule{},
		},
		{
			tname:        "fail: invalid days range - out of range",
			id:           "schedule-4",
			roomID:       "room-4",
			daysOfWeek:   []int{0, 1, 2},
			start:        start,
			end:          end,
			wantErr:      domain.ErrInvalidScheduleDaysRange,
			wantSchedule: domain.Schedule{},
		},
		{
			tname:        "fail: invalid schedule window - start not before end",
			id:           "schedule-5",
			roomID:       "room-5",
			daysOfWeek:   []int{1, 2},
			start:        end,
			end:          end,
			wantErr:      domain.ErrInvalidScheduleWindow,
			wantSchedule: domain.Schedule{},
		},
		{
			tname:        "fail: invalid schedule window - duration not multiple of 30 minutes",
			id:           "schedule-6",
			roomID:       "room-6",
			daysOfWeek:   []int{1, 2},
			start:        start,
			end:          domain.TimeOfDay{Hour: 9, Minute: 45},
			wantErr:      domain.ErrInvalidScheduleWindow,
			wantSchedule: domain.Schedule{},
		},
		{
			tname:        "fail: invalid days range - duplicate day",
			id:           "schedule-7",
			roomID:       "room-7",
			daysOfWeek:   []int{1, 1, 3},
			start:        start,
			end:          end,
			wantErr:      domain.ErrInvalidScheduleDaysRange,
			wantSchedule: domain.Schedule{},
		},
		{
			tname:        "fail: invalid schedule window - invalid hour",
			id:           "schedule-8",
			roomID:       "room-8",
			daysOfWeek:   []int{1, 2},
			start:        domain.TimeOfDay{Hour: 24, Minute: 0},
			end:          end,
			wantErr:      domain.ErrInvalidScheduleWindow,
			wantSchedule: domain.Schedule{},
		},
		{
			tname:        "fail: invalid schedule window - invalid minute",
			id:           "schedule-9",
			roomID:       "room-9",
			daysOfWeek:   []int{1, 2},
			start:        start,
			end:          domain.TimeOfDay{Hour: 10, Minute: 60},
			wantErr:      domain.ErrInvalidScheduleWindow,
			wantSchedule: domain.Schedule{},
		},
	}

	for _, tc := range tests {
		tc := tc
		t.Run(tc.tname, func(t *testing.T) {
			t.Parallel()

			got, err := domain.NewSchedule(
				tc.id,
				tc.roomID,
				tc.daysOfWeek,
				tc.start,
				tc.end,
			)

			if tc.wantErr != nil {
				if err == nil {
					t.Fatalf("expected error %v, got nil", tc.wantErr)
				}
				if !errors.Is(err, tc.wantErr) {
					t.Fatalf("expected error %v, got %v", tc.wantErr, err)
				}
				if !reflect.DeepEqual(domain.Schedule{}, got) {
					t.Fatalf("expected empty schedule on error, got %#v", got)
				}
				return
			}

			if err != nil {
				t.Fatalf("expected no error, got %v", err)
			}
			if !reflect.DeepEqual(tc.wantSchedule, got) {
				t.Fatalf("expected %#v, got %#v", tc.wantSchedule, got)
			}
		})
	}
}
