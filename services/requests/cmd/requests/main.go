package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/mukundaparajuli/fixr/requests/internal/config"
	"github.com/mukundaparajuli/fixr/requests/internal/database"
	"github.com/mukundaparajuli/fixr/requests/internal/handler"
	"github.com/mukundaparajuli/fixr/requests/internal/repository"
	"github.com/mukundaparajuli/fixr/requests/internal/router"
	"github.com/mukundaparajuli/fixr/requests/internal/service"
	"github.com/mukundaparajuli/fixr/shared/logger"
)

func main() {
	cfg, err := config.LoadConfig()
	if err != nil {
		fmt.Printf("Error loading config: %v\n", err)
		os.Exit(1)
	}

	log := logger.NewLogger(logger.LoggerConfig{
		ServiceName: cfg.Service.ServiceName,
		Environment: cfg.Primary.Env,
		LogLevel:    cfg.Primary.LogLevel,
	})
	log.Info().Msg("RequestsService is starting up...")

	db, err := database.New(cfg, &log)
	if err != nil {
		log.Fatal().Err(err).Msg("failed to connect to database")
	}
	defer db.Close()
	log.Info().Msg("successfully connected to the database")

	userProfileRepo := repository.NewUserProfileRepository(db)
	fixrProfileRepo := repository.NewFixrProfileRepository(db)
	categoryRepo := repository.NewCategoryRepository(db)
	requestRepo := repository.NewRequestRepository(db)
	vehicleRepo := repository.NewVehicleRepository(db)

	requestsService := service.NewRequestsService(
		userProfileRepo,
		fixrProfileRepo,
		categoryRepo,
		requestRepo,
		vehicleRepo,
	)

	requestsHandler := handler.NewRequestsHandler(requestsService)
	router := router.NewRouter(router.RouterDeps{
		ProfileHandler:  requestsHandler.ProfileHandler,
		RequestHandler:  requestsHandler.RequestHandler,
		CategoryHandler: handler.NewCategoryHandler(requestsService),
		VehicleHandler:  handler.NewVehicleHandler(requestsService),
		JWTSecret:       cfg.JWT.JWTSecret,
	})

	srv := &http.Server{
		Addr:         fmt.Sprintf(":%d", cfg.Server.Port),
		Handler:      router,
		ReadTimeout:  time.Duration(cfg.Server.ReadTimeout) * time.Second,
		WriteTimeout: time.Duration(cfg.Server.WriteTimeout) * time.Second,
		IdleTimeout:  time.Duration(cfg.Server.IdleTimeout) * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		log.Info().Msgf("RequestsService is running on port %d", cfg.Server.Port)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatal().Err(err).Msg("failed to start server")
		}
	}()

	<-ctx.Done()
	log.Info().Msg("shutting down RequestsService...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Error().Err(err).Msg("graceful shutdown failed")
	}
}
