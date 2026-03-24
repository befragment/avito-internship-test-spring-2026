//go:generate mockgen -source ${GOFILE} -package ${GOPACKAGE}_test -destination mocks_test.go
package auth

import (
	"context"
	"time"

	"github.com/avito-internships/test-backend-1-befragment/internal/domain"
)

type userRepository interface {
	GetByEmail(ctx context.Context, email string) (domain.User, error)
	Create(ctx context.Context, user domain.User) error
}

type passwordHasher interface {
	Hash(ctx context.Context, password string) (string, error)
	Compare(ctx context.Context, hash, password string) error
}

type uuidGen interface {
	New() string
}

type jwtprovider interface {
	Generate(ctx context.Context, userID, role string) (string, error)
}

type clock interface {
	Now() time.Time
}
