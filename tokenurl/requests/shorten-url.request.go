package requests

import (
	"context"
	"crypto/sha256"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"mohammedmanssour.me/tinyurl/user/middleware"
	"mohammedmanssour.me/tinyurl/utils"
	"mohammedmanssour.me/tinyurl/zookeeper"

	"github.com/go-playground/validator/v10"
)

// ShortenUrlRequest represents the request payload for shortening a URL
type ShortenUrlRequest struct {
	URL string `json:"url" validate:"required,url"`
}

var validate = validator.New()

// Bind implements the render.Binder interface for request binding and validation
func (req *ShortenUrlRequest) Bind(httpRequest *http.Request) error {
	err := validate.Struct(req)
	if err != nil {
		return err
	}

	req.enforceHttps()

	// Validate URL host and prevent infinite cycles
	err = req.validateURLHost(httpRequest.Context())
	if err != nil {
		return err
	}

	// Check uniqueness within user's shard
	err = req.validateURLUnique(httpRequest.Context())
	if err != nil {
		return err
	}

	return nil
}

// validateURLHost checks if the URL has a valid host and prevents infinite redirect cycles
func (req *ShortenUrlRequest) validateURLHost(ctx context.Context) error {
	parsedURL, err := url.Parse(req.URL)
	if err != nil {
		return fmt.Errorf("invalid URL format: %w", err)
	}

	// Check if host is empty
	if parsedURL.Host == "" {
		return fmt.Errorf("URL must have a valid host")
	}

	// Get app configuration to check against our own URL
	config, ok := utils.GetConfig(ctx)
	if !ok {
		return fmt.Errorf("application configuration not available")
	}

	// Parse the app URL to get our host
	appURL, err := url.Parse(config.AppUrl)
	if err != nil {
		return fmt.Errorf("invalid application URL configuration")
	}

	// Prevent infinite redirect cycles by checking if the URL points to our own service
	if parsedURL.Host == appURL.Host {
		return fmt.Errorf("cannot shorten URLs that point to this service to prevent infinite redirect cycles")
	}

	return nil
}

// hashURL creates a SHA256 hash of the cleaned URL for uniqueness checking
func (req *ShortenUrlRequest) hashURL() string {
	hash := sha256.Sum256([]byte(req.URL))
	return fmt.Sprintf("%x", hash)
}

// validateURLUnique checks if the user has already shortened this URL in their shard
func (req *ShortenUrlRequest) validateURLUnique(ctx context.Context) error {
	userID, ok := middleware.GetUserID(ctx)
	if !ok {
		return fmt.Errorf("user authentication required")
	}

	zooKeeper, ok := zookeeper.GetZooKeeper(ctx)
	if !ok {
		return fmt.Errorf("database connection not available")
	}

	// Extract shard ID from user ID
	shardID, err := zooKeeper.ExtractShardIDFromUserID(userID)
	if err != nil {
		return fmt.Errorf("failed to extract shard ID: %w", err)
	}

	// Get the user's shard
	shard, err := zooKeeper.GetShared(shardID)
	if err != nil {
		return fmt.Errorf("failed to get user shard: %w", err)
	}

	// Create session for the user's shard
	session, err := shard.NewSession()
	if err != nil {
		return fmt.Errorf("failed to create database session: %w", err)
	}

	// Check if URL hash already exists for this user
	urlHash := req.hashURL()
	var count int
	err = session.Select("COUNT(*)").
		From("token_urls").
		Where("user_id = ? AND hash = ?", userID, urlHash).
		LoadOne(&count)

	if err != nil {
		return fmt.Errorf("failed to check URL uniqueness: %w", err)
	}

	if count > 0 {
		return fmt.Errorf("URL already shortened by this user")
	}

	return nil
}

func (req *ShortenUrlRequest) enforceHttps() {
	urlStr := strings.TrimSpace(req.URL)

	if strings.HasPrefix(urlStr, "https://") {
		return
	}

	urlStr = strings.TrimPrefix(urlStr, "http://")
	req.URL = "https://" + urlStr
}

// GetURLHash returns the hash of the cleaned URL
func (req *ShortenUrlRequest) GetURLHash() string {
	return req.hashURL()
}
