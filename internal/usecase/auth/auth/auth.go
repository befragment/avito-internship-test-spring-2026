package auth

import (
	"context"
	"errors"

	"github.com/avito-internships/test-backend-1-befragment/internal/domain"
	"github.com/avito-internships/test-backend-1-befragment/pkg/crypto/bcrypt"
)

type AuthUsecase struct {
	userrepo   userRepository
	passhasher passwordHasher
	uuidg      uuidGen
	jwtp       jwtprovider
	clock      clock
}

func NewAuthUseCase(
	ur userRepository,
	ph passwordHasher,
	ug uuidGen,
	jp jwtprovider,
	clk clock,
) *AuthUsecase {
	return &AuthUsecase{
		userrepo:   ur,
		passhasher: ph,
		uuidg:      ug,
		jwtp:       jp,
		clock:      clk,
	}
}

func (uc *AuthUsecase) Register(ctx context.Context, email, password, role string) (domain.User, error) {
	_, err := uc.userrepo.GetByEmail(ctx, email)
	if err == nil {
		return domain.User{}, domain.ErrUserAlreadyExists
	}
	if !errors.Is(err, domain.ErrUserNotFound) {
		return domain.User{}, err
	}

	passwordHash, err := uc.passhasher.Hash(ctx, password)
	if err != nil {
		if errors.Is(err, bcrypt.ErrInvalidPassword) {
			return domain.User{}, domain.ErrInvalidCredentials
		}
		return domain.User{}, err
	}

	now := uc.clock.Now()
	user, err := domain.NewUser(
		uc.uuidg.New(),
		email,
		role,
		passwordHash,
		now,
	)

	if err != nil {
		return domain.User{}, err
	}

	if err := uc.userrepo.Create(ctx, user); err != nil {
		if errors.Is(err, domain.ErrUserAlreadyExists) {
			return domain.User{}, domain.ErrUserAlreadyExists
		}
		return domain.User{}, err
	}

	return user, nil
}

func (uc *AuthUsecase) Login(ctx context.Context, email, password string) (string, error) {
	user, err := uc.userrepo.GetByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, domain.ErrInvalidCredentials) || errors.Is(err, domain.ErrUserNotFound) {
			return "", domain.ErrInvalidCredentials
		}
		return "", err
	}

	err = uc.passhasher.Compare(ctx, user.PasswordHash, password)
	if err != nil {
		return "", domain.ErrInvalidCredentials
	}

	token, err := uc.jwtp.Generate(ctx, user.ID, user.Role)
	if err != nil {
		return "", err
	}
	return token, nil
}
