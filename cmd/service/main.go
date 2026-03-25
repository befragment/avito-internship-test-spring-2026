// @title Room Booking Service (Test Task)
// @version 1.0
// @description Сервис бронирования переговорок
// @host localhost:8080
// @BasePath /
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"time"

	_ "github.com/avito-internships/test-backend-1-befragment/docs"
	config "github.com/avito-internships/test-backend-1-befragment/internal/config"
	authh "github.com/avito-internships/test-backend-1-befragment/internal/handler/auth/auth"
	dummyh "github.com/avito-internships/test-backend-1-befragment/internal/handler/auth/dummy"
	bookingh "github.com/avito-internships/test-backend-1-befragment/internal/handler/booking"
	roomh "github.com/avito-internships/test-backend-1-befragment/internal/handler/room"
	routing "github.com/avito-internships/test-backend-1-befragment/internal/handler/routing"
	scheduleh "github.com/avito-internships/test-backend-1-befragment/internal/handler/schedule"
	slotsh "github.com/avito-internships/test-backend-1-befragment/internal/handler/slots"
	bookingrepo "github.com/avito-internships/test-backend-1-befragment/internal/repository/booking"
	roomrepo "github.com/avito-internships/test-backend-1-befragment/internal/repository/room"
	schedulerepo "github.com/avito-internships/test-backend-1-befragment/internal/repository/schedule"
	slotrepo "github.com/avito-internships/test-backend-1-befragment/internal/repository/slot"
	txmanagerrepo "github.com/avito-internships/test-backend-1-befragment/internal/repository/txmanager"
	userrepo "github.com/avito-internships/test-backend-1-befragment/internal/repository/user"
	authuc "github.com/avito-internships/test-backend-1-befragment/internal/usecase/auth/auth"
	dummyuc "github.com/avito-internships/test-backend-1-befragment/internal/usecase/auth/dummy"
	bookingcanceluc "github.com/avito-internships/test-backend-1-befragment/internal/usecase/booking/cancel"
	bookingcreateuc "github.com/avito-internships/test-backend-1-befragment/internal/usecase/booking/create"
	bookingfetchadminuc "github.com/avito-internships/test-backend-1-befragment/internal/usecase/booking/fetch/admin"
	bookingfetchuseruc "github.com/avito-internships/test-backend-1-befragment/internal/usecase/booking/fetch/user"
	roomcreateuc "github.com/avito-internships/test-backend-1-befragment/internal/usecase/rooms/create"
	roomfetchuc "github.com/avito-internships/test-backend-1-befragment/internal/usecase/rooms/fetch"
	schedulecreateuc "github.com/avito-internships/test-backend-1-befragment/internal/usecase/schedule/create"
	fetchslotsuc "github.com/avito-internships/test-backend-1-befragment/internal/usecase/slots/fetch"
	slotbackfill "github.com/avito-internships/test-backend-1-befragment/internal/usecase/slots/backfill"
	slotgenservice "github.com/avito-internships/test-backend-1-befragment/internal/usecase/slots/slotgenservice"
	jwtprovider "github.com/avito-internships/test-backend-1-befragment/pkg/auth/jwtprovider"
	clockprovider "github.com/avito-internships/test-backend-1-befragment/pkg/clock"
	bcrypt "github.com/avito-internships/test-backend-1-befragment/pkg/crypto/bcrypt"
	database "github.com/avito-internships/test-backend-1-befragment/pkg/database/postgres/pgx"
	l "github.com/avito-internships/test-backend-1-befragment/pkg/logger/zap"
	pathnorm "github.com/avito-internships/test-backend-1-befragment/pkg/routers/chi/normalizer"
	shutdown "github.com/avito-internships/test-backend-1-befragment/pkg/shutdown"
	uuidgen "github.com/avito-internships/test-backend-1-befragment/pkg/uuidgen"
)


