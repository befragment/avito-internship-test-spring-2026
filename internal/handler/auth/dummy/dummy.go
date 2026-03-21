package dummy

import (
	"encoding/json"
	"net/http"

	"github.com/avito-internships/test-backend-1-befragment/internal/handler/utils"
)

type DummyAuthHandler struct {
	uc dummyAuthUsecase
}

func NewDummyAuthHandler(uc dummyAuthUsecase) *DummyAuthHandler {
	return &DummyAuthHandler{uc: uc}
}

// Authenticate godoc
// @Summary Получить тестовый JWT по роли
// @Tags Auth
// @Accept json
// @Produce json
// @Param request body DummyLoginRequest true "role payload"
// @Success 200 {object} DummyLoginResponse
// @Failure 400 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /dummyLogin [post]
func (h *DummyAuthHandler) Authenticate(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	var req DummyLoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.RespondWithError(w, http.StatusBadRequest, utils.ErrCodeInvalidRequest, err.Error())
		return
	}

	token, err := h.uc.GenerateToken(ctx, req.Role)
	if err != nil {
		// TODO: handle invalid role here
		utils.RespondInternalServerError(w, err)
		return
	}
	resp := toTokenResponse(token)
	utils.RespondWithJSON(w, http.StatusOK, resp)
}
