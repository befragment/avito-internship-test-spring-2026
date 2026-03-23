package domain

import (
	"errors"
	"time"
)

type Slot struct {
	ID     string
	RoomID string
	Start  time.Time
	End    time.Time
}

func NewSlot(ID, roomID string, start, end time.Time) (Slot, error) {
	if roomID == "" {
		return Slot{}, ErrInvalidRoomID
	}
	if end.Sub(start) != 30*time.Minute {
		return Slot{}, ErrInvalidSlotTimeWindow
	}
	return Slot{ID: ID, RoomID: roomID, Start: start, End: end}, nil
}

var (
	ErrInvalidSlotTimeWindow = errors.New("invalid time slot window")
	ErrSlotNotFound          = errors.New("slot not found")
	ErrSlotInPast            = errors.New("slot is in the past")
)
