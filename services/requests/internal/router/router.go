package router

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/mukundaparajuli/fixr/requests/internal/handler"
)

type RouterDeps struct {
	ProfileHandler *handler.ProfileHandler
	RequestHandler *handler.RequestHandler
}

func NewRouter(deps RouterDeps) http.Handler {
	r := chi.NewRouter()

	// Global Middlewares
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	// Profile routes
	r.Route("/profile", func(r chi.Router) {
		r.Post("/user", deps.ProfileHandler.CreateUserProfile)
		r.Get("/user", deps.ProfileHandler.GetUserProfile)
		r.Put("/user", deps.ProfileHandler.UpdateUserProfile)
		r.Delete("/user", deps.ProfileHandler.DeleteUserProfile)

		r.Post("/fixr", deps.ProfileHandler.CreateFixrProfile)
		r.Get("/fixr", deps.ProfileHandler.GetFixrProfile)
		r.Put("/fixr", deps.ProfileHandler.UpdateFixrProfile)
		r.Delete("/fixr", deps.ProfileHandler.DeleteFixrProfile)
	})

	// Request routes
	r.Route("/request", func(r chi.Router) {
		r.Post("/", deps.RequestHandler.CreateRequest)
		r.Get("/{id}", deps.RequestHandler.GetRequest)
		r.Put("/{id}", deps.RequestHandler.UpdateRequest)
		r.Delete("/{id}", deps.RequestHandler.DeleteRequest)
	})
	return r
}
