package schedule

import (
	"errors"
	"net/http"

	"github.com/avito-internships/test-backend-1-befragment/internal/domain"
	"github.com/avito-internships/test-backend-1-befragment/internal/handler/utils"
)

func handleCreateScheduleError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, domain.ErrForbidden):
		utils.RespondForbidden(w, err.Error())
	case errors.Is(err, domain.ErrInvalidRoomID),
		errors.Is(err, domain.ErrInvalidScheduleDaysRange),
		errors.Is(err, domain.ErrInvalidScheduleWindow):
		utils.RespondBadRequest(w, err.Error())
	case errors.Is(err, domain.ErrScheduleAlreadyExists):
		utils.RespondScheduleConflict(w, err.Error())
	case errors.Is(err, domain.ErrRoomNotFound):
		utils.RespondRoomNotFound(w, err.Error())
	default:
		utils.RespondInternalServerError(w, err)
	}
}
