package tokenurl

import (
	"mohammedmanssour.me/tinyurl/tokenurl/handlers"
	"mohammedmanssour.me/tinyurl/user/middleware"

	"github.com/go-chi/chi/v5"
)

// Routes creates and returns the tokenurl routes
func Routes(router chi.Router) {
	router.Get("/{shortCode}", handlers.RedirectHandler)

	router.Group(func(router chi.Router) {
		router.Use(middleware.AuthMiddleware)

		router.Post("/api/url", handlers.ShortenUrlHandler)
	})
}
