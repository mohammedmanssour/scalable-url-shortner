package transformers

import (
	"net/http"
	"time"

	"mohammedmanssour.me/tinyurl/tokenurl/models"
)

// ShortenUrlResponse represents the shortened URL data returned in API responses
type ShortenUrlResponse struct {
	ID          int64     `json:"id"`
	OriginalURL string    `json:"original_url"`
	ShortURL    string    `json:"short_url"`
	CreatedAt   time.Time `json:"created_at"`
}

// NewShortenUrlResponse transforms a TokenUrl model to ShortenUrlResponse
func NewShortenUrlResponse(tokenUrl *models.TokenUrl, shortCode string, baseURL string) *ShortenUrlResponse {
	return &ShortenUrlResponse{
		ID:          tokenUrl.ID,
		OriginalURL: tokenUrl.OriginalURL,
		ShortURL:    baseURL + "/" + shortCode,
		CreatedAt:   tokenUrl.CreatedAt,
	}
}

func (rd *ShortenUrlResponse) Render(res http.ResponseWriter, req *http.Request) error {
	return nil
}
