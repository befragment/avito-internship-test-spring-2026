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
	authHandler authHandler,
	dummyauth dummyAuthHandler,
	roomsHandler roomsHandler,
	schedulesHandler schedulesHandler,
	slotsHandler slotsHandler,
	bookingsHandler bookingsHandler,
) *chi.Mux {
	r := chi.NewRouter()

	r.Use(lmw.LoggingMiddleware(logger, pathNormalizer))

	r.Get("/swagger/*", httpSwagger.WrapHandler)
	r.Get("/_info", commonh.Info)
	r.Post("/register", authHandler.Register)
	r.Post("/login", authHandler.Login)
	r.Post("/dummyLogin", dummyauth.Authenticate)

	r.Group(func(r chi.Router) {
		r.Use(amw.AuthMiddleware(tp, logger))

		r.With(
			amw.RequireAnyRole(logger, domain.RoleAdmin, domain.RoleUser),
		).Get("/rooms/list", roomsHandler.List)

		r.With(
			amw.RequireAnyRole(logger, domain.RoleAdmin),
		).Post("/rooms/create", roomsHandler.Create)

		r.With(
			amw.RequireAnyRole(logger, domain.RoleAdmin),
		).Post("/rooms/{roomId}/schedule/create", schedulesHandler.Create)

		r.With(
			amw.RequireAnyRole(logger, domain.RoleAdmin, domain.RoleUser),
		).Get("/rooms/{roomId}/slots/list", slotsHandler.Fetch)

		r.With(
			amw.RequireAnyRole(logger, domain.RoleUser),
		).Post("/bookings/create", bookingsHandler.Create)

		r.With(
			amw.RequireAnyRole(logger, domain.RoleAdmin),
		).Get("/bookings/list", bookingsHandler.FetchAdmin)

		r.With(
			amw.RequireAnyRole(logger, domain.RoleUser),
		).Get("/bookings/my", bookingsHandler.FetchUser)

		r.With(
			amw.RequireAnyRole(logger, domain.RoleUser),
		).Post("/bookings/{bookingId}/cancel", bookingsHandler.Cancel)
	})

	return r
}
