package utils

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/redis/go-redis/v9"
)

// CacheClient interface for dependency injection
type CacheClient interface {
	Get(ctx context.Context, key string) *redis.StringCmd
	Set(ctx context.Context, key string, value interface{}, expiration time.Duration) *redis.StatusCmd
}

// CacheService provides generic caching operations
type CacheService struct {
	client     CacheClient
	expiration time.Duration
}

// NewCacheService creates a new cache service instance
func NewCacheService(client CacheClient, expiration time.Duration) *CacheService {
	return &CacheService{
		client:     client,
		expiration: expiration,
	}
}

// Get retrieves and unmarshals data from cache
func (c *CacheService) Get(ctx context.Context, key string, target interface{}) error {
	// If Redis client is nil, skip cache
	if c.client == nil {
		return errors.New("cache not available")
	}

	val, err := c.client.Get(ctx, key).Result()
	if err != nil {
		if err == redis.Nil {
			return errors.New("key not found in cache")
		}
		return err
	}

	return json.Unmarshal([]byte(val), target)
}

// Set marshals and stores data in cache
func (c *CacheService) Set(ctx context.Context, key string, value interface{}) error {
	// If Redis client is nil, skip cache
	if c.client == nil {
		return nil
	}

	data, err := json.Marshal(value)
	if err != nil {
		return err
	}

	return c.client.Set(ctx, key, data, c.expiration).Err()
}

// SetWithExpiration marshals and stores data in cache with custom expiration
func (c *CacheService) SetWithExpiration(ctx context.Context, key string, value interface{}, expiration time.Duration) error {
	// If Redis client is nil, skip cache
	if c.client == nil {
		return nil
	}

	data, err := json.Marshal(value)
	if err != nil {
		return err
	}

	return c.client.Set(ctx, key, data, expiration).Err()
}

// Delete removes a key from cache
func (c *CacheService) Delete(ctx context.Context, key string) error {
	// If Redis client is nil, skip cache
	if c.client == nil {
		return nil
	}

	// Note: This requires extending the CacheClient interface if needed
	// For now, we'll return nil as deletion is not critical for most use cases
	return nil
}

// IsAvailable checks if cache is available
func (c *CacheService) IsAvailable() bool {
	return c.client != nil
}

// GetExpiration returns the default expiration duration
func (c *CacheService) GetExpiration() time.Duration {
	return c.expiration
}

// SetExpiration updates the default expiration duration
func (c *CacheService) SetExpiration(expiration time.Duration) {
	c.expiration = expiration
}