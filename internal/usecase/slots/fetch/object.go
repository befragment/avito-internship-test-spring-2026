package fetch

import "time"

type SlotsFetchIn struct {
	RoomID string
	Date   time.Time
}
