package router

import (
	"context"
	"net/http"
	"time"

	"github.com/SentimensRG/ctx/mergectx"
	"github.com/go-chi/chi/middleware"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/cors"
	"github.com/go-chi/httprate"
	"github.com/go-chi/render"
	"mohammedmanssour.me/tinyurl/tokenurl"
	"mohammedmanssour.me/tinyurl/user"
)

func WithContext(ctx context.Context) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			merged := mergectx.Join(r.Context(), ctx)
			next.ServeHTTP(w, r.WithContext(merged))
		})
	}
}

func Router(ctx context.Context) *chi.Mux {
	router := chi.NewRouter()
	router.Use(WithContext(ctx))

	router.Use(httprate.LimitByIP(100, 1*time.Second))

	router.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"https://*", "http://*"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS", "PATCH"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-CSRF-Token"},
		ExposedHeaders:   []string{"Link"},
		AllowCredentials: true,
		MaxAge:           300, // Maximum value not ignored by any of major browsers
	}))

	router.Use(middleware.Logger)
	router.Use(middleware.Recoverer)
	router.Use(middleware.RealIP)
	router.Use(render.SetContentType(render.ContentTypeJSON))
	router.Use(middleware.AllowContentEncoding("application/json"))
	router.Use(middleware.RedirectSlashes)

	user.Routes(router)
	tokenurl.Routes(router)

	return router
}
