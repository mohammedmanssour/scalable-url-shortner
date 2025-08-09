package handlers

import (
	"errors"
	"net/http"
	"time"

	"mohammedmanssour.me/tinyurl/tokenurl/models"
	"mohammedmanssour.me/tinyurl/tokenurl/requests"
	"mohammedmanssour.me/tinyurl/tokenurl/transformers"
	"mohammedmanssour.me/tinyurl/user/middleware"
	"mohammedmanssour.me/tinyurl/utils"
	"mohammedmanssour.me/tinyurl/zookeeper"

	"github.com/go-chi/render"
	"github.com/mattheath/base62"
)

// ShortenUrlHandler handles URL shortening requests
func ShortenUrlHandler(res http.ResponseWriter, req *http.Request) {
	shortenRequest := &requests.ShortenUrlRequest{}
	if err := render.Bind(req, shortenRequest); err != nil {
		_ = render.Render(res, req, utils.UnprocessableEntity(err))
		return
	}

	// Get user ID from middleware
	userID, ok := middleware.GetUserID(req.Context())
	if !ok {
		_ = render.Render(res, req, utils.Unauthorized())
		return
	}

	// Get database connection
	zooKeeper, ok := zookeeper.GetZooKeeper(req.Context())
	if !ok {
		_ = render.Render(res, req, utils.InternalServerError(errors.New("database connection not available")))
		return
	}

	// Extract shard ID from user ID
	shardID, err := zooKeeper.ExtractShardIDFromUserID(userID)
	if err != nil {
		_ = render.Render(res, req, utils.InternalServerError(errors.New("failed to extract shard ID")))
		return
	}

	// Get the user's shard
	shard, err := zooKeeper.GetShared(shardID)
	if err != nil {
		_ = render.Render(res, req, utils.InternalServerError(errors.New("failed to get user shard")))
		return
	}

	// Create session for the user's shard
	session, err := shard.NewSession()
	if err != nil {
		_ = render.Render(res, req, utils.InternalServerError(errors.New("failed to create database session")))
		return
	}

	// Insert the URL and get the ID using RETURNING
	var tokenUrlID int64
	urlHash := shortenRequest.GetURLHash()
	now := time.Now()

	err = session.InsertInto("token_urls").
		Columns("user_id", "original_url", "hash", "click_count", "created_at", "updated_at").
		Values(userID, shortenRequest.URL, urlHash, 0, now, now).
		Returning("id").
		Load(&tokenUrlID)
	if err != nil {
		_ = render.Render(res, req, utils.InternalServerError(errors.New("failed to create shortened URL")))
		return
	}

	// Generate short code from ID using base62
	shortCode := base62.EncodeInt64(tokenUrlID)

	// Create TokenUrl model for response
	tokenUrl := &models.TokenUrl{
		ID:          tokenUrlID,
		UserID:      userID,
		OriginalURL: shortenRequest.URL,
		ClickCount:  0,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	// Get app configuration for base URL
	config, ok := utils.GetConfig(req.Context())
	if !ok {
		_ = render.Render(res, req, utils.InternalServerError(errors.New("application configuration not available")))
		return
	}

	// Create response using transformer
	response := transformers.NewShortenUrlResponse(tokenUrl, shortCode, config.AppUrl)

	_ = render.Render(res, req, response)
}
