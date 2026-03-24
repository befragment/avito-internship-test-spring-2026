package room

import (
	"errors"
	"net/http"

	"github.com/avito-internships/test-backend-1-befragment/internal/domain"
	"github.com/avito-internships/test-backend-1-befragment/internal/handler/utils"
)

func handleRoomCreateError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, domain.ErrInvalidCredentials):
		utils.RespondForbidden(w, "forbidden")
		return
	
	case errors.Is(err, domain.ErrInvalidRoomCapacity):
		utils.RespondBadRequest(w, err.Error())
		return
	default:
		utils.RespondInternalServerError(w, err)
	}
}

