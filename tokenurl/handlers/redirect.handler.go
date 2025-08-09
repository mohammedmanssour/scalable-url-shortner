package handlers

import (
	"net/http"

	"mohammedmanssour.me/tinyurl/tokenurl/repositories"

	"github.com/go-chi/chi/v5"
)

// RedirectHandler handles URL redirection from short codes
func RedirectHandler(res http.ResponseWriter, req *http.Request) {
	shortCode := chi.URLParam(req, "shortCode")
	if shortCode == "" {
		http.Error(res, "Short code is required", http.StatusBadRequest)
		return
	}

	urlRepo := repositories.NewURLRepository()
	tokenUrl, err := urlRepo.GetURLByShortCode(req.Context(), shortCode)
	if err != nil {
		http.Error(res, "URL not found", http.StatusNotFound)
		return
	}

	http.Redirect(res, req, tokenUrl.OriginalURL, http.StatusMovedPermanently)
}
