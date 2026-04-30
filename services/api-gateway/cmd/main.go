package main

import (
	"fmt"

	"github.com/mukundaparajuli/fixr/api-gateway/internal/config"
)

func main() {
	cfg, err := config.LoadConfig()
	if err != nil {
		fmt.Printf("Error loading config: %v\n", err)
		return
	}
	fmt.Printf("Loaded config: %+v\n", cfg)
}

// func authRoutes() http.Handler {
// 	r := chi.NewRouter()
// 	r.Post("/login", func(w http.ResponseWriter, r *http.Request) {
// 		w.Write([]byte("Login endpoint"))
// 	})
// 	r.Post("/register", func(w http.ResponseWriter, r *http.Request) {
// 		w.Write([]byte("Register endpoint"))
// 	})
// 	return r
// }

// func servicesRoutes() http.Handler {
// 	r := chi.NewRouter()
// 	r.Get("/services", func(w http.ResponseWriter, r *http.Request) {
// 		w.Write([]byte("List of services"))
// 	})
// 	return r
// }
