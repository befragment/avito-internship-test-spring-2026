package middleware

import (
	"context"
	jwtauth "github.com/avito-internships/test-backend-1-befragment/pkg/auth/jwt"
)

type contextKey string

const principalKey contextKey = "principal"

func WithPrincipal(ctx context.Context, principal *jwtauth.Principal) context.Context {
	return context.WithValue(ctx, principalKey, principal)
}

func PrincipalFromContext(ctx context.Context) (*jwtauth.Principal, bool) {
	principal, ok := ctx.Value(principalKey).(*jwtauth.Principal)
	return principal, ok
}