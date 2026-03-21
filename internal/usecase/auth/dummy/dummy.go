package dummy

import (
	"context"

	"github.com/avito-internships/test-backend-1-befragment/internal/domain"
)

type DummyAuthUsecase struct {
	tp tokenProvider
}

var (
	dummyUser  = "11111111-1111-1111-1111-111111111111"
	dummyAdmin = "22222222-2222-2222-2222-222222222222"
)

func NewDummyAuthUsecase(tp tokenProvider) *DummyAuthUsecase {
	return &DummyAuthUsecase{tp: tp}
}

func (uc *DummyAuthUsecase) GenerateToken(ctx context.Context, role string) (string, error) {
	var userID string

	switch role {
	case domain.RoleUser:
		userID = dummyUser
	case domain.RoleAdmin:
		userID = dummyAdmin
	default:
		return "", domain.ErrInvalidRole
	}

	token, err := uc.tp.Generate(ctx, userID, role)
	if err != nil {
		return "", err
	}

	return token, nil
}
