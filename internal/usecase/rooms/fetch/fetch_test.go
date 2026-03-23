package fetch_test

import (
	"context"
	"testing"
	"time"

	"github.com/avito-internships/test-backend-1-befragment/internal/domain"
	fetchuc "github.com/avito-internships/test-backend-1-befragment/internal/usecase/rooms/fetch"
	"github.com/avito-internships/test-backend-1-befragment/pkg/auth/principal"
	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
)

func TestFetchRoomUsecase_Fetch(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)

	rooms := []domain.Room{
		{ID: "room-1", Name: "small", Description: "", Capacity: 0, CreatedAt: now},
		{ID: "room-2", Name: "big", Description: "desc", Capacity: 10, CreatedAt: now},
	}

	tests := []struct {
		tname string

		actor principal.Principal

		prepare      func(repo *MockroomRepository)
		expectations func(t *testing.T, result []domain.Room, err error)
	}{
		{
			tname: "fail: role not allowed",
			actor: principal.Principal{
				UserID: "u-1",
				Role:   "unknown",
			},
			prepare: func(repo *MockroomRepository) {
				repo.
					EXPECT().
					GetAll(gomock.Any()).
					Times(0)
			},
			expectations: func(t *testing.T, result []domain.Room, err error) {
				assert.ErrorIs(t, err, domain.ErrForbidden)
				assert.Nil(t, result)
			},
		},
		{
			tname: "success: admin can fetch",
			actor: principal.Principal{
				UserID: "u-1",
				Role:   domain.RoleAdmin,
			},
			prepare: func(repo *MockroomRepository) {
				repo.
					EXPECT().
					GetAll(gomock.Any()).
					Return(rooms, nil)
			},
			expectations: func(t *testing.T, result []domain.Room, err error) {
				assert.NoError(t, err)
				assert.Equal(t, rooms, result)
			},
		},
		{
			tname: "success: user can fetch",
			actor: principal.Principal{
				UserID: "u-1",
				Role:   domain.RoleUser,
			},
			prepare: func(repo *MockroomRepository) {
				repo.
					EXPECT().
					GetAll(gomock.Any()).
					Return(rooms, nil)
			},
			expectations: func(t *testing.T, result []domain.Room, err error) {
				assert.NoError(t, err)
				assert.Equal(t, rooms, result)
			},
		},
	}

	for _, tc := range tests {
		tc := tc
		t.Run(tc.tname, func(t *testing.T) {
			t.Parallel()

			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			mockRoomRepo := NewMockroomRepository(ctrl)
			if tc.prepare != nil {
				tc.prepare(mockRoomRepo)
			}

			uc := fetchuc.NewFetchRoomUsecase(mockRoomRepo)

			result, err := uc.Fetch(context.Background(), tc.actor)

			if tc.expectations != nil {
				tc.expectations(t, result, err)
			}
		})
	}
}
