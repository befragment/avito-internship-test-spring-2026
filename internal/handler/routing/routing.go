package routing

import (
	"github.com/avito-internships/test-backend-1-befragment/internal/domain"
	commonh "github.com/avito-internships/test-backend-1-befragment/internal/handler/common"
	amw "github.com/avito-internships/test-backend-1-befragment/internal/handler/middleware/auth"
	lmw "github.com/avito-internships/test-backend-1-befragment/internal/handler/middleware/logging"
	"github.com/go-chi/chi/v5"
	httpSwagger "github.com/swaggo/http-swagger"
)

func Router(
	logger logger,
	tp tokenProvider,
	pathNormalizer pathNormalizer,
	dummyauth dummyAuthHandler,
	roomsHandler roomsHandler,
	schedulesHandler schedulesHandler,
) *chi.Mux {
	r := chi.NewRouter()

	r.Use(lmw.LoggingMiddleware(logger, pathNormalizer))

	r.Get("/swagger/*", httpSwagger.WrapHandler)
	r.Get("/_info", commonh.Info)
	r.Post("/dummyLogin", dummyauth.Authenticate)

	r.Group(func(r chi.Router) {
		r.Use(amw.AuthMiddleware(tp, logger))

		r.With(
			amw.RequireAnyRole(logger, domain.RoleAdmin),
		).Get("/rooms/list", roomsHandler.List)

		r.With(
			amw.RequireAnyRole(logger, domain.RoleAdmin),
		).Post("/rooms/{roomId}/schedule/create", schedulesHandler.Create)
	})

	return r
}
