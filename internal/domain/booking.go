package domain

import "time"

type Booking struct {
	ID             string
	SlotId         string
	UserId         string
	Status         string
	ConferenceLink string
	CreatedAt      time.Time
}

var (
	BookingStatusActive    = "active"
	BookingStatusCancelled = "cancelled"
)

func (b *Booking) Cancel() {
	b.Status = BookingStatusCancelled
}

// TODO: добавить конструктор для Booking
// монжо проверять, что (Booking.начало - Schedule.начало) % 30 == 0
