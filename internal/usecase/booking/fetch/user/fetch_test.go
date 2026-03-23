package fetch_test

import (
	"context"
	"testing"
	"time"

	"github.com/avito-internships/test-backend-1-befragment/internal/domain"
	fetchuc "github.com/avito-internships/test-backend-1-befragment/internal/usecase/booking/fetch/user"
	"github.com/avito-internships/test-backend-1-befragment/pkg/auth/principal"
	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
)

func TestFetchBookingsUserUsecase(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)

	bookings := []domain.Booking{
		{
			ID:             "b-1",
			SlotID:         "s-1",
			UserID:         "u-1",
			Status:         domain.BookingStatusActive,
			ConferenceLink: "link-1",
			CreatedAt:      now,
		},
		{
			ID:             "b-2",
			SlotID:         "s-2",
			UserID:         "u-1",
			Status:         domain.BookingStatusCancelled,
			ConferenceLink: "",
			CreatedAt:      now,
		},
	}

	tests := []struct {
		tname string

		actor principal.Principal

		prepare      func(repo *MockbookingRepository, clock *Mockclock)
		expectations func(t *testing.T, result []domain.Booking, err error)
	}{
		{
			tname: "fail: role is not user",
			actor: principal.Principal{
				UserID: "u-1",
				Role:   domain.RoleAdmin,
			},
			prepare: func(repo *MockbookingRepository, clock *Mockclock) {
				clock.EXPECT().Now().Times(0)
				repo.
					EXPECT().
					GetUpcomingByUserID(gomock.Any(), gomock.Any(), gomock.Any()).
					Times(0)
			},
			expectations: func(t *testing.T, result []domain.Booking, err error) {
				assert.ErrorIs(t, err, domain.ErrForbidden)
				assert.Nil(t, result)
			},
		},
		{
			tname: "success: user fetches bookings",
			actor: principal.Principal{
				UserID: "u-1",
				Role:   domain.RoleUser,
			},
			prepare: func(repo *MockbookingRepository, clock *Mockclock) {
				clock.EXPECT().Now().Return(now)
				repo.
					EXPECT().
					GetUpcomingByUserID(gomock.Any(), "u-1", now).
					Return(bookings, nil)
			},
			expectations: func(t *testing.T, result []domain.Booking, err error) {
				assert.NoError(t, err)
				assert.Equal(t, bookings, result)
			},
		},
		{
			tname: "fail: repository error is returned",
			actor: principal.Principal{
				UserID: "u-1",
				Role:   domain.RoleUser,
			},
			prepare: func(repo *MockbookingRepository, clock *Mockclock) {
				clock.EXPECT().Now().Return(now)
				repo.
					EXPECT().
					GetUpcomingByUserID(gomock.Any(), "u-1", now).
					Return(nil, domain.ErrBookingNotFound)
			},
			expectations: func(t *testing.T, result []domain.Booking, err error) {
				assert.ErrorIs(t, err, domain.ErrBookingNotFound)
				assert.Nil(t, result)
			},
		},
		{
			tname: "success: user has no upcoming bookings",
			actor: principal.Principal{
				UserID: "u-1",
				Role:   domain.RoleUser,
			},
			prepare: func(repo *MockbookingRepository, clock *Mockclock) {
				clock.EXPECT().Now().Return(now)
				repo.
					EXPECT().
					GetUpcomingByUserID(gomock.Any(), "u-1", now).
					Return([]domain.Booking{}, nil)
			},
			expectations: func(t *testing.T, result []domain.Booking, err error) {
				assert.NoError(t, err)
				assert.Empty(t, result)
			},
		},
	}

	for _, tc := range tests {
		tc := tc
		t.Run(tc.tname, func(t *testing.T) {
			t.Parallel()

			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			mockRepo := NewMockbookingRepository(ctrl)
			mockClock := NewMockclock(ctrl)
			tc.prepare(mockRepo, mockClock)

			uc := fetchuc.NewFetchBookingsUserUsecase(mockRepo, mockClock)

			result, err := uc.FetchMany(context.Background(), tc.actor)
			tc.expectations(t, result, err)
		})
	}
}
