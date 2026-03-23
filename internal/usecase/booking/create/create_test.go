package create_test

import (
	"context"
	"testing"
	"time"

	"github.com/avito-internships/test-backend-1-befragment/internal/domain"
	createuc "github.com/avito-internships/test-backend-1-befragment/internal/usecase/booking/create"
	"github.com/avito-internships/test-backend-1-befragment/pkg/auth/principal"
	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
)

func TestBookingCreateUsecase(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	slotID := "slot-1"
	now := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	uuid := "uuid-1"

	roomID := "room-1"

	slotPast := domain.Slot{
		ID:     "slot-1",
		RoomID: roomID,
		Start:  now.Add(-30 * time.Minute),
		End:    now,
	}

	slotFuture := domain.Slot{
		ID:     "slot-1",
		RoomID: roomID,
		Start:  now.Add(30 * time.Minute),
		End:    now.Add(60 * time.Minute),
	}

	actorUser := principal.Principal{
		UserID: "user-1",
		Role:   domain.RoleUser,
	}

	actorAdmin := principal.Principal{
		UserID: "user-1",
		Role:   domain.RoleAdmin,
	}

	tests := []struct {
		tname string

		actor principal.Principal

		prepare func(
			bookingRepo *MockbookingRepository,
			slotRepo *MockslotRepository,
			uuidGen *MockuuidGen,
			clock *Mockclock,
			tx *Mocktxmanager,
		)
		expectations func(t *testing.T, booking domain.Booking, err error)
	}{
		{
			tname: "fail: forbidden role",
			actor: actorAdmin,
			prepare: func(
				bookingRepo *MockbookingRepository,
				slotRepo *MockslotRepository,
				uuidGen *MockuuidGen,
				clock *Mockclock,
				tx *Mocktxmanager,
			) {
				tx.EXPECT().InTransaction(gomock.Any(), gomock.Any()).Times(0)
				clock.EXPECT().Now().Times(0)
				uuidGen.EXPECT().New().Times(0)
				slotRepo.EXPECT().GetByIDForUpdate(gomock.Any(), gomock.Any()).Times(0)
				bookingRepo.EXPECT().GetActiveBySlotID(gomock.Any(), gomock.Any()).Times(0)
				bookingRepo.EXPECT().CreateActive(gomock.Any(), gomock.Any()).Times(0)
			},
			expectations: func(t *testing.T, booking domain.Booking, err error) {
				assert.ErrorIs(t, err, domain.ErrForbidden)
				assert.Equal(t, domain.Booking{}, booking)
			},
		},
		{
			tname: "fail: slot in past",
			actor: actorUser,
			prepare: func(
				bookingRepo *MockbookingRepository,
				slotRepo *MockslotRepository,
				uuidGen *MockuuidGen,
				clock *Mockclock,
				tx *Mocktxmanager,
			) {
				clock.EXPECT().Now().Return(now)
				slotRepo.EXPECT().GetByIDForUpdate(gomock.Any(), slotID).Return(slotPast, nil)

				bookingRepo.EXPECT().GetActiveBySlotID(gomock.Any(), gomock.Any()).Times(0)
				bookingRepo.EXPECT().CreateActive(gomock.Any(), gomock.Any()).Times(0)
				uuidGen.EXPECT().New().Times(0)

				tx.EXPECT().
					InTransaction(gomock.Any(), gomock.Any()).
					DoAndReturn(func(ctx context.Context, fn func(context.Context) error) error {
						return fn(ctx)
					})
			},
			expectations: func(t *testing.T, booking domain.Booking, err error) {
				assert.ErrorIs(t, err, domain.ErrSlotInPast)
				assert.Equal(t, domain.Booking{}, booking)
			},
		},
		{
			tname: "fail: slot already booked (existing active booking)",
			actor: actorUser,
			prepare: func(
				bookingRepo *MockbookingRepository,
				slotRepo *MockslotRepository,
				uuidGen *MockuuidGen,
				clock *Mockclock,
				tx *Mocktxmanager,
			) {
				clock.EXPECT().Now().Return(now)
				slotRepo.EXPECT().GetByIDForUpdate(gomock.Any(), slotID).Return(slotFuture, nil)

				bookingRepo.EXPECT().
					GetActiveBySlotID(gomock.Any(), slotID).
					Return(domain.Booking{
						ID:              "b-1",
						SlotID:         slotID,
						UserID:         "other-user",
						Status:         domain.BookingStatusActive,
						ConferenceLink: "",
						CreatedAt:      now,
					}, nil)
				bookingRepo.EXPECT().CreateActive(gomock.Any(), gomock.Any()).Times(0)
				uuidGen.EXPECT().New().Times(0)

				tx.EXPECT().
					InTransaction(gomock.Any(), gomock.Any()).
					DoAndReturn(func(ctx context.Context, fn func(context.Context) error) error {
						return fn(ctx)
					})
			},
			expectations: func(t *testing.T, booking domain.Booking, err error) {
				assert.ErrorIs(t, err, domain.ErrSlotAlreadyBooked)
				assert.Equal(t, domain.Booking{}, booking)
			},
		},
		{
			tname: "success: create active booking",
			actor: actorUser,
			prepare: func(
				bookingRepo *MockbookingRepository,
				slotRepo *MockslotRepository,
				uuidGen *MockuuidGen,
				clock *Mockclock,
				tx *Mocktxmanager,
			) {
				clock.EXPECT().Now().Return(now)
				slotRepo.EXPECT().GetByIDForUpdate(gomock.Any(), slotID).Return(slotFuture, nil)

				bookingRepo.EXPECT().
					GetActiveBySlotID(gomock.Any(), slotID).
					Return(domain.Booking{}, domain.ErrBookingNotFound)

				uuidGen.EXPECT().New().Return(uuid)

				wantBooking := domain.Booking{
					ID:              uuid,
					SlotID:         slotID,
					UserID:         actorUser.UserID,
					Status:         domain.BookingStatusActive,
					ConferenceLink: "",
					CreatedAt:      now,
				}
				bookingRepo.EXPECT().
					CreateActive(gomock.Any(), wantBooking).
					Return(nil)

				tx.EXPECT().
					InTransaction(gomock.Any(), gomock.Any()).
					DoAndReturn(func(ctx context.Context, fn func(context.Context) error) error {
						return fn(ctx)
					})
			},
			expectations: func(t *testing.T, booking domain.Booking, err error) {
				assert.NoError(t, err)
				assert.Equal(t, domain.Booking{
					ID:              uuid,
					SlotID:         slotID,
					UserID:         actorUser.UserID,
					Status:         domain.BookingStatusActive,
					ConferenceLink: "",
					CreatedAt:      now,
				}, booking)
			},
		},
		{
			tname: "fail: slot already booked (CreateActive returns ErrSlotAlreadyBooked)",
			actor: actorUser,
			prepare: func(
				bookingRepo *MockbookingRepository,
				slotRepo *MockslotRepository,
				uuidGen *MockuuidGen,
				clock *Mockclock,
				tx *Mocktxmanager,
			) {
				clock.EXPECT().Now().Return(now)
				slotRepo.EXPECT().GetByIDForUpdate(gomock.Any(), slotID).Return(slotFuture, nil)

				bookingRepo.EXPECT().
					GetActiveBySlotID(gomock.Any(), slotID).
					Return(domain.Booking{}, domain.ErrBookingNotFound)

				uuidGen.EXPECT().New().Return(uuid)

				wantBooking := domain.Booking{
					ID:              uuid,
					SlotID:         slotID,
					UserID:         actorUser.UserID,
					Status:         domain.BookingStatusActive,
					ConferenceLink: "",
					CreatedAt:      now,
				}

				bookingRepo.EXPECT().
					CreateActive(gomock.Any(), wantBooking).
					Return(domain.ErrSlotAlreadyBooked)

				tx.EXPECT().
					InTransaction(gomock.Any(), gomock.Any()).
					DoAndReturn(func(ctx context.Context, fn func(context.Context) error) error {
						return fn(ctx)
					})
			},
			expectations: func(t *testing.T, booking domain.Booking, err error) {
				assert.ErrorIs(t, err, domain.ErrSlotAlreadyBooked)
				assert.Equal(t, domain.Booking{}, booking)
			},
		},
		{
			tname: "fail: ErrSlotNotFound from GetByIDForUpdate",
			actor: actorUser,
			prepare: func(
				bookingRepo *MockbookingRepository,
				slotRepo *MockslotRepository,
				uuidGen *MockuuidGen,
				clock *Mockclock,
				tx *Mocktxmanager,
			) {
				clock.EXPECT().Now().Return(now)
				slotRepo.EXPECT().GetByIDForUpdate(gomock.Any(), slotID).Return(domain.Slot{}, domain.ErrSlotNotFound)

				bookingRepo.EXPECT().GetActiveBySlotID(gomock.Any(), gomock.Any()).Times(0)
				bookingRepo.EXPECT().CreateActive(gomock.Any(), gomock.Any()).Times(0)
				uuidGen.EXPECT().New().Times(0)

				tx.EXPECT().
					InTransaction(gomock.Any(), gomock.Any()).
					DoAndReturn(func(ctx context.Context, fn func(context.Context) error) error {
						return fn(ctx)
					})
			},
			expectations: func(t *testing.T, booking domain.Booking, err error) {
				assert.ErrorIs(t, err, domain.ErrSlotNotFound)
				assert.Equal(t, domain.Booking{}, booking)
			},
		},
		{
			tname: "fail: unexpected error from GetByIDForUpdate",
			actor: actorUser,
			prepare: func(
				bookingRepo *MockbookingRepository,
				slotRepo *MockslotRepository,
				uuidGen *MockuuidGen,
				clock *Mockclock,
				tx *Mocktxmanager,
			) {
				clock.EXPECT().Now().Return(now)
				slotRepo.EXPECT().GetByIDForUpdate(gomock.Any(), slotID).Return(domain.Slot{}, assert.AnError)

				bookingRepo.EXPECT().GetActiveBySlotID(gomock.Any(), gomock.Any()).Times(0)
				bookingRepo.EXPECT().CreateActive(gomock.Any(), gomock.Any()).Times(0)
				uuidGen.EXPECT().New().Times(0)

				tx.EXPECT().
					InTransaction(gomock.Any(), gomock.Any()).
					DoAndReturn(func(ctx context.Context, fn func(context.Context) error) error {
						return fn(ctx)
					})
			},
			expectations: func(t *testing.T, booking domain.Booking, err error) {
				assert.ErrorIs(t, err, assert.AnError)
				assert.Equal(t, domain.Booking{}, booking)
			},
		},
		{
			tname: "fail: unexpected error from GetActiveBySlotID",
			actor: actorUser,
			prepare: func(
				bookingRepo *MockbookingRepository,
				slotRepo *MockslotRepository,
				uuidGen *MockuuidGen,
				clock *Mockclock,
				tx *Mocktxmanager,
			) {
				clock.EXPECT().Now().Return(now)
				slotRepo.EXPECT().GetByIDForUpdate(gomock.Any(), slotID).Return(slotFuture, nil)

				bookingRepo.EXPECT().
					GetActiveBySlotID(gomock.Any(), slotID).
					Return(domain.Booking{}, assert.AnError)
				bookingRepo.EXPECT().CreateActive(gomock.Any(), gomock.Any()).Times(0)
				uuidGen.EXPECT().New().Times(0)

				tx.EXPECT().
					InTransaction(gomock.Any(), gomock.Any()).
					DoAndReturn(func(ctx context.Context, fn func(context.Context) error) error {
						return fn(ctx)
					})
			},
			expectations: func(t *testing.T, booking domain.Booking, err error) {
				assert.ErrorIs(t, err, assert.AnError)
				assert.Equal(t, domain.Booking{}, booking)
			},
		},
		{
			tname: "fail: unexpected error from CreateActive",
			actor: actorUser,
			prepare: func(
				bookingRepo *MockbookingRepository,
				slotRepo *MockslotRepository,
				uuidGen *MockuuidGen,
				clock *Mockclock,
				tx *Mocktxmanager,
			) {
				clock.EXPECT().Now().Return(now)
				slotRepo.EXPECT().GetByIDForUpdate(gomock.Any(), slotID).Return(slotFuture, nil)

				bookingRepo.EXPECT().
					GetActiveBySlotID(gomock.Any(), slotID).
					Return(domain.Booking{}, domain.ErrBookingNotFound)

				uuidGen.EXPECT().New().Return(uuid)

				wantBooking := domain.Booking{
					ID:              uuid,
					SlotID:         slotID,
					UserID:         actorUser.UserID,
					Status:         domain.BookingStatusActive,
					ConferenceLink: "",
					CreatedAt:      now,
				}
				bookingRepo.EXPECT().
					CreateActive(gomock.Any(), wantBooking).
					Return(assert.AnError)

				tx.EXPECT().
					InTransaction(gomock.Any(), gomock.Any()).
					DoAndReturn(func(ctx context.Context, fn func(context.Context) error) error {
						return fn(ctx)
					})
			},
			expectations: func(t *testing.T, booking domain.Booking, err error) {
				assert.ErrorIs(t, err, assert.AnError)
				assert.Equal(t, domain.Booking{}, booking)
			},
		},
		{
			tname: "fail: InTransaction returns error",
			actor: actorUser,
			prepare: func(
				bookingRepo *MockbookingRepository,
				slotRepo *MockslotRepository,
				uuidGen *MockuuidGen,
				clock *Mockclock,
				tx *Mocktxmanager,
			) {
				tx.EXPECT().
					InTransaction(gomock.Any(), gomock.Any()).
					DoAndReturn(func(ctx context.Context, fn func(context.Context) error) error {
						_ = fn
						return assert.AnError
					})

				clock.EXPECT().Now().Times(0)
				slotRepo.EXPECT().GetByIDForUpdate(gomock.Any(), gomock.Any()).Times(0)
				bookingRepo.EXPECT().GetActiveBySlotID(gomock.Any(), gomock.Any()).Times(0)
				bookingRepo.EXPECT().CreateActive(gomock.Any(), gomock.Any()).Times(0)
				uuidGen.EXPECT().New().Times(0)
			},
			expectations: func(t *testing.T, booking domain.Booking, err error) {
				assert.ErrorIs(t, err, assert.AnError)
				assert.Equal(t, domain.Booking{}, booking)
			},
		},
	}

	for _, tc := range tests {
		tc := tc
		t.Run(tc.tname, func(t *testing.T) {
			t.Parallel()

			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			mockBookingRepo := NewMockbookingRepository(ctrl)
			mockSlotRepo := NewMockslotRepository(ctrl)
			mockUUID := NewMockuuidGen(ctrl)
			mockClock := NewMockclock(ctrl)
			mockTx := NewMocktxmanager(ctrl)

			if tc.prepare != nil {
				tc.prepare(mockBookingRepo, mockSlotRepo, mockUUID, mockClock, mockTx)
			}

			uc := createuc.NewBookingCreateUsecase(mockBookingRepo, mockSlotRepo, mockUUID, mockClock, mockTx)
			booking, err := uc.Create(ctx, slotID, tc.actor)
			tc.expectations(t, booking, err)
		})
	}
}

