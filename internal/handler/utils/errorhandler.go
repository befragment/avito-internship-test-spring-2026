package utils

import (
	"log"
	"net/http"
)

const (
	ErrCodeUnauthorized   = "UNAUTHORIZED"
	ErrCodeForbidden      = "FORBIDDEN"
	ErrCodeInvalidRequest = "INVALID_REQUEST"
	ErrCodeInternal       = "INTERNAL_ERROR"
	ErrInternalServer     = "internal server error"
)

type ErrorBody struct {
	Code    string `json:"code" example:"INVALID_REQUEST"`
	Message string `json:"message" example:"invalid request"`
}

type ErrorResponse struct {
	Error ErrorBody `json:"error"`
}

func RespondWithError(w http.ResponseWriter, httpStatus int, code, message string) {
	RespondWithJSON(w, httpStatus, ErrorResponse{
		Error: ErrorBody{
			Code:    code,
			Message: message,
		},
	})
}

func RespondBadRequest(w http.ResponseWriter, message string) {
	RespondWithError(w, http.StatusBadRequest, ErrCodeInvalidRequest, message)
}

func RespondUnauthorized(w http.ResponseWriter, message string) {
	RespondWithError(w, http.StatusUnauthorized, "UNAUTHORIZED", message)
}

func RespondForbidden(w http.ResponseWriter, message string) {
	RespondWithError(w, http.StatusForbidden, "FORBIDDEN", message)
}

func RespondNotFound(w http.ResponseWriter, message string) {
	RespondWithError(w, http.StatusNotFound, "NOT_FOUND", message)
}

func RespondConflict(w http.ResponseWriter, message string) {
	RespondWithError(w, http.StatusConflict, "CONFLICT", message)
}

func RespondInternalServerError(w http.ResponseWriter, err error) {
	if err != nil {
		log.Printf("internal server error: %v", err)
	}
	RespondWithError(w, http.StatusInternalServerError, ErrCodeInternal, ErrInternalServer)
}
