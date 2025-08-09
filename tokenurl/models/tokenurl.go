package models

import (
	"time"
)

// TokenUrl represents a shortened URL in the system
type TokenUrl struct {
	ID          int64     `db:"id"`
	UserID      int64     `db:"user_id"`
	OriginalURL string    `db:"original_url"`
	ClickCount  int64     `db:"click_count"`
	CreatedAt   time.Time `db:"created_at"`
	UpdatedAt   time.Time `db:"updated_at"`
}
