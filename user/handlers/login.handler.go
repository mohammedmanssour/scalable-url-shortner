package handlers

import (
	"errors"
	"net/http"
	"time"

	"mohammedmanssour.me/tinyurl/auth"
	"mohammedmanssour.me/tinyurl/user/requests"
	"mohammedmanssour.me/tinyurl/user/transformers"
	"mohammedmanssour.me/tinyurl/utils"
	"mohammedmanssour.me/tinyurl/zookeeper"

	"github.com/go-chi/render"
)

// LoginHandler handles user login
func LoginHandler(res http.ResponseWriter, req *http.Request) {
	loginRequest := &requests.LoginRequest{}
	if err := render.Bind(req, loginRequest); err != nil {
		_ = render.Render(res, req, utils.UnprocessableEntity(err))
		return
	}

	user, shardID, err := auth.Attempt(req.Context(), loginRequest.Email, loginRequest.Password)
	if err != nil {
		_ = render.Render(res, req, utils.Unauthorized())
		return
	}

	config, ok := utils.GetConfig(req.Context())
	if !ok {
		_ = render.Render(res, req, utils.InternalServerError(errors.New("configuration not available")))
		return
	}

	tokenDuration := time.Duration(config.TokenDuration) * time.Minute
	secret := utils.DecodeKey(config.AppKey)
	token, err := auth.CreateToken([]byte(secret), user.ID, tokenDuration)
	if err != nil {
		_ = render.Render(res, req, utils.InternalServerError(errors.New("failed to create token")))
		return
	}

	zooKeeper, ok := zookeeper.GetZooKeeper(req.Context())
	if !ok {
		_ = render.Render(res, req, utils.InternalServerError(errors.New("database connection not available")))
		return
	}

	shard, err := zooKeeper.GetShared(shardID)
	if err != nil {
		_ = render.Render(res, req, utils.InternalServerError(errors.New("failed to get user shard")))
		return
	}

	session, err := shard.NewSession()
	if err != nil {
		_ = render.Render(res, req, utils.InternalServerError(errors.New("failed to create database session")))
		return
	}

	// Store token in database
	tokenHash := auth.HashToken(token)
	expiresAt := time.Now().Add(tokenDuration)

	_, err = session.InsertInto("tokens").
		Columns("user_id", "token_hash", "expires_at").
		Values(user.ID, tokenHash, expiresAt).
		Exec()
	if err != nil {
		_ = render.Render(res, req, utils.InternalServerError(errors.New("failed to save token")))
		return
	}

	response := transformers.NewUserResponse(user)
	response.Meta = map[string]interface{}{
		"token": token,
	}

	_ = render.Render(res, req, response)
}
