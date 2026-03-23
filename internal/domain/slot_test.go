package domain_test

import (
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/avito-internships/test-backend-1-befragment/internal/domain"
)

func TestNewSlot(t *testing.T) {
	t.Parallel()

	start := time.Date(2026, 1, 2, 3, 4, 0, 0, time.UTC)
	end := start.Add(30 * time.Minute)
	invalidEnd := start.Add(31 * time.Minute)

	tests := []struct {
		tname       string
		id          string
		roomID      string
		start       time.Time
		end         time.Time
		wantSlot    domain.Slot
		wantErr     error
	}{
		{
			tname:  "success: slot created with exact 30 minute window",
			id:     "slot-1",
			roomID: "room-1",
			start:  start,
			end:    end,
			wantSlot: domain.Slot{
				ID:     "slot-1",
				RoomID: "room-1",
				Start:  start,
				End:    end,
			},
		},
		{
			tname:   "fail: invalid room id",
			id:      "slot-2",
			roomID:  "",
			start:   start,
			end:     end,
			wantErr: domain.ErrInvalidRoomID,
			wantSlot: domain.Slot{},
		},
		{
			tname:   "fail: invalid time window",
			id:      "slot-3",
			roomID:  "room-3",
			start:   start,
			end:     invalidEnd,
			wantErr: domain.ErrInvalidSlotTimeWindow,
			wantSlot: domain.Slot{},
		},
	}

	for _, tc := range tests {
		tc := tc
		t.Run(tc.tname, func(t *testing.T) {
			t.Parallel()

			got, err := domain.NewSlot(tc.id, tc.roomID, tc.start, tc.end)

			if tc.wantErr != nil {
				if err == nil {
					t.Fatalf("expected error %v, got nil", tc.wantErr)
				}
				if !errors.Is(err, tc.wantErr) {
					t.Fatalf("expected error %v, got %v", tc.wantErr, err)
				}
				if !reflect.DeepEqual(domain.Slot{}, got) {
					t.Fatalf("expected empty slot on error, got %#v", got)
				}
				return
			}

			if err != nil {
				t.Fatalf("expected no error, got %v", err)
			}
			if !reflect.DeepEqual(tc.wantSlot, got) {
				t.Fatalf("expected %#v, got %#v", tc.wantSlot, got)
			}
		})
	}
}

