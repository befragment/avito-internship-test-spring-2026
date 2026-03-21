package auth

import (
	"time"

	"github.com/avito-internships/test-backend-1-befragment/internal/domain"
)

type requestRegister struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	Role     string `json:"role"`
}

type requestLogin struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type responseRegister struct {
	User userResponse `json:"user"`
}

type responseLogin struct {
	Token string `json:"token"`
}

type userResponse struct {
	ID        string `json:"id"`
	Email     string `json:"email"`
	Role      string `json:"role"`
	CreatedAt string `json:"createdAt"`
}

func toRegisterResponse(user domain.User) responseRegister {
	return responseRegister{
		User: toUserResponse(user),
	}
}

func toLoginResponse(token string) responseLogin {
	return responseLogin{
		Token: token,
	}
}

func toUserResponse(user domain.User) userResponse {
	return userResponse{
		ID:        user.ID,
		Email:     user.Email,
		Role:      string(user.Role),
		CreatedAt: user.CreatedAt.UTC().Format(time.RFC3339),
	}
}
