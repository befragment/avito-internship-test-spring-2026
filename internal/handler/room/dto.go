package room

import (
	"time"

	"github.com/avito-internships/test-backend-1-befragment/internal/domain"
)

// ListRoomsResponse — тело ответа GET /rooms/list (api.yaml).
type ListRoomsResponse struct {
	Rooms []RoomItem `json:"rooms"`
}

// RoomItem — элемент списка / ответа комнаты; поля как в components.schemas.Room (camelCase).
type RoomItem struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Description *string   `json:"description"`
	Capacity    *int      `json:"capacity"`
	CreatedAt   time.Time `json:"createdAt"`
}

// CreateRoomResponse — тело ответа POST /rooms/create (api.yaml).
type CreateRoomResponse struct {
	Room RoomItem `json:"room"`
}

// CreateRoomBody — тело POST /rooms/create (api.yaml).
type CreateRoomBody struct {
	Name        string  `json:"name"`
	Description *string `json:"description"`
	Capacity    *int    `json:"capacity"`
}

func toRoomItem(rm domain.Room) RoomItem {
	var desc *string
	if rm.Description != "" {
		d := rm.Description
		desc = &d
	}
	c := rm.Capacity
	cap := &c
	return RoomItem{
		ID:          rm.ID,
		Name:        rm.Name,
		Description: desc,
		Capacity:    cap,
		CreatedAt:   rm.CreatedAt,
	}
}

func toListRoomsResponse(rooms []domain.Room) ListRoomsResponse {
	out := ListRoomsResponse{Rooms: make([]RoomItem, 0, len(rooms))}
	for _, rm := range rooms {
		out.Rooms = append(out.Rooms, toRoomItem(rm))
	}
	return out
}

func toCreateRoomResponse(rm domain.Room) CreateRoomResponse {
	return CreateRoomResponse{Room: toRoomItem(rm)}
}
