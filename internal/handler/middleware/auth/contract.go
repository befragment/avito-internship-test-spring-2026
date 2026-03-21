package middleware

import (
	"context"

	auth "github.com/avito-internships/test-backend-1-befragment/pkg/auth/jwt"
)

type tokenProvider interface {
	Parse(ctx context.Context, token string) (*auth.Principal, error)
}

type logger interface {
	Debug(args ...interface{})
	Debugf(format string, args ...interface{})
	Debugw(msg string, keysAndValues ...interface{})

	Info(args ...interface{})
	Infof(format string, args ...interface{})

	Warn(args ...interface{})
	Warnf(format string, args ...interface{})

	Error(args ...interface{})
	Errorf(format string, args ...interface{})

	Fatal(args ...interface{})
	Fatalf(format string, args ...interface{})
}
