package user

import (
	"mohammedmanssour.me/tinyurl/user/handlers"

	"github.com/go-chi/chi/v5"
)

// Routes creates and returns the user routes
func Routes(r chi.Router) {
	// User registration
	r.Post("/api/register", handlers.RegisterHandler)

	// User login
	r.Post("/api/login", handlers.LoginHandler)
}
