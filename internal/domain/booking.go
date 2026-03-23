package domain

import (
	"errors"
	"time"
)

type Booking struct {
	ID             string
	SlotID         string
	UserID         string
	Status         string
	ConferenceLink string
	CreatedAt      time.Time
}

const (
	BookingStatusActive    = "active"
	BookingStatusCancelled = "cancelled"
)

func (b *Booking) Cancel() {
	b.Status = BookingStatusCancelled
}

func NewBooking(ID, slotID, userID, status, conferenceLink string, createdAt time.Time) (Booking, error) {
	if status != BookingStatusActive && status != BookingStatusCancelled {
		return Booking{}, ErrInvalidBookingStatus
	}

	return Booking{
		ID: ID, SlotID: slotID, UserID: userID, Status: status,
		ConferenceLink: conferenceLink, CreatedAt: createdAt,
	}, nil
}

var (
	ErrBookingNotFound           = errors.New("booking not found")
	ErrInvalidBookingStatus      = errors.New("invalid booking status")
	ErrNotYourBooking            = errors.New("cannot cancel another user's booking")
	ErrNotAllowedToFetchBookings = errors.New("only admin can view bookings")
	ErrSlotAlreadyBooked         = errors.New("slot already has an active booking")
)

// TODO: добавить конструктор для Booking
// монжо проверять, что (Booking.начало - Schedule.начало) % 30 == 0
