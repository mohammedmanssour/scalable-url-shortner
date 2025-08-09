package tokenurl

import (
	"mohammedmanssour.me/tinyurl/tokenurl/handlers"
	"mohammedmanssour.me/tinyurl/user/middleware"

	"github.com/go-chi/chi/v5"
)

// Routes creates and returns the tokenurl routes
func Routes(r chi.Router) {
	// r.Get("/{shortCode}", handlers.RedirectHandler)

	r.Group(func(r chi.Router) {
		r.Use(middleware.AuthMiddleware)

		r.Post("/api/url", handlers.ShortenUrlHandler)
	})
}
