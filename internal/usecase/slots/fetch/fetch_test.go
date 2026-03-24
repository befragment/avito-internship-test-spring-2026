package fetch_test

import (
	"context"
	"testing"
	"time"

	"github.com/avito-internships/test-backend-1-befragment/internal/domain"
	fetchuc "github.com/avito-internships/test-backend-1-befragment/internal/usecase/slots/fetch"
	"github.com/avito-internships/test-backend-1-befragment/pkg/auth/principal"
	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
)

func TestFetchAvailiableSlotsUsecase(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	inputDate := time.Date(2026, 3, 24, 12, 34, 0, 0, time.FixedZone("UTC+3", 3*60*60))
	wantUTCDate := inputDate.UTC()

	wantSlots := []domain.Slot{
		{
			ID:     "slot-1",
			RoomID: "room-1",
			Start:  time.Date(2026, 3, 24, 9, 0, 0, 0, time.UTC),
			End:    time.Date(2026, 3, 24, 9, 30, 0, 0, time.UTC),
		},
	}

	tests := []struct {
		tname string

		actor principal.Principal
		in    fetchuc.FetchAvailableSlotsIn

		prepare      func(rr *MockroomRepository, sr *MockslotRepository)
		expectations func(t *testing.T, got []domain.Slot, err error)
	}{
		{
			tname: "fail: role not allowed",
			actor: principal.Principal{
				UserID: "u-1",
				Role:   "guest",
			},
			in: fetchuc.FetchAvailableSlotsIn{
				RoomID: "room-1",
				Date:   inputDate,
			},
			prepare: func(rr *MockroomRepository, sr *MockslotRepository) {
				rr.EXPECT().
					ExistsByID(gomock.Any(), gomock.Any()).
					Times(0)
				sr.EXPECT().
					GetAvailableByRoomAndDate(gomock.Any(), gomock.Any(), gomock.Any()).
					Times(0)
			},
			expectations: func(t *testing.T, got []domain.Slot, err error) {
				assert.ErrorIs(t, err, domain.ErrForbidden)
				assert.Nil(t, got)
			},
		},
		{
			tname: "fail: room exists check error returned",
			actor: principal.Principal{
				UserID: "u-1",
				Role:   domain.RoleUser,
			},
			in: fetchuc.FetchAvailableSlotsIn{
				RoomID: "room-1",
				Date:   inputDate,
			},
			prepare: func(rr *MockroomRepository, sr *MockslotRepository) {
				rr.EXPECT().
					ExistsByID(ctx, "room-1").
					Return(false, assert.AnError)
				sr.EXPECT().
					GetAvailableByRoomAndDate(gomock.Any(), gomock.Any(), gomock.Any()).
					Times(0)
			},
			expectations: func(t *testing.T, got []domain.Slot, err error) {
				assert.ErrorIs(t, err, assert.AnError)
				assert.Nil(t, got)
			},
		},
		{
			tname: "fail: room not found",
			actor: principal.Principal{
				UserID: "u-1",
				Role:   domain.RoleAdmin,
			},
			in: fetchuc.FetchAvailableSlotsIn{
				RoomID: "room-1",
				Date:   inputDate,
			},
			prepare: func(rr *MockroomRepository, sr *MockslotRepository) {
				rr.EXPECT().
					ExistsByID(ctx, "room-1").
					Return(false, nil)
				sr.EXPECT().
					GetAvailableByRoomAndDate(gomock.Any(), gomock.Any(), gomock.Any()).
					Times(0)
			},
			expectations: func(t *testing.T, got []domain.Slot, err error) {
				assert.ErrorIs(t, err, domain.ErrRoomNotFound)
				assert.Nil(t, got)
			},
		},
		{
			tname: "fail: slot repository error returned",
			actor: principal.Principal{
				UserID: "u-1",
				Role:   domain.RoleUser,
			},
			in: fetchuc.FetchAvailableSlotsIn{
				RoomID: "room-1",
				Date:   inputDate,
			},
			prepare: func(rr *MockroomRepository, sr *MockslotRepository) {
				rr.EXPECT().
					ExistsByID(ctx, "room-1").
					Return(true, nil)
				sr.EXPECT().
					GetAvailableByRoomAndDate(ctx, "room-1", wantUTCDate).
					Return(nil, assert.AnError)
			},
			expectations: func(t *testing.T, got []domain.Slot, err error) {
				assert.ErrorIs(t, err, assert.AnError)
				assert.Nil(t, got)
			},
		},
		{
			tname: "success: user gets available slots",
			actor: principal.Principal{
				UserID: "u-1",
				Role:   domain.RoleUser,
			},
			in: fetchuc.FetchAvailableSlotsIn{
				RoomID: "room-1",
				Date:   inputDate,
			},
			prepare: func(rr *MockroomRepository, sr *MockslotRepository) {
				rr.EXPECT().
					ExistsByID(ctx, "room-1").
					Return(true, nil)
				sr.EXPECT().
					GetAvailableByRoomAndDate(ctx, "room-1", wantUTCDate).
					Return(wantSlots, nil)
			},
			expectations: func(t *testing.T, got []domain.Slot, err error) {
				assert.NoError(t, err)
				assert.Equal(t, wantSlots, got)
			},
		},
	}

	for _, tc := range tests {
		tc := tc
		t.Run(tc.tname, func(t *testing.T) {
			t.Parallel()

			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			rr := NewMockroomRepository(ctrl)
			sr := NewMockslotRepository(ctrl)
			if tc.prepare != nil {
				tc.prepare(rr, sr)
			}

			uc := fetchuc.NewFetchAvailableSlotsUsecase(rr, sr)
			got, err := uc.Fetch(ctx, tc.in, tc.actor)

			if tc.expectations != nil {
				tc.expectations(t, got, err)
			}
		})
	}
}
