package cache

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
	"mohammedmanssour.me/tinyurl/utils"
)

type contextKey string

const cacheKey contextKey = "cache"

type CacheClient struct {
	*redis.Client
}

// NewCacheClient creates a new cache client from config
func NewCacheClient(config utils.Config) (*CacheClient, error) {
	if !config.RedisEnabled {
		return nil, nil // Return nil if Redis is disabled
	}

	client := redis.NewClient(&redis.Options{
		Addr:         config.RedisAddr,
		Password:     config.RedisPassword,
		DB:           config.RedisDB,
		DialTimeout:  5 * time.Second,
		ReadTimeout:  3 * time.Second,
		WriteTimeout: 3 * time.Second,
		PoolSize:     20,
	})

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := client.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("failed to connect to Redis: %w", err)
	}

	return &CacheClient{
		Client: client,
	}, nil
}

// WithCacheClient adds cache client to context
func WithCacheClient(ctx context.Context, cache *CacheClient) context.Context {
	return context.WithValue(ctx, cacheKey, cache)
}

// GetCacheClient retrieves cache client from context
func GetCacheClient(ctx context.Context) (*CacheClient, bool) {
	cache, ok := ctx.Value(cacheKey).(*CacheClient)
	return cache, ok && cache != nil
}
