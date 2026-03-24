package fetch

import "time"

type FetchAvailableSlotsIn struct {
	RoomID string
	Date   time.Time
}

type FetchAvailableSlotsUsecase struct {
	roomrepo roomRepository
	slotrepo slotRepository
}
