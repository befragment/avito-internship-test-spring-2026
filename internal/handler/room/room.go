package room

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/avito-internships/test-backend-1-befragment/internal/domain"
	"github.com/avito-internships/test-backend-1-befragment/internal/handler/utils"
	roomcreate "github.com/avito-internships/test-backend-1-befragment/internal/usecase/rooms/create"
	jwtctx "github.com/avito-internships/test-backend-1-befragment/pkg/auth/jwtprovider"
)

type RoomHandler struct {
	fetchUC  fetchRoomUsecase
	createUC createRoomUsecase
}

func NewRoomHandler(fetchUC fetchRoomUsecase, createUC createRoomUsecase) *RoomHandler {
	return &RoomHandler{fetchUC: fetchUC, createUC: createUC}
}

// List godoc
// @Summary Список переговорок (admin и user)
// @Tags Rooms
// @Security BearerAuth
// @Produce json
// @Success 200 {object} ListRoomsResponse
// @Failure 401 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /rooms/list [get]
func (h *RoomHandler) List(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	p, ok := jwtctx.PrincipalFromContext(ctx)
	if !ok || p == nil {
		utils.RespondUnauthorized(w, "unauthorized")
		return
	}

	rooms, err := h.fetchUC.Fetch(ctx, *p)
	if err != nil {
		if errors.Is(err, domain.ErrNotAllowed) {
			utils.RespondForbidden(w, err.Error())
			return
		}
		utils.RespondInternalServerError(w, err)
		return
	}

	utils.RespondWithJSON(w, http.StatusOK, toListRoomsResponse(rooms))
}

// Create godoc
// @Summary Создать переговорку (только admin)
// @Tags Rooms
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param request body CreateRoomBody true "данные переговорки"
// @Success 201 {object} CreateRoomResponse
// @Failure 400 {object} utils.ErrorResponse
// @Failure 401 {object} utils.ErrorResponse
// @Failure 403 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /rooms/create [post]
func (h *RoomHandler) Create(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	p, ok := jwtctx.PrincipalFromContext(ctx)
	if !ok || p == nil {
		utils.RespondUnauthorized(w, "unauthorized")
		return
	}

	var req CreateRoomBody
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.RespondBadRequest(w, err.Error())
		return
	}
	if strings.TrimSpace(req.Name) == "" {
		utils.RespondBadRequest(w, "name is required")
		return
	}

	in := roomcreate.RoomCreateIn{
		Name:        strings.TrimSpace(req.Name),
		Description: req.Description,
		Capacity:    req.Capacity,
	}

	room, err := h.createUC.Create(ctx, in, *p)
	if err != nil {
		if errors.Is(err, domain.ErrInvalidCredentials) {
			utils.RespondForbidden(w, "forbidden")
			return
		}
		if errors.Is(err, domain.ErrInvalidRoomCapacity) {
			utils.RespondBadRequest(w, err.Error())
			return
		}
		utils.RespondInternalServerError(w, err)
		return
	}

	utils.RespondWithJSON(w, http.StatusCreated, toCreateRoomResponse(room))
}
