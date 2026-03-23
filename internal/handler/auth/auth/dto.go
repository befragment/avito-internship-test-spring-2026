package auth

import (
	"time"

	"github.com/avito-internships/test-backend-1-befragment/internal/domain"
)

type RequestRegister struct {
	Email    string `json:"email" example:"user@example.com" format:"email"`
	Password string `json:"password" example:"password123"`
	Role     string `json:"role" example:"user" enums:"admin,user"`
}

type RequestLogin struct {
	Email    string `json:"email" example:"user@example.com" format:"email"`
	Password string `json:"password" example:"password123"`
}

type ResponseRegister struct {
	User UserResponse `json:"user"`
}

type ResponseLogin struct {
	Token string `json:"token"`
}

type UserResponse struct {
	ID        string `json:"id"`
	Email     string `json:"email"`
	Role      string `json:"role" enums:"admin,user" example:"user"`
	CreatedAt string `json:"createdAt" example:"2026-03-23T00:00:00Z"`
}

func toRegisterResponse(user domain.User) ResponseRegister {
	return ResponseRegister{
		User: toUserResponse(user),
	}
}

func toLoginResponse(token string) ResponseLogin {
	return ResponseLogin{
		Token: token,
	}
}

func toUserResponse(user domain.User) UserResponse {
	return UserResponse{
		ID:        user.ID,
		Email:     user.Email,
		Role:      string(user.Role),
		CreatedAt: user.CreatedAt.UTC().Format(time.RFC3339),
	}
}
