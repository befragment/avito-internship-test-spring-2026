package auth

import (
	"context"

	"github.com/avito-internships/test-backend-1-befragment/internal/domain"
)

type authUsecase interface {
	Register(ctx context.Context, email, password, role string) (domain.User, error)
	Login(ctx context.Context, email, password string) (string, error)
}
