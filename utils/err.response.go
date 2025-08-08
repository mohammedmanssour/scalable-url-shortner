package utils

import (
	"net/http"

	"github.com/go-chi/render"
)

type ErrResponse struct {
	Err            error `json:"-"`
	HTTPStatusCode int   `json:"-"`

	Message string `json:"message,omitempty"`
}

func (errResponse *ErrResponse) Render(res http.ResponseWriter, req *http.Request) error {
	render.Status(req, errResponse.HTTPStatusCode)
	if errResponse.Message == "" {
		errResponse.Message = errResponse.Err.Error()
	}
	return nil
}

func InternalServerError(err error) render.Renderer {
	return &ErrResponse{
		Err:            err,
		HTTPStatusCode: http.StatusInternalServerError,
	}
}

func Forbidden() render.Renderer {
	return &ErrResponse{
		Message:        "Forbidden",
		HTTPStatusCode: http.StatusForbidden,
	}
}

func Unauthorized() render.Renderer {
	return &ErrResponse{
		Message:        "Unauthorized",
		HTTPStatusCode: http.StatusUnauthorized,
	}
}

func UnprocessableEntity(err error) render.Renderer {
	return &ErrResponse{
		Err:            err,
		HTTPStatusCode: http.StatusUnprocessableEntity,
	}
}