func main() {
	ctx := shutdown.WaitForShutdown()

	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	logger, err := l.New(cfg.LogLevel)
	if err != nil {
		log.Fatalf("Failed to create logger: %v", err)
	}
	logger.Info(cfg.Port)

	pool := database.MustInitPool(cfg.PostgresDSN(), logger)
	defer pool.Close()

	clock := clockprovider.NewClock()
	uuidGenerator := uuidgen.NewUUIDGenerator()
	pathNormalizer := pathnorm.NewChiPathNormalizer()
	tokenProvider := jwtprovider.NewJWTProvider(cfg.JWTSecret, cfg.JWTTTL)
	passwordHasher := bcrypt.NewBcryptHasher(0)
	txManager := txmanagerrepo.NewManager(pool)

	userRepository := userrepo.NewUserRepository(pool)
	roomRepository := roomrepo.NewRoomRepository(pool)
	scheduleRepository := schedulerepo.NewScheduleRepository(pool)
	slotRepository := slotrepo.NewSlotRepository(pool)
	bookingRepository := bookingrepo.NewBookingRepository(pool)

	authUsecase := authuc.NewAuthUseCase(
		userRepository,
		passwordHasher,
		uuidGenerator,
		tokenProvider,
		clock,
	)
	dummyAuthUsecase := dummyuc.NewDummyAuthUsecase(tokenProvider, userRepository)
	fetchRoomUsecase := roomfetchuc.NewFetchRoomUsecase(roomRepository)
	createRoomUsecase := roomcreateuc.NewCreateRoomUsecase(roomRepository, uuidGenerator, clock)
	slotGenService := slotgenservice.NewSlotGenService(slotRepository, uuidGenerator)
	slotBackfillUsecase := slotbackfill.NewBackfillUsecase(scheduleRepository, slotGenService, clock, logger)
	go slotBackfillUsecase.Run(ctx, slotBackfillInterval)
	scheduleCreateUsecase := schedulecreateuc.NewScheduleCreateUsecase(
		scheduleRepository,
		slotGenService,
		uuidGenerator,
		clock,
		txManager,
	)
	bookingCancelUsecase := bookingcanceluc.NewBookingCancelUsecase(bookingRepository)
	bookingFetchAdminUsecase := bookingfetchadminuc.NewFetchBookingAdminUsecase(bookingRepository)
	bookingFetchUserUsecase := bookingfetchuseruc.NewFetchBookingsUserUsecase(bookingRepository, clock)
	bookingCreateUsecase := bookingcreateuc.NewBookingCreateUsecase(
		bookingRepository,
		slotRepository,
		uuidGenerator,
		clock,
		txManager,
	)
	fetchAvailableSlotsUsecase := fetchslotsuc.NewFetchAvailableSlotsUsecase(roomRepository, slotRepository)

	authHandler := authh.NewAuthHandler(authUsecase)
	dummyAuthHandler := dummyh.NewDummyAuthHandler(dummyAuthUsecase)
	roomHandler := roomh.NewRoomHandler(fetchRoomUsecase, createRoomUsecase)
	scheduleHandler := scheduleh.NewScheduleHandler(scheduleCreateUsecase)
	bookingHandler := bookingh.NewBookingHandler(
		bookingCancelUsecase,
		bookingFetchAdminUsecase,
		bookingFetchUserUsecase,
		bookingCreateUsecase,
	)
	slotsHandler := slotsh.NewSlotsHandler(fetchAvailableSlotsUsecase)

	router := routing.Router(
		logger,
		tokenProvider,
		pathNormalizer,
		authHandler,
		dummyAuthHandler,
		roomHandler,
		scheduleHandler,
		slotsHandler,
		bookingHandler,
	)
	logger.Info("Starting service...")
	go startServer(ctx, cfg.Port, router, logger)
	<-ctx.Done()
	logger.Info("Service stopped gracefully")
}


const slotBackfillInterval = 5 * time.Minute

func startServer(ctx context.Context, port string, handler http.Handler, logger *l.Logger) {
	srv := &http.Server{
		Addr:    port,
		Handler: handler,
	}

	serverErr := make(chan error, 1)
	go func() {
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			serverErr <- err
		}
		close(serverErr)
	}()

	select {
	case <-ctx.Done():
		logger.Info("Shutdown signal received")
	case err := <-serverErr:
		if err != nil {
			logger.Errorf("Server error: %v", err)
		}
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Errorf("error shutting down server: %v", err)
	}
}
