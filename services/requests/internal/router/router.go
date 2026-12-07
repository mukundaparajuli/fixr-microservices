package router

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/mukundaparajuli/fixr/requests/internal/handler"
	sharedmiddleware "github.com/mukundaparajuli/fixr/shared/middleware"
)

type RouterDeps struct {
	ProfileHandler  *handler.ProfileHandler
	RequestHandler  *handler.RequestHandler
	CategoryHandler *handler.CategoryHandler
	VehicleHandler  *handler.VehicleHandler
	JWTSecret       string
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
			"service": "requests",
		})
	})

	authMiddleware := sharedmiddleware.NewAuthMiddleware(deps.JWTSecret)

	r.Group(func(r chi.Router) {
		r.Use(authMiddleware.Authenticate)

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
			r.Get("/", deps.RequestHandler.ListRequests)
			r.Get("/{id}", deps.RequestHandler.GetRequest)
			r.Put("/{id}", deps.RequestHandler.UpdateRequest)
			r.Delete("/{id}", deps.RequestHandler.DeleteRequest)
		})

		// Category routes
		r.Route("/category", func(r chi.Router) {
			r.Post("/", deps.CategoryHandler.CreateCategory)
			r.Get("/", deps.CategoryHandler.ListCategories)
			r.Get("/{id}", deps.CategoryHandler.GetCategory)
			r.Put("/{id}", deps.CategoryHandler.UpdateCategory)
			r.Delete("/{id}", deps.CategoryHandler.DeleteCategory)
		})

		// Vehicle routes
		r.Route("/vehicle", func(r chi.Router) {
			r.Post("/", deps.VehicleHandler.CreateVehicle)
			r.Get("/", deps.VehicleHandler.ListVehicles)
			r.Get("/{id}", deps.VehicleHandler.GetVehicle)
			r.Put("/{id}", deps.VehicleHandler.UpdateVehicle)
			r.Delete("/{id}", deps.VehicleHandler.DeleteVehicle)
		})
	})

	return r
}
