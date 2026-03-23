package fetch

import (
	"context"

	"github.com/avito-internships/test-backend-1-befragment/internal/domain"
)

type roomRepository interface {
	GetAll(ctx context.Context) ([]domain.Room, error)
}
