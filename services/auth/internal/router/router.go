package router

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"github.com/mukundaparajuli/fixr/auth/internal/handler"
	sharedmiddleware "github.com/mukundaparajuli/fixr/shared/middleware"
)

type RouterDeps struct {
	AuthHandler *handler.AuthHandler
	JWTSecret   string
}

func NewRouter(deps RouterDeps) http.Handler {
	r := chi.NewRouter()

	// Global middlewares
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]string{
			"status":  "ok",
			"service": "auth",
		})
	})

	authMiddleware := sharedmiddleware.NewAuthMiddleware(deps.JWTSecret)

	// Public auth routes
	r.Post("/register", deps.AuthHandler.Register)
	r.Post("/login", deps.AuthHandler.Login)
	r.Post("/logout", deps.AuthHandler.Logout)
	r.Post("/refresh", deps.AuthHandler.RefreshToken)
	r.Post("/forgot-password", deps.AuthHandler.ForgotPassword)
	r.Post("/reset-password", deps.AuthHandler.ResetPassword)

	// Protected auth routes
	r.With(authMiddleware.Authenticate).Get("/me", deps.AuthHandler.Me)

	return r
}
