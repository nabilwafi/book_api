package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/nabil/go_book_api/internal/handler"
	"github.com/nabil/go_book_api/internal/middleware"
)

// RegisterBookRoutes registers all book-related routes
func RegisterBookRoutes(api *gin.RouterGroup, bookHandler *handler.BookHandler, authMiddleware *middleware.AuthMiddleware) {
	// All book routes require authentication
	bookGroup := api.Group("/books")
	bookGroup.Use(authMiddleware.RequireAuth())
	{
		bookGroup.POST("/", bookHandler.CreateBook)
		bookGroup.GET("/", bookHandler.GetAllBooks)
		bookGroup.GET("/:id", bookHandler.GetBookByID)
		bookGroup.PUT("/:id", bookHandler.UpdateBook)
		bookGroup.DELETE("/:id", bookHandler.DeleteBook)
	}
}