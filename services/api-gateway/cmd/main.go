package main

import (
	"fmt"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/mukundaparajuli/fixr/api-gateway/internal/config"
	"github.com/mukundaparajuli/fixr/shared/logger"
	"github.com/mukundaparajuli/fixr/shared/middleware"
)

func main() {
	cfg, err := config.LoadConfig()
	if err != nil {
		panic("Error occured while loading the config " + err.Error())
	}

	log := logger.NewLogger(cfg.Shared)
	log.Info().Msg("API Gateway service started")

	r := chi.NewRouter()
	r.Use(middleware.LoggingMiddleware(log))

	// public routes
	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("Health check endpoint"))
	})

	// public routes involving authentication
	r.Mount("/api/v1/auth", authRoutes())

	// private routes (require authentication) - add auth middleware here
	// TODO: Change after implementing auth middleware
	// r.With(middleware.AuthMiddleware).Mount("/api/v1/private", privateRoutes())

	srv := http.Server{
		Addr:    fmt.Sprintf(":%v", cfg.Server.Port),
		Handler: r,
	}
	srv.ListenAndServe()
}

func authRoutes() http.Handler {
	r := chi.NewRouter()
	r.Post("/login", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("Login endpoint"))
	})
	r.Post("/register", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("Register endpoint"))
	})
	return r
}

func servicesRoutes() http.Handler {
	r := chi.NewRouter()
	r.Get("/services", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("List of services"))
	})
	return r
}
