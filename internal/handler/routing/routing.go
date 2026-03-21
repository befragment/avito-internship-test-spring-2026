package routing

import (
	commonh "github.com/avito-internships/test-backend-1-befragment/internal/handler/common"
	loggingmw "github.com/avito-internships/test-backend-1-befragment/internal/handler/middleware/logging"
	"github.com/go-chi/chi/v5"
	httpSwagger "github.com/swaggo/http-swagger"
)

func Router(
	logger logger,
	pathNormalizer pathNormalizer,
	dummyauth dummyAuthHandler,
) *chi.Mux {
	r := chi.NewRouter()
	r.Get("/swagger/*", httpSwagger.WrapHandler)

	r.Use(loggingmw.LoggingMiddleware(logger, pathNormalizer))

	r.Get("/_info", commonh.Info)
	r.Post("/dummyLogin", dummyauth.Authenticate)

	return r
}
