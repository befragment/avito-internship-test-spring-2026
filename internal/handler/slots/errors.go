package slots

import (
	"errors"
	"net/http"

	"github.com/avito-internships/test-backend-1-befragment/internal/domain"
	"github.com/avito-internships/test-backend-1-befragment/internal/handler/utils"
)

func handleFetchSlotsError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, domain.ErrForbidden):
		utils.RespondForbidden(w, err.Error())
	case errors.Is(err, domain.ErrRoomNotFound):
		utils.RespondRoomNotFound(w, err.Error())
	default:
		utils.RespondInternalServerError(w, err)
	}
}
