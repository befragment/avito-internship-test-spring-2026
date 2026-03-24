package fetch_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/avito-internships/test-backend-1-befragment/internal/domain"
	fetchuc "github.com/avito-internships/test-backend-1-befragment/internal/usecase/booking/fetch/admin"
	"github.com/avito-internships/test-backend-1-befragment/pkg/auth/principal"
	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
)

func TestFetchBookingAdminUsecase_FetchMany(t *testing.T) {
	t.Parallel()

	allBookings := make([]domain.Booking, 25)
	for i := range allBookings {
		allBookings[i] = domain.Booking{
			ID:             fmt.Sprintf("b-%d", i+1),
			SlotID:         fmt.Sprintf("s-%d", i+1),
			UserID:         fmt.Sprintf("u-%d", i%3),
			Status:         domain.BookingStatusActive,
			ConferenceLink: "",
		}
	}

	total := len(allBookings)
	paginate := func(limit, offset int) []domain.Booking {
		if limit < 0 {
			limit = 0
		}
		if offset < 0 {
			offset = 0
		}
		end := offset + limit
		if end > total {
			end = total
		}
		if offset > total {
			offset = total
		}
		return allBookings[offset:end]
	}

	tests := []struct {
		tname string

		actor principal.Principal
		in    fetchuc.FetchBookingsAdminIn

		prepare      func(repo *MockbookingRepository)
		expectations func(t *testing.T, out fetchuc.FetchBookingsAdminOut, err error)
	}{
		{
			tname: "fail: forbidden role",
			actor: principal.Principal{
				UserID: "u-admin",
				Role:   domain.RoleUser,
			},
			in: fetchuc.FetchBookingsAdminIn{
				Page:     2,
				PageSize: 10,
			},
			prepare: func(repo *MockbookingRepository) {
				repo.
					EXPECT().
					GetAllPaginated(gomock.Any(), gomock.Any(), gomock.Any()).
					Times(0)
			},
			expectations: func(t *testing.T, out fetchuc.FetchBookingsAdminOut, err error) {
				assert.ErrorIs(t, err, domain.ErrForbidden)
				assert.Equal(t, fetchuc.FetchBookingsAdminOut{}, out)
			},
		},
		{
			tname: "success: pagination page=1",
			actor: principal.Principal{
				UserID: "u-admin",
				Role:   domain.RoleAdmin,
			},
			in: fetchuc.FetchBookingsAdminIn{
				Page:     1,
				PageSize: 10,
			},
			prepare: func(repo *MockbookingRepository) {
				repo.
					EXPECT().
					GetAllPaginated(gomock.Any(), 10, 0).
					Return(paginate(10, 0), total, nil)
			},
			expectations: func(t *testing.T, out fetchuc.FetchBookingsAdminOut, err error) {
				assert.NoError(t, err)
				assert.Equal(t, total, out.Total)
				assert.Equal(t, 1, out.Page)
				assert.Equal(t, 10, out.PageSize)
				assert.Equal(t, paginate(10, 0), out.Bookings)
			},
		},
		{
			tname: "success: pagination page=2",
			actor: principal.Principal{
				UserID: "u-admin",
				Role:   domain.RoleAdmin,
			},
			in: fetchuc.FetchBookingsAdminIn{
				Page:     2,
				PageSize: 10,
			},
			prepare: func(repo *MockbookingRepository) {
				repo.
					EXPECT().
					GetAllPaginated(gomock.Any(), 10, 10).
					Return(paginate(10, 10), total, nil)
			},
			expectations: func(t *testing.T, out fetchuc.FetchBookingsAdminOut, err error) {
				assert.NoError(t, err)
				assert.Equal(t, total, out.Total)
				assert.Equal(t, 2, out.Page)
				assert.Equal(t, 10, out.PageSize)
				assert.Equal(t, paginate(10, 10), out.Bookings)
			},
		},
		{
			tname: "success: pagination different pageSize",
			actor: principal.Principal{
				UserID: "u-admin",
				Role:   domain.RoleAdmin,
			},
			in: fetchuc.FetchBookingsAdminIn{
				Page:     3,
				PageSize: 5,
			},
			prepare: func(repo *MockbookingRepository) {
				repo.
					EXPECT().
					GetAllPaginated(gomock.Any(), 5, 10).
					Return(paginate(5, 10), total, nil)
			},
			expectations: func(t *testing.T, out fetchuc.FetchBookingsAdminOut, err error) {
				assert.NoError(t, err)
				assert.Equal(t, total, out.Total)
				assert.Equal(t, 3, out.Page)
				assert.Equal(t, 5, out.PageSize)
				assert.Equal(t, paginate(5, 10), out.Bookings)
			},
		},
		{
			tname: "success: clamp page<=0 and pageSize<=0",
			actor: principal.Principal{
				UserID: "u-admin",
				Role:   domain.RoleAdmin,
			},
			in: fetchuc.FetchBookingsAdminIn{
				Page:     0,
				PageSize: 0,
			},
			prepare: func(repo *MockbookingRepository) {
				repo.
					EXPECT().
					GetAllPaginated(gomock.Any(), 20, 0).
					Return(paginate(20, 0), total, nil)
			},
			expectations: func(t *testing.T, out fetchuc.FetchBookingsAdminOut, err error) {
				assert.NoError(t, err)
				assert.Equal(t, total, out.Total)
				assert.Equal(t, 1, out.Page)
				assert.Equal(t, 20, out.PageSize)
				assert.Equal(t, paginate(20, 0), out.Bookings)
			},
		},
		{
			tname: "fail: pageSize>100 returns ErrInvalidPagination",
			actor: principal.Principal{
				UserID: "u-admin",
				Role:   domain.RoleAdmin,
			},
			in: fetchuc.FetchBookingsAdminIn{
				Page:     2,
				PageSize: 1000,
			},
			prepare: func(repo *MockbookingRepository) {
				repo.
					EXPECT().
					GetAllPaginated(gomock.Any(), gomock.Any(), gomock.Any()).
					Times(0)
			},
			expectations: func(t *testing.T, out fetchuc.FetchBookingsAdminOut, err error) {
				assert.ErrorIs(t, err, domain.ErrInvalidPagination)
				assert.Equal(t, fetchuc.FetchBookingsAdminOut{}, out)
			},
		},
		{
			tname: "fail: repository error",
			actor: principal.Principal{
				UserID: "u-admin",
				Role:   domain.RoleAdmin,
			},
			in: fetchuc.FetchBookingsAdminIn{
				Page:     1,
				PageSize: 10,
			},
			prepare: func(repo *MockbookingRepository) {
				repo.
					EXPECT().
					GetAllPaginated(gomock.Any(), 10, 0).
					Return(nil, 0, assert.AnError)
			},
			expectations: func(t *testing.T, out fetchuc.FetchBookingsAdminOut, err error) {
				assert.Error(t, err)
				assert.Equal(t, fetchuc.FetchBookingsAdminOut{}, out)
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

			uc := fetchuc.NewFetchBookingAdminUsecase(mockRepo)
			out, err := uc.FetchMany(context.Background(), tc.actor, tc.in)
			tc.expectations(t, out, err)
		})
	}
}
