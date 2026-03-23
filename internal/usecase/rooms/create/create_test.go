package create_test

import (
	"context"
	// "errors"
	"testing"
	"time"

	"github.com/avito-internships/test-backend-1-befragment/internal/domain"
	createuc "github.com/avito-internships/test-backend-1-befragment/internal/usecase/rooms/create"
	"github.com/avito-internships/test-backend-1-befragment/pkg/auth/principal"
	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
)

func TestCreateRoomUsecase(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)

	desc := "some description"
	cap10 := 10
	capMinus1 := -1

	tests := []struct {
		tname string

		in    createuc.RoomCreateIn
		actor principal.Principal

		prepare      func(repo *MockroomRepository, uuidg *MockuuidGen, clock *Mockclock)
		expectations func(t *testing.T, room domain.Room, err error)
	}{
		{
			tname: "fail: actor role is not admin",
			in: createuc.RoomCreateIn{
				Name:        "room-1",
				Description: nil,
				Capacity:    nil,
			},
			actor: principal.Principal{
				UserID: "u-1",
				Role:   domain.RoleUser,
			},
			prepare: func(repo *MockroomRepository, uuidg *MockuuidGen, clock *Mockclock) {
				repo.
					EXPECT().
					Create(gomock.Any(), gomock.Any()).
					Times(0)
				uuidg.
					EXPECT().
					New().
					Times(0)
				clock.
					EXPECT().
					Now().
					Times(0)
			},
			expectations: func(t *testing.T, room domain.Room, err error) {
				assert.ErrorIs(t, err, domain.ErrForbidden)
				assert.Equal(t, domain.Room{}, room)
			},
		},
		{
			tname: "success: create room with nil description/capacity",
			in: createuc.RoomCreateIn{
				Name:        "room-1",
				Description: nil,
				Capacity:    nil,
			},
			actor: principal.Principal{
				UserID: "u-1",
				Role:   domain.RoleAdmin,
			},
			prepare: func(repo *MockroomRepository, uuidg *MockuuidGen, clock *Mockclock) {
				uuidg.EXPECT().New().Return("uuid-1")
				clock.EXPECT().Now().Return(now)

				wantRoom := domain.Room{
					ID:          "uuid-1",
					Name:        "room-1",
					Description: "",
					Capacity:    0,
					CreatedAt:   now,
				}
				repo.EXPECT().Create(gomock.Any(), wantRoom).Return(nil)
			},
			expectations: func(t *testing.T, room domain.Room, err error) {
				assert.NoError(t, err)
				assert.Equal(t, domain.Room{
					ID:          "uuid-1",
					Name:        "room-1",
					Description: "",
					Capacity:    0,
					CreatedAt:   now,
				}, room)
			},
		},
		{
			tname: "success: create room with description/capacity",
			in: createuc.RoomCreateIn{
				Name:        "room-2",
				Description: &desc,
				Capacity:    &cap10,
			},
			actor: principal.Principal{
				UserID: "u-1",
				Role:   domain.RoleAdmin,
			},
			prepare: func(repo *MockroomRepository, uuidg *MockuuidGen, clock *Mockclock) {
				uuidg.EXPECT().New().Return("uuid-2")
				clock.EXPECT().Now().Return(now)

				wantRoom := domain.Room{
					ID:          "uuid-2",
					Name:        "room-2",
					Description: desc,
					Capacity:    cap10,
					CreatedAt:   now,
				}
				repo.EXPECT().Create(gomock.Any(), wantRoom).Return(nil)
			},
			expectations: func(t *testing.T, room domain.Room, err error) {
				assert.NoError(t, err)
				assert.Equal(t, domain.Room{
					ID:          "uuid-2",
					Name:        "room-2",
					Description: desc,
					Capacity:    cap10,
					CreatedAt:   now,
				}, room)
			},
		},
		{
			tname: "fail: invalid capacity",
			in: createuc.RoomCreateIn{
				Name:        "room-3",
				Description: nil,
				Capacity:    &capMinus1,
			},
			actor: principal.Principal{
				UserID: "u-1",
				Role:   domain.RoleAdmin,
			},
			prepare: func(repo *MockroomRepository, uuidg *MockuuidGen, clock *Mockclock) {
				// uuid + clock are evaluated before domain.NewRoom.
				uuidg.EXPECT().New().Return("uuid-3")
				clock.EXPECT().Now().Return(now)

				repo.
					EXPECT().
					Create(gomock.Any(), gomock.Any()).
					Times(0)
			},
			expectations: func(t *testing.T, room domain.Room, err error) {
				assert.ErrorIs(t, err, domain.ErrInvalidRoomCapacity)
				assert.Equal(t, domain.Room{}, room)
			},
		},
	}

	for _, tc := range tests {
		tc := tc
		t.Run(tc.tname, func(t *testing.T) {
			t.Parallel()

			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			mockRepo := NewMockroomRepository(ctrl)
			mockUUID := NewMockuuidGen(ctrl)
			mockClock := NewMockclock(ctrl)

			uc := createuc.NewCreateRoomUsecase(mockRepo, mockUUID, mockClock)

			tc.prepare(mockRepo, mockUUID, mockClock)

			room, err := uc.Create(context.Background(), tc.in, tc.actor)
			tc.expectations(t, room, err)
		})
	}
}
