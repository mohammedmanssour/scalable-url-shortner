package repositories

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"mohammedmanssour.me/tinyurl/cache"
	"mohammedmanssour.me/tinyurl/tokenurl/models"
	"mohammedmanssour.me/tinyurl/zookeeper"

	"github.com/mattheath/base62"
	"github.com/redis/go-redis/v9"
)

type URLRepository struct{}

type CachedURL struct {
	ID          int64  `json:"id"`
	OriginalURL string `json:"original_url"`
}

func NewURLRepository() *URLRepository {
	return &URLRepository{}
}

func (repo *URLRepository) GetURLByShortCode(ctx context.Context, shortCode string) (*models.TokenUrl, error) {
	tokenUrlID := base62.DecodeToInt64(shortCode)
	if tokenUrlID == 0 {
		return nil, fmt.Errorf("invalid short code")
	}

	cacheClient, hasCacheClient := cache.GetCacheClient(ctx)
	if hasCacheClient {
		cachedURL, err := repo.getFromCache(ctx, cacheClient, shortCode)
		if err == nil {
			_ = repo.incrementClickCount(ctx, cachedURL.ID)
			return &models.TokenUrl{
				ID:          cachedURL.ID,
				OriginalURL: cachedURL.OriginalURL,
			}, nil
		}
	}

	zooKeeper, ok := zookeeper.GetZooKeeper(ctx)
	if !ok {
		return nil, fmt.Errorf("database connection not available")
	}

	shardID, err := zooKeeper.ExtractShardIDFromID(tokenUrlID)
	if err != nil {
		return nil, fmt.Errorf("failed to extract shard ID: %w", err)
	}

	shard, err := zooKeeper.GetShared(shardID)
	if err != nil {
		return nil, fmt.Errorf("failed to get shard: %w", err)
	}

	session, err := shard.NewSession()
	if err != nil {
		return nil, fmt.Errorf("failed to create database session: %w", err)
	}

	var tokenUrl models.TokenUrl
	err = session.Select("id", "original_url", "click_count").
		From("token_urls").
		Where("id = ?", tokenUrlID).
		LoadOne(&tokenUrl)
	if err != nil {
		return nil, fmt.Errorf("URL not found: %w", err)
	}

	if hasCacheClient {
		_ = repo.saveToCache(ctx, cacheClient, shortCode, CachedURL{
			ID:          tokenUrl.ID,
			OriginalURL: tokenUrl.OriginalURL,
		})
	}

	_ = repo.incrementClickCount(ctx, tokenUrl.ID)

	return &tokenUrl, nil
}

func (repo *URLRepository) getFromCache(ctx context.Context, cacheClient *cache.CacheClient, shortCode string) (*CachedURL, error) {
	cacheKey := fmt.Sprintf("url:%s", shortCode)
	result := cacheClient.Get(ctx, cacheKey)
	if result.Err() != nil {
		if result.Err() == redis.Nil {
			return nil, fmt.Errorf("not found in cache")
		}
		return nil, result.Err()
	}

	var cachedURL CachedURL
	if err := json.Unmarshal([]byte(result.Val()), &cachedURL); err != nil {
		return nil, err
	}

	return &cachedURL, nil
}

func (repo *URLRepository) saveToCache(ctx context.Context, cacheClient *cache.CacheClient, shortCode string, cachedURL CachedURL) error {
	cacheKey := fmt.Sprintf("url:%s", shortCode)
	data, err := json.Marshal(cachedURL)
	if err != nil {
		return err
	}

	return cacheClient.Set(ctx, cacheKey, data, 24*time.Hour).Err()
}

func (repo *URLRepository) incrementClickCount(ctx context.Context, tokenUrlID int64) error {
	zooKeeper, ok := zookeeper.GetZooKeeper(ctx)
	if !ok {
		return fmt.Errorf("database connection not available")
	}

	shardID, err := zooKeeper.ExtractShardIDFromID(tokenUrlID)
	if err != nil {
		return fmt.Errorf("failed to extract shard ID: %w", err)
	}

	shard, err := zooKeeper.GetShared(shardID)
	if err != nil {
		return fmt.Errorf("failed to get shard: %w", err)
	}

	session, err := shard.NewSession()
	if err != nil {
		return fmt.Errorf("failed to create database session: %w", err)
	}

	_, err = session.Update("token_urls").
		IncrBy("click_count", 1).
		Where("id = ?", tokenUrlID).
		Exec()

	return err
}
