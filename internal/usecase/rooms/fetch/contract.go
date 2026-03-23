//go:generate mockgen -source ${GOFILE} -package ${GOPACKAGE}_test -destination mocks_test.go
package fetch

import (
	"context"

	"github.com/avito-internships/test-backend-1-befragment/internal/domain"
)

type roomRepository interface {
	GetAll(ctx context.Context) ([]domain.Room, error)
}
