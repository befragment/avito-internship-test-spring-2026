package create

import (
	"context"
	"time"

	"github.com/avito-internships/test-backend-1-befragment/internal/domain"
)

type roomRepository interface {
	Create(ctx context.Context, room domain.Room) error
}

type uuidGen interface {
	New() string
}

type clock interface {
	Now() time.Time
}
