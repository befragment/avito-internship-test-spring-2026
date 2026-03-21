package room

import (
	"net/http"

	"github.com/avito-internships/test-backend-1-befragment/internal/handler/utils"
)

type listRoomsResponse struct {
	Rooms []roomResponse `json:"rooms"`
}

type roomResponse struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Capacity int    `json:"capacity"`
}

type Handler struct{}

func NewHandler() *Handler {
	return &Handler{}
}

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	resp := listRoomsResponse{
		Rooms: []roomResponse{
			{
				ID:       "11111111-1111-1111-1111-111111111111",
				Name:     "Переговорка 1",
				Capacity: 4,
			},
			{
				ID:       "22222222-2222-2222-2222-222222222222",
				Name:     "Переговорка 2",
				Capacity: 8,
			},
		},
	}

	utils.RespondWithJSON(w, http.StatusOK, resp)
}
