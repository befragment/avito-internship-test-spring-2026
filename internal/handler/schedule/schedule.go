package schedule

import (
	"encoding/json"
	"net/http"

	"github.com/avito-internships/test-backend-1-befragment/internal/handler/utils"
	schedulecreate "github.com/avito-internships/test-backend-1-befragment/internal/usecase/schedule/create"
	jwtctx "github.com/avito-internships/test-backend-1-befragment/pkg/auth/jwtprovider"
	"github.com/go-chi/chi/v5"
)

type ScheduleHandler struct {
	createUC createScheduleUsecase
}

func NewScheduleHandler(createUC createScheduleUsecase) *ScheduleHandler {
	return &ScheduleHandler{createUC: createUC}
}

// Create godoc
// @Summary Создать расписание переговорки (только admin)
// @Tags Schedules
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param roomId path string true "Room ID"
// @Param request body CreateScheduleRequest true "данные расписания"
// @Success 201 {object} CreateScheduleResponse
// @Failure 400 {object} utils.ErrorResponse
// @Failure 401 {object} utils.ErrorResponse
// @Failure 403 {object} utils.ErrorResponse
// @Failure 404 {object} utils.ErrorResponse
// @Failure 409 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /rooms/{roomId}/schedule/create [post]
func (h *ScheduleHandler) Create(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	p, ok := jwtctx.PrincipalFromContext(ctx)
	if !ok || p == nil {
		utils.RespondUnauthorized(w, "unauthorized")
		return
	}

	var req CreateScheduleRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.RespondBadRequest(w, "invalid request body")
		return
	}
	roomID := chi.URLParam(r, "roomId")
	if roomID == "" {
		utils.RespondBadRequest(w, "room id is required")
		return
	}

	in := schedulecreate.ScheduleCreateIn{
		RoomID:     roomID,
		DaysOfWeek: req.DaysOfWeek,
	}

	startTime, err := parseTimeOfDay(req.StartTime)
	if err != nil {
		utils.RespondBadRequest(w, err.Error())
		return
	}

	endTime, err := parseTimeOfDay(req.EndTime)
	if err != nil {
		utils.RespondBadRequest(w, err.Error())
		return
	}
	in.StartTime = startTime
	in.EndTime = endTime

	sch, err := h.createUC.Create(ctx, in, *p)
	if err != nil {
		handleCreateScheduleError(w, err)
		return
	}

	utils.RespondWithJSON(w, http.StatusCreated, toCreateScheduleResponse(sch))
}
