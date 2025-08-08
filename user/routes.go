package user

import (
	"mohammedmanssour.me/tinyurl/user/handlers"

	"github.com/go-chi/chi/v5"
)

// Routes creates and returns the user routes
func Routes() chi.Router {
	r := chi.NewRouter()

	// User registration
	r.Post("/register", handlers.RegisterHandler)
	
	// User login
	r.Post("/login", handlers.LoginHandler)

	return r
}