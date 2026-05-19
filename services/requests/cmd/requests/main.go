package main

import (
	"fmt"
	"net/http"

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
		return
	}

	log := logger.NewLogger(logger.LoggerConfig{
		ServiceName: cfg.Service.ServiceName,
		Environment: cfg.Primary.Env,
		LogLevel:    cfg.Primary.LogLevel,
	})
	log.Info().Msg("RequestsService is starting up...")

	// connect to the database
	db, err := database.New(cfg, &log)
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to connect to database")
	}
	defer db.Close()
	log.Info().Msg("Successfully connected to the database")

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
		ProfileHandler: requestsHandler.ProfileHandler,
		RequestHandler: requestsHandler.RequestHandler,
	})

	log.Info().Msgf("RequestsService is running on port %d", cfg.Server.Port)
	srv := &http.Server{
		Addr:    fmt.Sprintf(":%d", cfg.Server.Port),
		Handler: router,
	}

	if err := srv.ListenAndServe(); err != nil {
		log.Fatal().Err(err).Msg("Failed to start server")
	}
}
