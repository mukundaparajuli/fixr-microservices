package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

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
		os.Exit(1)
	}

	log := logger.NewLogger(logger.LoggerConfig{
		ServiceName: cfg.Service.ServiceName,
		Environment: cfg.Primary.Env,
		LogLevel:    cfg.Primary.LogLevel,
	})

	log.Info().Msg("API Gateway is starting up...")

	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(cmiddleware.CORS(cfg.Server.CorsAllowedOrigins))
	r.Use(cmiddleware.ZerologLogger(log))
	r.Use(middleware.Recoverer)
	r.Use(middleware.Timeout(30 * time.Second))

	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]string{
			"status":  "ok",
			"service": cfg.Service.ServiceName,
		})
	})

	r.Mount("/auth", serviceRoutes("/auth", cfg.Services.AuthServiceURL))
	r.Mount("/requests", serviceRoutes("/requests", cfg.Services.RequestsServiceURL))
	r.Mount("/payments", serviceRoutes("/payments", cfg.Services.PaymentsServiceURL))

	srv := &http.Server{
		Addr:         fmt.Sprintf(":%d", cfg.Server.Port),
		Handler:      r,
		ReadTimeout:  time.Duration(cfg.Server.ReadTimeout) * time.Second,
		WriteTimeout: time.Duration(cfg.Server.WriteTimeout) * time.Second,
		IdleTimeout:  time.Duration(cfg.Server.IdleTimeout) * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		log.Info().Msgf("API Gateway is running on port %d", cfg.Server.Port)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatal().Err(err).Msg("failed to start server")
		}
	}()

	<-ctx.Done()
	log.Info().Msg("shutting down API Gateway...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Error().Err(err).Msg("graceful shutdown failed")
	}
}

func serviceRoutes(prefix, target string) http.Handler {
	r := chi.NewRouter()
	p := proxy.NewReverseProxy(target)

	// Strip the gateway prefix so downstream services receive their native
	// paths (e.g. /auth/login -> /login, /requests/profile/user -> /profile/user).
	r.Handle("/*", http.StripPrefix(prefix, p))
	return r
}
