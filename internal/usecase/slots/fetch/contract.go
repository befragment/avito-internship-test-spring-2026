//go:generate mockgen -source ${GOFILE} -package ${GOPACKAGE}_test -destination mocks_test.go
package fetch

import (
	"context"
	"time"

	"github.com/avito-internships/test-backend-1-befragment/internal/domain"
)

type slotRepository interface {
	GetAvailableByRoomAndDate(
		ctx context.Context, roomID string, date time.Time,
	) ([]domain.Slot, error)
}

type roomRepository interface {
	ExistsByID(ctx context.Context, roomID string) (bool, error)
}
