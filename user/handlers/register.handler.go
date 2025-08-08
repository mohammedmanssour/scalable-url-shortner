package handlers

import (
	"fmt"
	"net/http"
	"time"

	"mohammedmanssour.me/tinyurl/user/requests"
	"mohammedmanssour.me/tinyurl/user/services"
	"mohammedmanssour.me/tinyurl/zookeeper"

	"github.com/go-chi/render"
	"golang.org/x/crypto/bcrypt"
)

// RegisterHandler handles user registration
func RegisterHandler(res http.ResponseWriter, req *http.Request) {
	registerRequest := &requests.RegisterRequest{}
	if err := render.Bind(req, registerRequest); err != nil {
		render.Status(req, http.StatusUnprocessableEntity)
		render.JSON(res, req, map[string]string{"error": err.Error()})
		return
	}

	zooKeeper, ok := zookeeper.GetZooKeeper(req.Context())
	if !ok {
		render.Status(req, http.StatusInternalServerError)
		render.JSON(res, req, map[string]string{"error": "database connection not available"})
		return
	}

	shard, err := zooKeeper.Select()
	if err != nil {
		render.Status(req, http.StatusInternalServerError)
		render.JSON(res, req, map[string]string{"error": "failed to select database shard"})
		return
	}

	session, err := shard.NewSession()
	if err != nil {
		fmt.Printf("Validation complete %s\n", err)
		render.Status(req, http.StatusInternalServerError)
		render.JSON(res, req, map[string]string{"error": "failed to create database session"})
		return
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(registerRequest.Password), bcrypt.DefaultCost)
	if err != nil {
		render.Status(req, http.StatusInternalServerError)
		render.JSON(res, req, map[string]string{"error": "failed to hash password"})
		return
	}

	// Create the user and get the ID using RETURNING
	var userID int64
	err = session.InsertInto("users").
		Columns("name", "email", "password", "timezone", "created_at", "updated_at").
		Values(registerRequest.Name, registerRequest.Email, string(hashedPassword), registerRequest.Timezone, time.Now(), time.Now()).
		Returning("id").
		Load(&userID)
	if err != nil {
		fmt.Println(err)
		render.Status(req, http.StatusInternalServerError)
		render.JSON(res, req, map[string]string{"error": "failed to create user"})
		return
	}

	// Register email in the lookup table asynchronously
	go func() {
		userService := services.NewUserService(zooKeeper)
		err := userService.RegisterEmailLookup(registerRequest.Email, userID, shard.ID)
		if err != nil {
			// Log the error but don't block the response
			// TODO: Add proper logging here
			_ = err
		}
	}()

	res.WriteHeader(http.StatusNoContent)
}
