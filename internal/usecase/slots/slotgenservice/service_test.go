package genservice_test

import (
	"context"
	"testing"
	"time"

	"github.com/avito-internships/test-backend-1-befragment/internal/domain"
	genservice "github.com/avito-internships/test-backend-1-befragment/internal/usecase/slots/slotgenservice"
	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestService_EnsureSlotsForNextDays(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	// Базовый момент времени:
	// Monday, 2026-01-05 09:15 UTC
	// Это удобно, потому что:
	// - день недели = понедельник (1)
	// - слот 09:00-09:30 уже частично в прошлом
	// - слот 09:30-10:00 ещё будущий
	baseNow := time.Date(2026, 1, 5, 9, 15, 0, 0, time.UTC)

	// Расписание:
	// - действует по понедельникам
	// - окно доступности: 09:00-10:00
	// => в полном дне это даёт 2 слота:
	//    09:00-09:30
	//    09:30-10:00
	baseSchedule := domain.Schedule{
		ID:         "sch-1",
		RoomID:     "room-1",
		DaysOfWeek: []int{1},
		StartTime:  domain.TimeOfDay{Hour: 9, Minute: 0},
		EndTime:    domain.TimeOfDay{Hour: 10, Minute: 0},
	}

	tests := []struct {
		tname string

		now         time.Time
		daysForward int
		schedule    domain.Schedule

		prepare     func(repo *MockslotRepository, uuidg *MockuuidGen)
		expectation func(t *testing.T, err error)
	}{
		{
			tname:       "success: daysForward <= 0 does nothing",
			now:         baseNow,
			daysForward: 0,
			schedule:    baseSchedule,
			prepare: func(repo *MockslotRepository, uuidg *MockuuidGen) {
				// При daysForward <= 0 сервис должен сразу выйти.
				// Никаких обращений ни в repo, ни к uuid generator быть не должно.
				repo.EXPECT().
					GetByRoomAndRange(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
					Times(0)

				repo.EXPECT().
					CreateMany(gomock.Any(), gomock.Any()).
					Times(0)

				uuidg.EXPECT().
					New().
					Times(0)
			},
			expectation: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
		},
		{
			tname:       "success: creates only future slots for current day",
			now:         baseNow,
			daysForward: 1,
			schedule:    baseSchedule,
			prepare: func(repo *MockslotRepository, uuidg *MockuuidGen) {
				// Окно чтения существующих слотов:
				// [now, now+1day)
				windowEnd := baseNow.AddDate(0, 0, 1)

				// В БД сейчас нет слотов.
				repo.EXPECT().
					GetByRoomAndRange(ctx, "room-1", baseNow, windowEnd).
					Return(nil, nil)

				// generateExpectedSlots построит только один будущий слот:
				// 09:30-10:00
				uuidg.EXPECT().
					New().
					Return("slot-1")

				// Проверяем, что в CreateMany уходит ровно один слот
				// с ожидаемыми значениями.
				repo.EXPECT().
					CreateMany(ctx, gomock.Any()).
					DoAndReturn(func(_ context.Context, slots []domain.Slot) error {
						require.Len(t, slots, 1)

						assert.Equal(t, "slot-1", slots[0].ID)
						assert.Equal(t, "room-1", slots[0].RoomID)
						assert.Equal(t, time.Date(2026, 1, 5, 9, 30, 0, 0, time.UTC), slots[0].Start)
						assert.Equal(t, time.Date(2026, 1, 5, 10, 0, 0, 0, time.UTC), slots[0].End)

						return nil
					})
			},
			expectation: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
		},
		{
			tname:       "success: does not create slot if it already exists in db",
			now:         baseNow,
			daysForward: 1,
			schedule:    baseSchedule,
			prepare: func(repo *MockslotRepository, uuidg *MockuuidGen) {
				windowEnd := baseNow.AddDate(0, 0, 1)

				// В БД уже есть тот самый будущий слот 09:30-10:00.
				existing := []domain.Slot{
					{
						ID:     "existing-slot",
						RoomID: "room-1",
						Start:  time.Date(2026, 1, 5, 9, 30, 0, 0, time.UTC),
						End:    time.Date(2026, 1, 5, 10, 0, 0, 0, time.UTC),
					},
				}

				repo.EXPECT().
					GetByRoomAndRange(ctx, "room-1", baseNow, windowEnd).
					Return(existing, nil)

				// Важно:
				// generateExpectedSlots всё равно будет строить кандидатов,
				// поэтому uuid generator будет вызван.
				uuidg.EXPECT().
					New().
					Return("slot-1")

				// Но CreateMany не должен вызваться,
				// потому что недостающих слотов нет.
				repo.EXPECT().
					CreateMany(gomock.Any(), gomock.Any()).
					Times(0)
			},
			expectation: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
		},
		{
			tname:       "success: no slots created if current day is not in schedule",
			now:         time.Date(2026, 1, 6, 9, 15, 0, 0, time.UTC), // Tuesday
			daysForward: 1,
			schedule:    baseSchedule, // schedule only for Monday
			prepare: func(repo *MockslotRepository, uuidg *MockuuidGen) {
				now := time.Date(2026, 1, 6, 9, 15, 0, 0, time.UTC)
				windowEnd := now.AddDate(0, 0, 1)

				// Repo сначала читается как обычно.
				repo.EXPECT().
					GetByRoomAndRange(ctx, "room-1", now, windowEnd).
					Return(nil, nil)

				// Так как вторник не входит в DaysOfWeek,
				// генерации кандидатов не будет.
				uuidg.EXPECT().
					New().
					Times(0)

				// И, соответственно, вставки тоже не будет.
				repo.EXPECT().
					CreateMany(gomock.Any(), gomock.Any()).
					Times(0)
			},
			expectation: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
		},
		{
			tname:       "fail: repository get existing slots error is returned",
			now:         baseNow,
			daysForward: 1,
			schedule:    baseSchedule,
			prepare: func(repo *MockslotRepository, uuidg *MockuuidGen) {
				windowEnd := baseNow.AddDate(0, 0, 1)

				// Ошибка чтения существующих слотов должна сразу пробрасываться.
				repo.EXPECT().
					GetByRoomAndRange(ctx, "room-1", baseNow, windowEnd).
					Return(nil, assert.AnError)

				repo.EXPECT().
					CreateMany(gomock.Any(), gomock.Any()).
					Times(0)

				uuidg.EXPECT().
					New().
					Times(0)
			},
			expectation: func(t *testing.T, err error) {
				assert.ErrorIs(t, err, assert.AnError)
			},
		},
		{
			tname:       "fail: repository create many error is returned",
			now:         baseNow,
			daysForward: 1,
			schedule:    baseSchedule,
			prepare: func(repo *MockslotRepository, uuidg *MockuuidGen) {
				windowEnd := baseNow.AddDate(0, 0, 1)

				repo.EXPECT().
					GetByRoomAndRange(ctx, "room-1", baseNow, windowEnd).
					Return(nil, nil)

				uuidg.EXPECT().
					New().
					Return("slot-1")

				// Ошибка вставки недостающих слотов должна пробрасываться наружу.
				repo.EXPECT().
					CreateMany(ctx, gomock.Any()).
					Return(assert.AnError)
			},
			expectation: func(t *testing.T, err error) {
				assert.ErrorIs(t, err, assert.AnError)
			},
		},
	}

	for _, tc := range tests {
		tc := tc
		t.Run(tc.tname, func(t *testing.T) {
			t.Parallel()

			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			mockRepo := NewMockslotRepository(ctrl)
			mockUUID := NewMockuuidGen(ctrl)

			tc.prepare(mockRepo, mockUUID)

			svc := genservice.NewSlotGenService(mockRepo, mockUUID)

			err := svc.EnsureSlotsForNextDays(ctx, tc.schedule, tc.now, tc.daysForward)
			tc.expectation(t, err)
		})
	}
}

func TestService_generateExpectedSlots(t *testing.T) {
	t.Parallel()

	makeSchedule := func(days []int, sh, sm, eh, em int) domain.Schedule {
		return domain.Schedule{
			ID:         "sch-1",
			RoomID:     "room-1",
			DaysOfWeek: days,
			StartTime:  domain.TimeOfDay{Hour: sh, Minute: sm},
			EndTime:    domain.TimeOfDay{Hour: eh, Minute: em},
		}
	}

	tests := []struct {
		tname string

		now         time.Time
		daysForward int
		schedule    domain.Schedule

		prepare     func(uuidg *MockuuidGen)
		expectation func(t *testing.T, slots []domain.Slot, err error)
	}{
		{
			tname:       "success: 09:00-10:00 generates two slots on matching day",
			now:         time.Date(2026, 1, 5, 8, 0, 0, 0, time.UTC), // Monday
			daysForward: 1,
			schedule:    makeSchedule([]int{1}, 9, 0, 10, 0),
			prepare: func(uuidg *MockuuidGen) {
				// Полный часовой интервал режется на два 30-минутных слота.
				gomock.InOrder(
					uuidg.EXPECT().New().Return("slot-1"),
					uuidg.EXPECT().New().Return("slot-2"),
				)
			},
			expectation: func(t *testing.T, slots []domain.Slot, err error) {
				require.NoError(t, err)
				require.Len(t, slots, 2)

				assert.Equal(t, time.Date(2026, 1, 5, 9, 0, 0, 0, time.UTC), slots[0].Start)
				assert.Equal(t, time.Date(2026, 1, 5, 9, 30, 0, 0, time.UTC), slots[0].End)

				assert.Equal(t, time.Date(2026, 1, 5, 9, 30, 0, 0, time.UTC), slots[1].Start)
				assert.Equal(t, time.Date(2026, 1, 5, 10, 0, 0, 0, time.UTC), slots[1].End)
			},
		},
		{
			tname:       "success: skips past slot for current day",
			now:         time.Date(2026, 1, 5, 9, 15, 0, 0, time.UTC), // Monday
			daysForward: 1,
			schedule:    makeSchedule([]int{1}, 9, 0, 10, 0),
			prepare: func(uuidg *MockuuidGen) {
				// Слот 09:00-09:30 уже считается прошлым, потому что current.Before(now).
				// Остаётся только 09:30-10:00.
				uuidg.EXPECT().New().Return("slot-1")
			},
			expectation: func(t *testing.T, slots []domain.Slot, err error) {
				require.NoError(t, err)
				require.Len(t, slots, 1)

				assert.Equal(t, time.Date(2026, 1, 5, 9, 30, 0, 0, time.UTC), slots[0].Start)
				assert.Equal(t, time.Date(2026, 1, 5, 10, 0, 0, 0, time.UTC), slots[0].End)
			},
		},
		{
			tname:       "success: no matching weekday produces no slots",
			now:         time.Date(2026, 1, 6, 8, 0, 0, 0, time.UTC), // Tuesday
			daysForward: 1,
			schedule:    makeSchedule([]int{1}, 9, 0, 10, 0),         // Monday only
			prepare: func(uuidg *MockuuidGen) {
				// Вторник не входит в расписание, значит UUID вообще не нужен.
				uuidg.EXPECT().New().Times(0)
			},
			expectation: func(t *testing.T, slots []domain.Slot, err error) {
				require.NoError(t, err)
				assert.Empty(t, slots)
			},
		},
		{
			tname:       "success: 09:00-10:30 generates three slots",
			now:         time.Date(2026, 1, 5, 8, 0, 0, 0, time.UTC), // Monday
			daysForward: 1,
			schedule:    makeSchedule([]int{1}, 9, 0, 10, 30),
			prepare: func(uuidg *MockuuidGen) {
				// Полтора часа = три слота по 30 минут.
				gomock.InOrder(
					uuidg.EXPECT().New().Return("slot-1"),
					uuidg.EXPECT().New().Return("slot-2"),
					uuidg.EXPECT().New().Return("slot-3"),
				)
			},
			expectation: func(t *testing.T, slots []domain.Slot, err error) {
				require.NoError(t, err)
				require.Len(t, slots, 3)
			},
		},
	}

	for _, tc := range tests {
		tc := tc
		t.Run(tc.tname, func(t *testing.T) {
			t.Parallel()

			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			mockRepo := NewMockslotRepository(ctrl)
			mockUUID := NewMockuuidGen(ctrl)

			tc.prepare(mockUUID)

			svc := genservice.NewSlotGenService(mockRepo, mockUUID)

			slots, err := svc.GenerateExpectedSlots(tc.schedule, tc.now, tc.daysForward)
			tc.expectation(t, slots, err)
		})
	}
}