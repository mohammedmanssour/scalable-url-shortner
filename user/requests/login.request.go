package requests

import (
	"net/http"
)

// LoginRequest represents the request payload for user login
type LoginRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,min=1"`
}

// Bind implements the render.Binder interface for request binding and validation
func (loginRequest *LoginRequest) Bind(httpRequest *http.Request) error {
	return validate.Struct(loginRequest)
}