package config

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

// InitRedis initializes the Redis connection
func InitRedis(config *Config) (*redis.Client, error) {
	// Create Redis client
	redisClient := redis.NewClient(&redis.Options{
		Addr:     config.GetRedisAddress(),
		Password: config.RedisPassword,
		DB:       0, // Default DB
	})

	// Check if connection is alive
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err := redisClient.Ping(ctx).Result()
	if err != nil {
		return nil, fmt.Errorf("failed to connect to Redis: %w", err)
	}

	return redisClient, nil
}