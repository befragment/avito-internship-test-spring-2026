package auth

import (
	"context"
	// "errors"

	"github.com/avito-internships/test-backend-1-befragment/internal/domain"
)

type AuthUsecase struct {
	userrepo userRepository
	passhasher passwordHasher
}

func NewAuthUseCase(ur userRepository, ph passwordHasher) *AuthUsecase {
	return &AuthUsecase{userrepo: ur, passhasher: ph}
}

func (uc *AuthUsecase) Register(ctx context.Context, email, password, role string) (domain.User, error) {
	// user, err := uc.userrepo.GetByEmail(ctx, email)
	// if err != nil {
	// 	if errors.Is(err, domain.ErrUserNotFound) {
	// 		return domain.User{}, domain.ErrUserNotFound
	// 	}
	// }
	return domain.User{}, nil
}