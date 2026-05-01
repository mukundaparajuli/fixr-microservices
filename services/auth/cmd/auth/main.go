package main

import (
	"fmt"
	"net/http"

	"github.com/go-chi/chi/v5/middleware"
	"github.com/mukundaparajuli/fixr/auth/internal/config"
	"github.com/mukundaparajuli/fixr/auth/internal/database"
	"github.com/mukundaparajuli/fixr/auth/internal/router"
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

	// handle routes
	r := router.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Recoverer)

	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("OK"))
	})

	// pass service URLs from config

	log.Info().Msgf("AuthService is running on port %d", cfg.Server.Port)
	srv := &http.Server{
		Addr:    fmt.Sprintf(":%d", cfg.Server.Port),
		Handler: r,
	}

	if err := srv.ListenAndServe(); err != nil {
		log.Fatal().Err(err).Msg("Failed to start server")
	}
}
