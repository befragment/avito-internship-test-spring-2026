package cancel_test

import (
	"context"
	"testing"
	"time"

	"github.com/avito-internships/test-backend-1-befragment/internal/domain"
	canceluc "github.com/avito-internships/test-backend-1-befragment/internal/usecase/booking/cancel"
	"github.com/avito-internships/test-backend-1-befragment/pkg/auth/principal"
	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
)

func TestBookingCancelUsecase(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)

	bookingID := "booking-1"

	cancelledBooking := domain.Booking{
		ID:             bookingID,
		SlotID:         "slot-1",
		UserID:         "user-1",
		Status:         domain.BookingStatusCancelled,
		ConferenceLink: "link",
		CreatedAt:      now,
	}
	activeBooking := domain.Booking{
		ID:             bookingID,
		SlotID:         "slot-1",
		UserID:         "user-1",
		Status:         domain.BookingStatusActive,
		ConferenceLink: "link",
		CreatedAt:      now,
	}

	tests := []struct {
		tname string

		actor principal.Principal

		prepare      func(repo *MockbookingRepository)
		expectations func(t *testing.T, result domain.Booking, err error)
	}{
		{
			tname: "fail: forbidden role",
			actor: principal.Principal{
				UserID: "user-1",
				Role:   domain.RoleAdmin,
			},
			prepare: func(repo *MockbookingRepository) {
				repo.
					EXPECT().
					GetByID(gomock.Any(), gomock.Any()).
					Times(0)

				repo.
					EXPECT().
					Update(gomock.Any(), gomock.Any()).
					Times(0)
			},
			expectations: func(t *testing.T, result domain.Booking, err error) {
				assert.ErrorIs(t, err, domain.ErrForbidden)
				assert.Equal(t, domain.Booking{}, result)
			},
		},
		{
			tname: "fail: booking is not your booking",
			actor: principal.Principal{
				UserID: "user-2",
				Role:   domain.RoleUser,
			},
			prepare: func(repo *MockbookingRepository) {
				repo.
					EXPECT().
					GetByID(gomock.Any(), bookingID).
					Return(activeBooking, nil)

				repo.
					EXPECT().
					Update(gomock.Any(), gomock.Any()).
					Times(0)
			},
			expectations: func(t *testing.T, result domain.Booking, err error) {
				assert.ErrorIs(t, err, domain.ErrNotYourBooking)
				assert.Equal(t, domain.Booking{}, result)
			},
		},
		{
			tname: "fail: booking not found",
			actor: principal.Principal{
				UserID: "user-1",
				Role:   domain.RoleUser,
			},
			prepare: func(repo *MockbookingRepository) {
				repo.
					EXPECT().
					GetByID(gomock.Any(), bookingID).
					Return(domain.Booking{}, domain.ErrBookingNotFound)

				repo.
					EXPECT().
					Update(gomock.Any(), gomock.Any()).
					Times(0)
			},
			expectations: func(t *testing.T, result domain.Booking, err error) {
				assert.ErrorIs(t, err, domain.ErrBookingNotFound)
				assert.Equal(t, domain.Booking{}, result)
			},
		},
		{
			tname: "success: cancel active booking",
			actor: principal.Principal{
				UserID: "user-1",
				Role:   domain.RoleUser,
			},
			prepare: func(repo *MockbookingRepository) {
				repo.
					EXPECT().
					GetByID(gomock.Any(), bookingID).
					Return(activeBooking, nil)

				repo.
					EXPECT().
					Update(gomock.Any(), cancelledBooking).
					Return(nil)
			},
			expectations: func(t *testing.T, result domain.Booking, err error) {
				assert.NoError(t, err)
				assert.Equal(t, cancelledBooking, result)
			},
		},
		{
			tname: "success: booking already cancelled (no update)",
			actor: principal.Principal{
				UserID: "user-1",
				Role:   domain.RoleUser,
			},
			prepare: func(repo *MockbookingRepository) {
				repo.
					EXPECT().
					GetByID(gomock.Any(), bookingID).
					Return(cancelledBooking, nil)

				repo.
					EXPECT().
					Update(gomock.Any(), gomock.Any()).
					Times(0)
			},
			expectations: func(t *testing.T, result domain.Booking, err error) {
				assert.NoError(t, err)
				assert.Equal(t, cancelledBooking, result)
			},
		},
		{
			tname: "fail: update cancelled booking returns error",
			actor: principal.Principal{
				UserID: "user-1",
				Role:   domain.RoleUser,
			},
			prepare: func(repo *MockbookingRepository) {
				repo.
					EXPECT().
					GetByID(gomock.Any(), bookingID).
					Return(activeBooking, nil)

				repo.
					EXPECT().
					Update(gomock.Any(), cancelledBooking).
					Return(assert.AnError)
			},
			expectations: func(t *testing.T, result domain.Booking, err error) {
				assert.Error(t, err)
				assert.Equal(t, domain.Booking{}, result)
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
			tc.prepare(mockRepo)

			uc := canceluc.NewBookingCancelUsecase(mockRepo)
			result, err := uc.Cancel(context.Background(), bookingID, tc.actor)
			tc.expectations(t, result, err)
		})
	}
}
