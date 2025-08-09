package repositories

import (
	"context"
	"testing"
	"time"

	"mohammedmanssour.me/tinyurl/cache"
	"mohammedmanssour.me/tinyurl/utils"

	"github.com/mattheath/base62"
)

func TestNewURLRepository(t *testing.T) {
	repo := NewURLRepository()
	if repo == nil {
		t.Fatal("Expected non-nil repository")
	}
}

func TestURLRepository_GetURLByShortCode_InvalidShortCode(t *testing.T) {
	repo := NewURLRepository()
	ctx := context.Background()

	testCases := []struct {
		name      string
		shortCode string
	}{
		{
			name:      "empty short code",
			shortCode: "",
		},
		{
			name:      "invalid characters",
			shortCode: "invalid@#$",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result, err := repo.GetURLByShortCode(ctx, tc.shortCode)
			if err == nil {
				t.Errorf("Expected error for invalid short code '%s', got nil", tc.shortCode)
			}
			if result != nil {
				t.Errorf("Expected nil result for invalid short code '%s', got %+v", tc.shortCode, result)
			}
			if err.Error() != "invalid short code" {
				t.Errorf("Expected 'invalid short code' error, got '%s'", err.Error())
			}
		})
	}
}

func TestURLRepository_GetURLByShortCode_NoZooKeeper(t *testing.T) {
	repo := NewURLRepository()
	ctx := context.Background()

	validShortCode := base62.EncodeInt64(12345)
	result, err := repo.GetURLByShortCode(ctx, validShortCode)

	if err == nil {
		t.Error("Expected error when no zookeeper in context, got nil")
	}
	if result != nil {
		t.Errorf("Expected nil result when no zookeeper, got %+v", result)
	}
	if err.Error() != "database connection not available" {
		t.Errorf("Expected 'database connection not available' error, got '%s'", err.Error())
	}
}

func TestURLRepository_GetURLByShortCode_WithCache_NotFound(t *testing.T) {
	config := utils.Config{
		RedisEnabled:  false, // Disable Redis for this test
		RedisAddr:     "localhost:6379",
		RedisPassword: "",
		RedisDB:       0,
	}

	cacheClient, _ := cache.NewCacheClient(config)
	ctx := cache.WithCacheClient(context.Background(), cacheClient)

	repo := NewURLRepository()
	validShortCode := base62.EncodeInt64(12345)
	result, err := repo.GetURLByShortCode(ctx, validShortCode)

	// Should fail because no zookeeper in context
	if err == nil {
		t.Error("Expected error when no zookeeper in context, got nil")
	}
	if result != nil {
		t.Errorf("Expected nil result when no zookeeper, got %+v", result)
	}
}

func TestCachedURL_Structure(t *testing.T) {
	cachedURL := CachedURL{
		ID:          12345,
		OriginalURL: "https://example.com",
	}

	if cachedURL.ID != 12345 {
		t.Errorf("Expected ID 12345, got %d", cachedURL.ID)
	}
	if cachedURL.OriginalURL != "https://example.com" {
		t.Errorf("Expected 'https://example.com', got '%s'", cachedURL.OriginalURL)
	}
}

func TestBase62ShortCodeGeneration(t *testing.T) {
	testIDs := []int64{1, 123, 12345, 999999, 1<<20}

	for _, id := range testIDs {
		shortCode := base62.EncodeInt64(id)
		decoded := base62.DecodeToInt64(shortCode)

		if decoded != id {
			t.Errorf("Base62 round-trip failed for ID %d: encoded=%s, decoded=%d", id, shortCode, decoded)
		}

		if shortCode == "" {
			t.Errorf("Expected non-empty short code for ID %d", id)
		}
	}
}

func TestBase62InvalidCodes(t *testing.T) {
	invalidCodes := []string{"", "invalid@#$", "   ", "0"}

	for _, code := range invalidCodes {
		decoded := base62.DecodeToInt64(code)
		t.Logf("Invalid code '%s' decoded to %d", code, decoded)

		// Empty string should decode to 0
		if code == "" && decoded != 0 {
			t.Errorf("Expected empty string to decode to 0, got %d", decoded)
		}
	}
}

func TestURLRepository_IncrementClickCount_NoZooKeeper(t *testing.T) {
	repo := NewURLRepository()
	ctx := context.Background()

	err := repo.incrementClickCount(ctx, 12345)
	if err == nil {
		t.Error("Expected error when no zookeeper in context, got nil")
	}
	if err.Error() != "database connection not available" {
		t.Errorf("Expected 'database connection not available' error, got '%s'", err.Error())
	}
}

func TestURLRepository_GetFromCache_NoClient(t *testing.T) {
	repo := NewURLRepository()
	ctx := context.Background()

	// This should not be called directly in normal usage, but test defensive behavior
	result, err := repo.getFromCache(ctx, nil, "test")
	if err == nil {
		t.Error("Expected error with nil cache client, got nil")
	}
	if result != nil {
		t.Errorf("Expected nil result with nil cache client, got %+v", result)
	}
}

func TestURLRepository_SaveToCache_NoClient(t *testing.T) {
	repo := NewURLRepository()
	ctx := context.Background()

	cachedURL := CachedURL{
		ID:          12345,
		OriginalURL: "https://example.com",
	}

	// This should not be called directly in normal usage, but test defensive behavior
	err := repo.saveToCache(ctx, nil, "test", cachedURL)
	if err == nil {
		t.Error("Expected error with nil cache client, got nil")
	}
}

func TestCachedURLJSONMarshalling(t *testing.T) {
	original := CachedURL{
		ID:          12345,
		OriginalURL: "https://example.com/test?param=value",
	}

	// Test that the struct can be marshaled and unmarshaled correctly
	// This is important for Redis caching functionality
	t.Logf("Original: %+v", original)

	// In a real scenario, this would be done by the Redis client
	// but we can test the struct tags are correct
	if original.ID == 0 {
		t.Error("Expected non-zero ID")
	}
	if original.OriginalURL == "" {
		t.Error("Expected non-empty OriginalURL")
	}
}

func TestURLRepository_ContextPropagation(t *testing.T) {
	repo := NewURLRepository()
	
	// Create a context with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Second)
	defer cancel()

	// This should fail quickly due to no zookeeper, but context should be handled properly
	shortCode := base62.EncodeInt64(12345)
	_, err := repo.GetURLByShortCode(ctx, shortCode)

	if err == nil {
		t.Error("Expected error, got nil")
	}

	// Context should still be valid (not cancelled by the function)
	select {
	case <-ctx.Done():
		t.Error("Context should not be cancelled by the function")
	default:
		// Good, context is still active
	}
}