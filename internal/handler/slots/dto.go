package slots

import (
	"time"

	"github.com/avito-internships/test-backend-1-befragment/internal/domain"
)

type SlotItem struct {
	ID     string    `json:"id"`
	RoomID string    `json:"roomId"`
	Start  time.Time `json:"start"`
	End    time.Time `json:"end"`
}

type FetchAvailableSlotsResponse struct {
	Slots []SlotItem `json:"slots"`
}

func toSlotItem(s domain.Slot) SlotItem {
	return SlotItem{
		ID:     s.ID,
		RoomID: s.RoomID,
		Start:  s.Start.UTC(),
		End:    s.End.UTC(),
	}
}

func toFetchAvailableSlotsResponse(slots []domain.Slot) FetchAvailableSlotsResponse {
	out := FetchAvailableSlotsResponse{
		Slots: make([]SlotItem, 0, len(slots)),
	}
	for _, s := range slots {
		out.Slots = append(out.Slots, toSlotItem(s))
	}
	return out
}

