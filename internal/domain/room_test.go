package domain_test

import (
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/avito-internships/test-backend-1-befragment/internal/domain"
)

func TestNewRoom(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)

	tests := []struct {
		tname         string
		id            string
		name          string
		description   string
		capacity      int
		
		wantRoom      domain.Room
		wantErr       error
	}{
		{
			tname:       "success: room created with capacity 0",
			id:          "room-1",
			name:        "small room",
			description: "desc",
			capacity:    0,
			wantRoom: domain.Room{
				ID:          "room-1",
				Name:        "small room",
				Description: "desc",
				Capacity:    0,
				CreatedAt:   now,
			},
		},
		{
			tname:       "success: room created with capacity > 0",
			id:          "room-2",
			name:        "big room",
			description: "",
			capacity:    100,
			wantRoom: domain.Room{
				ID:          "room-2",
				Name:        "big room",
				Description: "",
				Capacity:    100,
				CreatedAt:   now,
			},
		},
		{
			tname:       "fail: invalid room capacity",
			id:          "room-3",
			name:        "invalid room",
			description: "",
			capacity:    -1,
			wantErr:     domain.ErrInvalidRoomCapacity,
			wantRoom:    domain.Room{},
		},
	}

	for _, tc := range tests {
		tc := tc
		t.Run(tc.tname, func(t *testing.T) {
			t.Parallel()

			got, err := domain.NewRoom(tc.id, tc.name, tc.description, tc.capacity, now)

			if tc.wantErr != nil {
				if err == nil {
					t.Fatalf("expected error %v, got nil", tc.wantErr)
				}
				if !errors.Is(err, tc.wantErr) {
					t.Fatalf("expected error %v, got %v", tc.wantErr, err)
				}
				if !reflect.DeepEqual(domain.Room{}, got) {
					t.Fatalf("expected empty room on error, got %#v", got)
				}
				return
			}

			if err != nil {
				t.Fatalf("expected no error, got %v", err)
			}
			if !reflect.DeepEqual(tc.wantRoom, got) {
				t.Fatalf("expected %#v, got %#v", tc.wantRoom, got)
			}
		})
	}
}

