package requests

import (
	"context"
	"fmt"
	"net/http"

	"mohammedmanssour.me/tinyurl/user/services"
	"mohammedmanssour.me/tinyurl/zookeeper"

	"github.com/go-playground/validator/v10"
)

// RegisterRequest represents the request payload for user registration
type RegisterRequest struct {
	Name            string `json:"name" validate:"required,min=2,max=255"`
	Email           string `json:"email" validate:"required,email,max=255"`
	Password        string `json:"password" validate:"required,min=8,max=255"`
	PasswordConfirm string `json:"password_confirmation" validate:"required,eqfield=Password"`
	Timezone        string `json:"timezone" validate:"required,max=100"`
}

var validate = validator.New()

// Bind implements the render.Binder interface for request binding and validation
func (registerRequest *RegisterRequest) Bind(httpRequest *http.Request) error {
	validationError := validate.Struct(registerRequest)
	if validationError != nil {
		return validationError
	}

	emailValidationError := registerRequest.validateEmailUnique(httpRequest.Context())
	if emailValidationError != nil {
		return emailValidationError
	}

	return nil
}

// validateEmailUnique checks if the email is already taken using the user service
func (registerRequest *RegisterRequest) validateEmailUnique(ctx context.Context) error {
	zooKeeper, ok := zookeeper.GetZooKeeper(ctx)
	if !ok {
		return fmt.Errorf("database connection not available")
	}

	userService := services.NewUserService(zooKeeper)

	emailTaken, err := userService.IsEmailTaken(registerRequest.Email)
	if err != nil {
		return fmt.Errorf("failed to check email uniqueness: %w", err)
	}

	if emailTaken {
		return fmt.Errorf("email already exists")
	}

	return nil
}
