package middleware

import (
	"context"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"github.com/nabil/go_book_api/pkg/utils"
	"github.com/ulule/limiter/v3"
	limiterRedis "github.com/ulule/limiter/v3/drivers/store/redis"
)

// RateLimiterMiddleware is a middleware for rate limiting
type RateLimiterMiddleware struct {
	limiter *limiter.Limiter
}

// NewRateLimiterMiddleware creates a new rate limiter middleware
func NewRateLimiterMiddleware(redisClient *redis.Client, maxRequests int, duration time.Duration) (*RateLimiterMiddleware, error) {
	// Create a rate limiter with Redis store
	rate := limiter.Rate{
		Period: duration,
		Limit:  int64(maxRequests),
	}

	// Create a Redis store with default prefix
	store, err := limiterRedis.NewStoreWithOptions(redisClient, limiter.StoreOptions{
		Prefix:   "rate_limiter",
		MaxRetry: 3,
	})
	if err != nil {
		return nil, err
	}

	// Create a limiter with the store and rate
	limiterInstance := limiter.New(store, rate)

	return &RateLimiterMiddleware{
		limiter: limiterInstance,
	}, nil
}

// LimitByIP limits requests by IP address
func (m *RateLimiterMiddleware) LimitByIP() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Get client IP address
		ip := c.ClientIP()

		// Create a context with timeout
		ctx, cancel := context.WithTimeout(c.Request.Context(), 3*time.Second)
		defer cancel()

		// Get limiter context for this IP
		limiterCtx, err := m.limiter.Get(ctx, ip)
		if err != nil {
			utils.InternalServerError(c, "Failed to get rate limiter", err)
			c.Abort()
			return
		}

		// Set rate limit headers
		c.Header("X-RateLimit-Limit", strconv.FormatInt(limiterCtx.Limit, 10))
		c.Header("X-RateLimit-Remaining", strconv.FormatInt(limiterCtx.Remaining, 10))
		c.Header("X-RateLimit-Reset", strconv.FormatInt(limiterCtx.Reset, 10))

		// Check if rate limit is exceeded
		if limiterCtx.Reached {
			utils.ServiceUnavailable(c, "Too many requests, please try again later", nil)
			c.Abort()
			return
		}

		// Continue to the next handler
		c.Next()
	}
}

// LimitByUserID limits requests by user ID
func (m *RateLimiterMiddleware) LimitByUserID() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Get user ID from context (set by auth middleware)
		userID, err := GetUserID(c)
		if err != nil {
			// If user ID is not available, fall back to IP-based rate limiting
			m.LimitByIP()(c)
			return
		}

		// Create a key for this user
		key := "user:" + userID

		// Create a context with timeout
		ctx, cancel := context.WithTimeout(c.Request.Context(), 3*time.Second)
		defer cancel()

		// Get limiter context for this user
		limiterCtx, err := m.limiter.Get(ctx, key)
		if err != nil {
			utils.InternalServerError(c, "Failed to get rate limiter", err)
			c.Abort()
			return
		}

		// Set rate limit headers
		c.Header("X-RateLimit-Limit", strconv.FormatInt(limiterCtx.Limit, 10))
		c.Header("X-RateLimit-Remaining", strconv.FormatInt(limiterCtx.Remaining, 10))
		c.Header("X-RateLimit-Reset", strconv.FormatInt(limiterCtx.Reset, 10))

		// Check if rate limit is exceeded
		if limiterCtx.Reached {
			utils.ServiceUnavailable(c, "Too many requests, please try again later", nil)
			c.Abort()
			return
		}

		// Continue to the next handler
		c.Next()
	}
}
