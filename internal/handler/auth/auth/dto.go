package auth

import (
	"time"

	"github.com/avito-internships/test-backend-1-befragment/internal/domain"
)

type RequestRegister struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	Role     string `json:"role"`
}

type RequestLogin struct {
	Email    string `json:"email"`
	Password string `json:"password"`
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
	Role      string `json:"role"`
	CreatedAt string `json:"createdAt"`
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
