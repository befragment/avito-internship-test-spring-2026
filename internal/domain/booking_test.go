package domain_test

import (
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/avito-internships/test-backend-1-befragment/internal/domain"
)

func TestNewBooking(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	createdAt := now

	tests := []struct {
		tname          string
		id             string
		slotID         string
		userID         string
		status         string
		conferenceLink string

		wantBooking domain.Booking
		wantErr     error
	}{
		{
			tname:          "success: active booking created",
			id:             "booking-1",
			slotID:         "slot-1",
			userID:         "user-1",
			status:         domain.BookingStatusActive,
			conferenceLink: "https://conf.example/1",
			wantBooking: domain.Booking{
				ID:             "booking-1",
				SlotID:         "slot-1",
				UserID:         "user-1",
				Status:         domain.BookingStatusActive,
				ConferenceLink: "https://conf.example/1",
				CreatedAt:      createdAt,
			},
		},
		{
			tname:          "success: cancelled booking created",
			id:             "booking-2",
			slotID:         "slot-2",
			userID:         "user-2",
			status:         domain.BookingStatusCancelled,
			conferenceLink: "",
			wantBooking: domain.Booking{
				ID:             "booking-2",
				SlotID:         "slot-2",
				UserID:         "user-2",
				Status:         domain.BookingStatusCancelled,
				ConferenceLink: "",
				CreatedAt:      createdAt,
			},
		},
		{
			tname:       "fail: invalid booking status",
			id:          "booking-3",
			slotID:      "slot-3",
			userID:      "user-3",
			status:      "pending",
			wantErr:     domain.ErrInvalidBookingStatus,
			wantBooking: domain.Booking{},
		},
	}

	for _, tc := range tests {
		tc := tc
		t.Run(tc.tname, func(t *testing.T) {
			t.Parallel()

			got, err := domain.NewBooking(
				tc.id,
				tc.slotID,
				tc.userID,
				tc.status,
				tc.conferenceLink,
				createdAt,
			)

			if tc.wantErr != nil {
				if err == nil {
					t.Fatalf("expected error %v, got nil", tc.wantErr)
				}
				if !errors.Is(err, tc.wantErr) {
					t.Fatalf("expected error %v, got %v", tc.wantErr, err)
				}
				if !reflect.DeepEqual(domain.Booking{}, got) {
					t.Fatalf("expected empty booking on error, got %#v", got)
				}
				return
			}

			if err != nil {
				t.Fatalf("expected no error, got %v", err)
			}
			if !reflect.DeepEqual(tc.wantBooking, got) {
				t.Fatalf("expected %#v, got %#v", tc.wantBooking, got)
			}
		})
	}
}

func TestBookingCancel(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)

	tests := []struct {
		tname       string
		startStatus string
		wantStatus  string
	}{
		{
			tname:       "success: active -> cancelled",
			startStatus: domain.BookingStatusActive,
			wantStatus:  domain.BookingStatusCancelled,
		},
		{
			tname:       "success: cancelled -> cancelled",
			startStatus: domain.BookingStatusCancelled,
			wantStatus:  domain.BookingStatusCancelled,
		},
	}

	for _, tc := range tests {
		tc := tc
		t.Run(tc.tname, func(t *testing.T) {
			t.Parallel()

			b := domain.Booking{
				ID:             "booking-1",
				SlotID:         "slot-1",
				UserID:         "user-1",
				Status:         tc.startStatus,
				ConferenceLink: "https://conf.example/1",
				CreatedAt:      now,
			}

			b.Cancel()

			if b.Status != tc.wantStatus {
				t.Fatalf("expected status %q, got %q", tc.wantStatus, b.Status)
			}
		})
	}
}
