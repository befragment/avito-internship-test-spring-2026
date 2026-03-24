package auth

import (
	"errors"
	"net/http"

	"github.com/avito-internships/test-backend-1-befragment/internal/domain"
	"github.com/avito-internships/test-backend-1-befragment/internal/handler/utils"
)

func handleLoginError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, domain.ErrInvalidCredentials):
		utils.RespondUnauthorized(w, "invalid request")
	default:
		utils.RespondInternalServerError(w, err)
	}
}

func handleRegisterError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, domain.ErrUserAlreadyExists):
		utils.RespondBadRequest(w, "invalid request")
	default:
		utils.RespondInternalServerError(w, err)
	}
}
