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
	dummyh "github.com/avito-internships/test-backend-1-befragment/internal/handler/auth/dummy"
	// room "github.com/avito-internships/test-backend-1-befragment/internal/handler/room"
	routing "github.com/avito-internships/test-backend-1-befragment/internal/handler/routing"
	dummyuc "github.com/avito-internships/test-backend-1-befragment/internal/usecase/auth/dummy"
	jwtprovider "github.com/avito-internships/test-backend-1-befragment/pkg/auth/jwtprovider"
	// clockprovider "github.com/avito-internships/test-backend-1-befragment/pkg/clock"
	l "github.com/avito-internships/test-backend-1-befragment/pkg/logger/zap"
	pathnorm "github.com/avito-internships/test-backend-1-befragment/pkg/routers/chi/normalizer"
	shutdown "github.com/avito-internships/test-backend-1-befragment/pkg/shutdown"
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

	// clock := clockprovider.NewClock()

	pathNormalizer := pathnorm.NewChiPathNormalizer()
	tokenProvider := jwtprovider.NewJWTProvider("123", 24*time.Hour) // TODO: remove hardcoded secret

	dummyAuthUsecase := dummyuc.NewDummyAuthUsecase(tokenProvider)
	dummyAuthHandler := dummyh.NewDummyAuthHandler(dummyAuthUsecase)


	router := routing.Router(logger, tokenProvider, pathNormalizer, dummyAuthHandler, nil)
	logger.Info("Starting service...")
	go startServer(ctx, cfg.Port, router, logger)
	<-ctx.Done()
	logger.Info("Service stopped gracefully")
}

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
