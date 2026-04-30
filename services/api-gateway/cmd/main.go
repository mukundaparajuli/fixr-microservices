package main

import (
	"fmt"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/mukundaparajuli/fixr/api-gateway/internal/config"
	cmiddleware "github.com/mukundaparajuli/fixr/api-gateway/internal/middleware"
	"github.com/mukundaparajuli/fixr/api-gateway/internal/proxy"
	"github.com/mukundaparajuli/fixr/shared/logger"
)

func main() {
	cfg, err := config.LoadConfig()
	if err != nil {
		fmt.Printf("Error loading config: %v\n", err)
		return
	}

	logger := logger.NewLogger(logger.LoggerConfig{
		ServiceName: cfg.Service.ServiceName,
		Environment: cfg.Primary.Env,
		LogLevel:    cfg.Primary.LogLevel,
	})

	logger.Info().Msg("API Gateway is starting up...")

	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(cmiddleware.ZerologLogger(logger))
	r.Use(middleware.Recoverer)

	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("OK"))
	})

	// pass service URLs from config
	r.Mount("/auth", authRoutes(cfg.Services.AuthServiceURL))

	logger.Info().Msgf("API Gateway is running on port %d", cfg.Server.Port)
	srv := &http.Server{
		Addr:    fmt.Sprintf(":%d", cfg.Server.Port),
		Handler: r,
	}

	if err := srv.ListenAndServe(); err != nil {
		logger.Fatal().Err(err).Msg("Failed to start server")
	}
}

func authRoutes(authServiceURL string) http.Handler {
	r := chi.NewRouter()
	p := proxy.NewReverseProxy(authServiceURL)

	// strips /auth prefix before forwarding, so auth service receives /login, /register, etc.
	r.Handle("/*", http.StripPrefix("/auth", p))
	return r
}
