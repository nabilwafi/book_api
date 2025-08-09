package middleware

import (
	"errors"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/nabil/go_book_api/pkg/utils"
)

// AuthMiddleware is a middleware for JWT authentication
type AuthMiddleware struct {
	jwtHelper *utils.JWTHelper
}

// NewAuthMiddleware creates a new auth middleware
func NewAuthMiddleware(privateKeyPath, publicKeyPath string, jwtExpiration int) (*AuthMiddleware, error) {
	jwtHelper, err := utils.NewJWTHelper(privateKeyPath, publicKeyPath, jwtExpiration)
	if err != nil {
		return nil, err
	}

	return &AuthMiddleware{
		jwtHelper: jwtHelper,
	}, nil
}

// RequireAuth is a middleware that requires JWT authentication
func (m *AuthMiddleware) RequireAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Get the Authorization header
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			utils.Unauthorized(c, "Authorization header is required")
			c.Abort()
			return
		}

		// Check if the Authorization header has the Bearer prefix
		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			utils.Unauthorized(c, "Authorization header must be in the format 'Bearer {token}'")
			c.Abort()
			return
		}

		// Extract the token
		tokenString := parts[1]

		// Parse and validate the token
		claims, err := m.jwtHelper.ValidateJWT(tokenString)
		if err != nil {
			utils.Unauthorized(c, "Invalid token")
			c.Abort()
			return
		}

		// Extract user ID from claims
		userID, err := m.jwtHelper.ExtractUserIDFromClaims(claims)
		if err != nil {
			utils.Unauthorized(c, "Invalid user ID in token")
			c.Abort()
			return
		}

		// Set user ID in context
		c.Set("user_id", userID)

		// Continue to the next handler
		c.Next()
	}
}

// GetUserID extracts the user ID from the context
func GetUserID(c *gin.Context) (string, error) {
	userID, exists := c.Get("user_id")
	if !exists {
		return "", errors.New("user ID not found in context")
	}

	id, ok := userID.(string)
	if !ok {
		return "", errors.New("user ID has invalid type")
	}

	return id, nil
}