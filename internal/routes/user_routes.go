package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/nabil/go_book_api/internal/handler"
	"github.com/nabil/go_book_api/internal/middleware"
)

// RegisterUserRoutes registers all user-related routes
func RegisterUserRoutes(api *gin.RouterGroup, userHandler *handler.UserHandler, authMiddleware *middleware.AuthMiddleware) {
	// Public routes
	api.POST("/register", userHandler.Register)
	api.POST("/login", userHandler.Login)

	// Protected routes
	userGroup := api.Group("/user")
	userGroup.Use(authMiddleware.RequireAuth())
	{
		userGroup.GET("/profile", userHandler.GetProfile)
	}
}