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

// Register godoc
// @Summary Регистрация пользователя
// @Tags Auth
// @Accept json
// @Produce json
// @Param request body RequestRegister true "registration payload"
// @Success 201 {object} ResponseRegister
// @Failure 400 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /register [post]
func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	var req RequestRegister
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

// Login godoc
// @Summary Авторизация по email и паролю
// @Tags Auth
// @Accept json
// @Produce json
// @Param request body RequestLogin true "login payload"
// @Success 200 {object} ResponseLogin
// @Failure 401 {object} utils.ErrorResponse
// @Failure 400 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /login [post]
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	var req RequestLogin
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
