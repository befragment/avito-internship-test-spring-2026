//go:generate mockgen -source ${GOFILE} -package ${GOPACKAGE}_test -destination mocks_test.go
package dummy

import "context"

type dummyAuthUsecase interface {
	GenerateToken(ctx context.Context, role string) (string, error)
}
