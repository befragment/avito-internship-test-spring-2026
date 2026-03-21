package dummy

import "context"

type dummyAuthUsecase interface {
	GenerateToken(ctx context.Context, role string) (string, error)
}
