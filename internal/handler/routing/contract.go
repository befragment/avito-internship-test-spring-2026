package routing

import (
	"context"
	"net/http"

	"github.com/avito-internships/test-backend-1-befragment/pkg/auth/principal"
)

type dummyAuthHandler interface {
	Authenticate(w http.ResponseWriter, r *http.Request)
}

type authHandler interface {
	Register(w http.ResponseWriter, r *http.Request)
	Login(w http.ResponseWriter, r *http.Request)
}

type roomsHandler interface {
	List(w http.ResponseWriter, r *http.Request)
	Create(w http.ResponseWriter, r *http.Request)
}

type schedulesHandler interface {
	Create(w http.ResponseWriter, r *http.Request)
}

type slotsHandler interface {
	Fetch(w http.ResponseWriter, r *http.Request)
}

type bookingsHandler interface {
	Create(w http.ResponseWriter, r *http.Request)
	FetchAdmin(w http.ResponseWriter, r *http.Request)
	FetchUser(w http.ResponseWriter, r *http.Request)
	Cancel(w http.ResponseWriter, r *http.Request)
}

type tokenProvider interface {
	Parse(ctx context.Context, token string) (*principal.Principal, error)
}

type pathNormalizer interface {
	Normalize(r *http.Request) string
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
