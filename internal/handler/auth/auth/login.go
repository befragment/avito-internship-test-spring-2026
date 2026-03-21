package auth

import (
	"encoding/json"
	"net/http"

	"github.com/avito-internships/test-backend-1-befragment/internal/handler/utils"
)

type AuthHandler struct {
	uc authUsecase
}

func NewAuthHandler(uc authUsecase) *AuthHandler {
	return &AuthHandler{uc: uc}
}

func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	var req requestRegister
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.RespondWithError(w, http.StatusBadRequest, utils.ErrCodeInvalidRequest, err.Error())
		return
	}
	user, err := h.uc.Register(ctx, req.Email, req.Password, req.Role)
	if err != nil {
		// TODO: handle these errors
		return
	}
	utils.RespondWithJSON(w, http.StatusCreated, toRegisterResponse(user))
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	var req requestLogin
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.RespondWithError(w, http.StatusBadRequest, utils.ErrCodeInvalidRequest, err.Error())
		return
	}
	user, err := h.uc.Login(ctx, req.Email, req.Password)
	if err != nil {
		// TODO: handle these errors
		return
	}
	utils.RespondWithJSON(w, http.StatusCreated, toLoginResponse(user))
}
