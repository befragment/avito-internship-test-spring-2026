package schedule

import (
	"encoding/json"
	"net/http"

	"github.com/avito-internships/test-backend-1-befragment/internal/domain"
	"github.com/avito-internships/test-backend-1-befragment/internal/handler/utils"
	schedulecreate "github.com/avito-internships/test-backend-1-befragment/internal/usecase/schedule/create"
	jwtctx "github.com/avito-internships/test-backend-1-befragment/pkg/auth/jwtprovider"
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
// @Param request body CreateScheduleRequest true "данные расписания"
// @Success 201 {object} CreateScheduleResponse
// @Failure 400 {object} utils.ErrorResponse
// @Failure 401 {object} utils.ErrorResponse
// @Failure 403 {object} utils.ErrorResponse
// @Failure 409 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /schedules/create [post]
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

	in := schedulecreate.ScheduleCreateIn{
		RoomID:     req.RoomID,
		DaysOfWeek: req.DaysOfWeek,
		StartTime: domain.TimeOfDay{
			Hour:   req.StartTime.Hour,
			Minute: req.StartTime.Minute,
		},
		EndTime: domain.TimeOfDay{
			Hour:   req.EndTime.Hour,
			Minute: req.EndTime.Minute,
		},
	}

	sch, err := h.createUC.Create(ctx, in, *p)
	if err != nil {
		handleCreateScheduleError(w, err)
		return
	}

	utils.RespondWithJSON(w, http.StatusCreated, toCreateScheduleResponse(sch))
}
