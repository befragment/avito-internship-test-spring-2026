package e2e

import (
	"net/http"
	"os"
	"testing"
	"time"

	httpexpect "github.com/gavv/httpexpect/v2"
)

func newExpect(t *testing.T) *httpexpect.Expect {
	t.Helper()

	baseURL := os.Getenv("E2E_BASE_URL")
	if baseURL == "" {
		baseURL = "http://localhost:8080"
	}

	return httpexpect.WithConfig(httpexpect.Config{
		BaseURL:  baseURL,
		Reporter: httpexpect.NewRequireReporter(t),
		Client: &http.Client{
			Timeout: 15 * time.Second,
		},
	})
}

func TestE2E_CreateRoomScheduleBooking(t *testing.T) {

	e := newExpect(t)
	waitForService(t, e)

	adminToken := login(t, e, "admin")
	userToken := login(t, e, "user")

	roomID := createRoom(t, e, adminToken)
	roomUUID := roomID.Raw()

	schedule := createSchedule(t, e, adminToken, roomUUID)
	schedule.Value("roomId").String().IsEqual(roomUUID)
	schedule.Value("startTime").String().IsEqual("10:00")
	schedule.Value("endTime").String().IsEqual("12:00")
	schedule.Value("daysOfWeek").Array().Length().IsEqual(1)
	schedule.Value("daysOfWeek").Array().Element(0).Number().IsEqual(1)

	targetDate := nextWeekdayDate(time.Now().UTC(), time.Monday)

	slots := listSlots(t, e, userToken, roomUUID, targetDate)
	slots.Length().Gt(0)

	slot := slots.First().Object()
	slotID := slot.Value("id").String()
	slot.Value("roomId").String().IsEqual(roomUUID)
	slot.Value("start").String().NotEmpty()
	slot.Value("end").String().NotEmpty()

	booking := createBooking(t, e, userToken, slotID.Raw())
	booking.Value("slotId").String().IsEqual(slotID.Raw())
	booking.Value("status").String().IsEqual("active")
	booking.Value("id").String().NotEmpty()
	booking.Value("userId").String().NotEmpty()
}

func TestE2E_CancelBookingByUser(t *testing.T) {

	e := newExpect(t)
	waitForService(t, e)

	adminToken := login(t, e, "admin")
	userToken := login(t, e, "user")

	roomID := createRoom(t, e, adminToken)
	roomUUID := roomID.Raw()

	createSchedule(t, e, adminToken, roomUUID)

	targetDate := nextWeekdayDate(time.Now().UTC(), time.Monday)

	slots := listSlots(t, e, userToken, roomUUID, targetDate)
	slots.Length().Gt(0)

	slotID := slots.First().Object().Value("id").String().Raw()

	booking := createBooking(t, e, userToken, slotID)
	bookingID := booking.Value("id").String().Raw()

	cancelled := cancelBooking(t, e, userToken, bookingID)
	cancelled.Value("id").String().IsEqual(bookingID)
	cancelled.Value("slotId").String().IsEqual(slotID)
	cancelled.Value("status").String().IsEqual("cancelled")
	cancelled.Value("userId").String().NotEmpty()

	// Идемпотентность по условию.
	cancelledAgain := cancelBooking(t, e, userToken, bookingID)
	cancelledAgain.Value("id").String().IsEqual(bookingID)
	cancelledAgain.Value("status").String().IsEqual("cancelled")
}
