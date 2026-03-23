package dummy

import (
	"net/http"

	"github.com/avito-internships/test-backend-1-befragment/internal/domain"
	"github.com/avito-internships/test-backend-1-befragment/internal/handler/utils"
)

func handleDummyLoginError(w http.ResponseWriter, err error) {
	switch err {
	case domain.ErrInvalidRole:
		utils.RespondBadRequest(w, "invalid request")
	default:
		utils.RespondInternalServerError(w, err)
	}
}	
