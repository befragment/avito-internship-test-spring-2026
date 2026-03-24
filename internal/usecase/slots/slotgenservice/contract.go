//go:generate mockgen -source ${GOFILE} -package ${GOPACKAGE}_test -destination mocks_test.go
package genservice

import (
	"context"
	"time"

	"github.com/avito-internships/test-backend-1-befragment/internal/domain"
)

type slotRepository interface {
	GetByRoomAndRange(ctx context.Context, roomID string, from, to time.Time) ([]domain.Slot, error)
	CreateMany(ctx context.Context, slots []domain.Slot) error
}

type uuidGen interface {
	New() string
}
