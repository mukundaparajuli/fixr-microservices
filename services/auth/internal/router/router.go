package router

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"github.com/mukundaparajuli/fixr/auth/internal/handler"
)

type RouterDeps struct {
	AuthHandler *handler.AuthHandler
}

func NewRouter(deps RouterDeps) http.Handler {
	r := chi.NewRouter()

	// Global middlewares
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	// Health check
	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("OK"))
	})

	// Auth routes
	r.Route("/auth", func(r chi.Router) {
		r.Post("/login", deps.AuthHandler.Login)
		r.Post("/logout", deps.AuthHandler.Logout)
		r.Post("/refresh", deps.AuthHandler.RefreshToken)
		r.Post("/forgot-password", deps.AuthHandler.ForgotPassword)
		r.Post("/reset-password", deps.AuthHandler.ResetPassword)
	})

	return r
}
