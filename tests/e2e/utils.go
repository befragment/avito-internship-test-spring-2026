package e2e

import (
	"net/http"
	"testing"
	"time"

	httpexpect "github.com/gavv/httpexpect/v2"
)

func waitForService(t *testing.T, e *httpexpect.Expect) {
	t.Helper()

	deadline := time.Now().Add(30 * time.Second)

	for time.Now().Before(deadline) {
		ok := true
		func() {
			defer func() {
				if recover() != nil {
					ok = false
				}
			}()

			e.GET("/_info").
				Expect().
				Status(http.StatusOK)
		}()

		if ok {
			return
		}

		time.Sleep(500 * time.Millisecond)
	}

	t.Fatal("service is not ready on /_info")
}

func login(t *testing.T, e *httpexpect.Expect, role string) string {
	t.Helper()

	return e.POST("/dummyLogin").
		WithJSON(map[string]any{
			"role": role,
		}).
		Expect().
		Status(http.StatusOK).
		JSON().
		Object().
		Value("token").
		String().
		NotEmpty().
		Raw()
}

func createRoom(t *testing.T, e *httpexpect.Expect, token string) *httpexpect.String {
	t.Helper()

	roomName := "e2e-room-" + time.Now().UTC().Format("20060102-150405.000000000")

	return e.POST("/rooms/create").
		WithHeader("Authorization", bearer(token)).
		WithJSON(map[string]any{
			"name":        roomName,
			"description": "room created by e2e test",
			"capacity":    8,
		}).
		Expect().
		Status(http.StatusCreated).
		JSON().
		Object().
		Value("room").
		Object().
		Value("id").
		String().
		NotEmpty()
}

func createSchedule(t *testing.T, e *httpexpect.Expect, token, roomID string) *httpexpect.Object {
	t.Helper()

	return e.POST("/rooms/{roomId}/schedule/create", roomID).
		WithHeader("Authorization", bearer(token)).
		WithJSON(map[string]any{
			"roomId":     roomID,
			"daysOfWeek": []int{1},
			"startTime":  "10:00",
			"endTime":    "12:00",
		}).
		Expect().
		Status(http.StatusCreated).
		JSON().
		Object().
		Value("schedule").
		Object()
}

func createScheduleExpectError(
	t *testing.T,
	e *httpexpect.Expect,
	token,
	roomID string,
	wantStatus int,
	wantErrCode string,
) {
	t.Helper()

	e.POST("/rooms/{roomId}/schedule/create", roomID).
		WithHeader("Authorization", bearer(token)).
		WithJSON(map[string]any{
			"roomId":     roomID,
			"daysOfWeek": []int{1},
			"startTime":  "10:00",
			"endTime":    "12:00",
		}).
		Expect().
		Status(wantStatus).
		JSON().
		Object().
		Value("error").
		Object().
		Value("code").
		String().
		IsEqual(wantErrCode)
}

func listSlots(t *testing.T, e *httpexpect.Expect, token, roomID, date string) *httpexpect.Array {
	t.Helper()

	return e.GET("/rooms/{roomId}/slots/list", roomID).
		WithHeader("Authorization", bearer(token)).
		WithQuery("date", date).
		Expect().
		Status(http.StatusOK).
		JSON().
		Object().
		Value("slots").
		Array()
}

func createBooking(t *testing.T, e *httpexpect.Expect, token, slotID string) *httpexpect.Object {
	t.Helper()

	return e.POST("/bookings/create").
		WithHeader("Authorization", bearer(token)).
		WithJSON(map[string]any{
			"slotId": slotID,
		}).
		Expect().
		Status(http.StatusCreated).
		JSON().
		Object().
		Value("booking").
		Object()
}

func createBookingExpectError(
	t *testing.T,
	e *httpexpect.Expect,
	token,
	slotID string,
	wantStatus int,
	wantErrCode string,
) {
	t.Helper()

	e.POST("/bookings/create").
		WithHeader("Authorization", bearer(token)).
		WithJSON(map[string]any{
			"slotId": slotID,
		}).
		Expect().
		Status(wantStatus).
		JSON().
		Object().
		Value("error").
		Object().
		Value("code").
		String().
		IsEqual(wantErrCode)
}

func cancelBooking(t *testing.T, e *httpexpect.Expect, token, bookingID string) *httpexpect.Object {
	t.Helper()

	return e.POST("/bookings/{bookingId}/cancel", bookingID).
		WithHeader("Authorization", bearer(token)).
		Expect().
		Status(http.StatusOK).
		JSON().
		Object().
		Value("booking").
		Object()
}

func bearer(token string) string {
	return "Bearer " + token
}

// nextWeekdayDate возвращает ближайшую дату в будущем для нужного дня недели.
// В тестах расписание создаётся на Monday=1 по api.yaml, поэтому нужна дата,
// которая гарантированно попадёт в расписание и не окажется в прошлом. :contentReference[oaicite:1]{index=1}
func nextWeekdayDate(from time.Time, weekday time.Weekday) string {
	base := time.Date(from.Year(), from.Month(), from.Day(), 0, 0, 0, 0, time.UTC)

	for i := 1; i <= 14; i++ {
		d := base.AddDate(0, 0, i)
		if d.Weekday() == weekday {
			return d.Format("2006-01-02")
		}
	}

	return base.AddDate(0, 0, 7).Format("2006-01-02")
}
