package middleware

import (
	"net/http"
	"strings"

	"mohammedmanssour.me/tinyurl/auth"
	"mohammedmanssour.me/tinyurl/utils"

	"github.com/go-chi/render"
)

// AuthMiddleware is a chi middleware that validates authentication tokens
func AuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Extract token from Authorization header
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			_ = render.Render(w, r, utils.Forbidden())
			return
		}

		// Check if header starts with "Bearer "
		const bearerPrefix = "Bearer "
		if !strings.HasPrefix(authHeader, bearerPrefix) {
			_ = render.Render(w, r, utils.Forbidden())
			return
		}

		// Extract token
		token := strings.TrimPrefix(authHeader, bearerPrefix)
		if token == "" {
			_ = render.Render(w, r, utils.Forbidden())
			return
		}

		// Validate token using auth.Check
		if !auth.Check(r.Context(), token) {
			_ = render.Render(w, r, utils.Forbidden())
			return
		}

		// Token is valid, continue to next handler
		next.ServeHTTP(w, r)
	})
}
