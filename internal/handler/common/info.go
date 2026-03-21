package common

import "net/http"

// Info godoc
// @Summary Проверить работоспособность сервиса
// @Tags Common
// @Success 200
// @Router /_info [get]
func Info(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusOK)
}
