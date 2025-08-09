package middleware

import (
	"time"

	"github.com/gin-gonic/gin"
	"github.com/nabil/go_book_api/internal/logger"
	"github.com/nabil/go_book_api/internal/metrics"
)

// LoggingMiddleware creates a middleware for logging HTTP requests
func LoggingMiddleware(log *logger.Logger, metrics *metrics.Metrics) gin.HandlerFunc {
	return gin.LoggerWithFormatter(func(param gin.LogFormatterParams) string {
		// Extract user ID from context if available
		var userID interface{}
		if param.Keys != nil {
			userID = param.Keys["user_id"]
		}

		// Log API request
		log.LogAPIRequest(
			param.Method,
			param.Path,
			param.ClientIP,
			param.Request.UserAgent(),
			userID,
			param.StatusCode,
			param.Latency,
		)

		// Record metrics
		metrics.RecordHTTPRequest(
			param.Method,
			param.Path,
			param.StatusCode,
			param.Latency,
		)

		// Return empty string as we're handling logging ourselves
		return ""
	})
}

// MetricsMiddleware creates a middleware for tracking in-flight requests
func MetricsMiddleware(metrics *metrics.Metrics) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Increment in-flight requests
		metrics.IncHTTPRequestsInFlight()
		defer metrics.DecHTTPRequestsInFlight()

		// Record start time
		start := time.Now()

		// Process request
		c.Next()

		// Calculate duration
		duration := time.Since(start)

		// Record metrics
		metrics.RecordHTTPRequest(
			c.Request.Method,
			c.Request.URL.Path,
			c.Writer.Status(),
			duration,
		)
	}
}

// ErrorLoggingMiddleware creates a middleware for logging errors
func ErrorLoggingMiddleware(log *logger.Logger) gin.HandlerFunc {
	return gin.CustomRecovery(func(c *gin.Context, recovered interface{}) {
		if err, ok := recovered.(string); ok {
			log.LogError(
				&PanicError{Message: err},
				"HTTP request panic",
				map[string]interface{}{
					"method": c.Request.Method,
					"path":   c.Request.URL.Path,
					"ip":     c.ClientIP(),
				},
			)
		}
		c.AbortWithStatus(500)
	})
}

// PanicError represents a panic error
type PanicError struct {
	Message string
}

func (e *PanicError) Error() string {
	return e.Message
}