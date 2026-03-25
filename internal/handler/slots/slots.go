package slots

import (
	"net/http"
	"time"

	"github.com/avito-internships/test-backend-1-befragment/internal/handler/utils"
	fetchuc "github.com/avito-internships/test-backend-1-befragment/internal/usecase/slots/fetch"
	jwtctx "github.com/avito-internships/test-backend-1-befragment/pkg/auth/jwtprovider"
	"github.com/go-chi/chi/v5"
)

type SlotsHandler struct {
	fetchUC fetchAvailableSlotsUsecase
}

func NewSlotsHandler(fetchUC fetchAvailableSlotsUsecase) *SlotsHandler {
	return &SlotsHandler{fetchUC: fetchUC}
}

// Fetch godoc
// @Summary Список доступных для бронирования слотов по переговорке и дате (admin и user)
// @Tags Slots
// @Security BearerAuth
// @Produce json
// @Param roomId path string true "Room ID"
// @Param date query string true "Date in format ISO 8601 (YYYY-MM-DD)"
// @Success 200 {object} FetchAvailableSlotsResponse
// @Failure 400 {object} utils.ErrorResponse
// @Failure 401 {object} utils.ErrorResponse
// @Failure 403 {object} utils.ErrorResponse
// @Failure 404 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /rooms/{roomId}/slots/list [get]
func (h *SlotsHandler) Fetch(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	p, ok := jwtctx.PrincipalFromContext(ctx)
	if !ok || p == nil {
		utils.RespondUnauthorized(w, "unauthorized")
		return
	}

	roomID := chi.URLParam(r, "roomId")
	if roomID == "" {
		utils.RespondBadRequest(w, "room id is required")
		return
	}

	rawDate := r.URL.Query().Get("date")
	if rawDate == "" {
		utils.RespondBadRequest(w, "date is required")
		return
	}

	parsedDate, err := time.Parse("2006-01-02", rawDate)
	if err != nil {
		utils.RespondBadRequest(w, "invalid date")
		return
	}

	slots, err := h.fetchUC.Fetch(ctx, fetchuc.FetchAvailableSlotsIn{
		RoomID: roomID,
		Date:   parsedDate.UTC(),
	}, *p)
	if err != nil {
		handleFetchSlotsError(w, err)
		return
	}

	utils.RespondWithJSON(w, http.StatusOK, toFetchAvailableSlotsResponse(slots))
}

