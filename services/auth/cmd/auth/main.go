package main

import (
	"fmt"
	"net/http"

	"github.com/mukundaparajuli/fixr/auth/internal/config"
	"github.com/mukundaparajuli/fixr/auth/internal/database"
	"github.com/mukundaparajuli/fixr/auth/internal/handler"
	"github.com/mukundaparajuli/fixr/auth/internal/repository"
	"github.com/mukundaparajuli/fixr/auth/internal/router"
	"github.com/mukundaparajuli/fixr/auth/internal/service"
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
	log.Info().Msg("AuthService is starting up...")

	// connect to the database
	db, err := database.New(cfg, &log)
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to connect to database")
	}
	defer db.Close()
	log.Info().Msg("Successfully connected to the database")

	userRepo := repository.NewUserRepository(db)
	refreshRepo := repository.NewRefreshTokenRepository(db)
	authTokenRepo := repository.NewAuthTokenRepository(db)

	passwordService := service.NewPasswordService()
	jwtService := service.NewJWTService(cfg.JWT.JWTSecret)
	refreshService := service.NewRefreshTokenService(refreshRepo)
	authService := service.NewAuthService(
		userRepo,
		refreshRepo,
		authTokenRepo,
		passwordService,
		jwtService,
		refreshService,
	)

	authHandler := handler.NewAuthHandler(authService)

	router := router.NewRouter(router.RouterDeps{
		AuthHandler: authHandler,
	})

	log.Info().Msgf("AuthService is running on port %d", cfg.Server.Port)
	srv := &http.Server{
		Addr:    fmt.Sprintf(":%d", cfg.Server.Port),
		Handler: router,
	}

	if err := srv.ListenAndServe(); err != nil {
		log.Fatal().Err(err).Msg("Failed to start server")
	}
}
