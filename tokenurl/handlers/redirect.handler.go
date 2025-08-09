package handlers

import (
	"fmt"
	"net/http"

	"mohammedmanssour.me/tinyurl/tokenurl/models"
	"mohammedmanssour.me/tinyurl/zookeeper"

	"github.com/go-chi/chi/v5"
	"github.com/mattheath/base62"
)

// RedirectHandler handles URL redirection from short codes
func RedirectHandler(res http.ResponseWriter, req *http.Request) {
	shortCode := chi.URLParam(req, "shortCode")
	if shortCode == "" {
		http.Error(res, "Short code is required", http.StatusBadRequest)
		return
	}

	tokenUrlID := base62.DecodeToInt64(shortCode)
	if tokenUrlID == 0 {
		http.Error(res, "Invalid short code", http.StatusBadRequest)
		return
	}

	zooKeeper, ok := zookeeper.GetZooKeeper(req.Context())
	if !ok {
		http.Error(res, "Database connection not available", http.StatusInternalServerError)
		return
	}

	shardID, err := zooKeeper.ExtractShardIDFromID(tokenUrlID)
	if err != nil {
		http.Error(res, "Failed to extract shard ID", http.StatusInternalServerError)
		return
	}

	shard, err := zooKeeper.GetShared(shardID)
	if err != nil {
		http.Error(res, "Failed to get shard", http.StatusInternalServerError)
		return
	}

	session, err := shard.NewSession()
	if err != nil {
		http.Error(res, "Failed to create database session", http.StatusInternalServerError)
		return
	}

	var tokenUrl models.TokenUrl
	err = session.Select("id", "original_url", "click_count").
		From("token_urls").
		Where("id = ?", tokenUrlID).
		LoadOne(&tokenUrl)
	if err != nil {
		http.Error(res, "URL not found", http.StatusNotFound)
		return
	}

	result, err := session.Update("token_urls").
		IncrBy("click_count", 1).
		Where("id = ?", tokenUrlID).
		Exec()
	fmt.Println("error", err, result)

	http.Redirect(res, req, tokenUrl.OriginalURL, http.StatusMovedPermanently)
}
