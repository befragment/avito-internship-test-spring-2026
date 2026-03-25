package dummy

import (
	"context"

	"github.com/avito-internships/test-backend-1-befragment/internal/domain"
	"github.com/avito-internships/test-backend-1-befragment/pkg/auth/principal"
)

type tokenProvider interface {
	Generate(_ context.Context, userID string, role string) (string, error)
	Parse(_ context.Context, tokenString string) (*principal.Principal, error)
}

type userRepository interface {
	GetByID(ctx context.Context, userID string) (domain.User, error)
}
