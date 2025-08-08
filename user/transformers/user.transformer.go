package transformers

import (
	"net/http"
	"time"

	"mohammedmanssour.me/tinyurl/user/models"
)

// UserResponse represents the user data returned in API responses
type UserResponse struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	Timezone  string    `json:"timezone"`
	CreatedAt time.Time `json:"created_at"`

	Meta map[string]interface{} `json:"meta,omitempty"`
}

// ToResponse transforms a User model to UserResponse (excluding sensitive data)
func NewUserResponse(user *models.User) *UserResponse {
	return &UserResponse{
		ID:        user.ID,
		Name:      user.Name,
		Email:     user.Email,
		Timezone:  user.Timezone,
		CreatedAt: user.CreatedAt,
	}
}

func (rd *UserResponse) Render(res http.ResponseWriter, req *http.Request) error {
	return nil
}
