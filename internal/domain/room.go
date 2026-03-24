package domain

import (
	"errors"
	"time"
)

type Room struct {
	ID          string
	Name        string
	Description string
	Capacity    int
	CreatedAt   time.Time
}

var (
	ErrInvalidRoomID = errors.New("invalid room id")
)

func NewRoom(ID, name, description string, capacity int, createdAt time.Time) (Room, error) {
	if capacity < 0 {
		return Room{}, ErrInvalidRoomCapacity
	}
	return Room{ID: ID, Name: name, Description: description, Capacity: capacity, CreatedAt: createdAt}, nil
}

var (
	ErrInvalidRoomCapacity = errors.New("invalid room capacity")
	ErrRoomNotFound        = errors.New("room not found")
)
