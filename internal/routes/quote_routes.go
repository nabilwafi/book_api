package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/nabil/go_book_api/internal/handler"
	"github.com/nabil/go_book_api/internal/middleware"
)

// RegisterQuoteRoutes registers all quote-related routes
func RegisterQuoteRoutes(api *gin.RouterGroup, quoteHandler *handler.QuoteHandler, authMiddleware *middleware.AuthMiddleware) {
	// All quote routes require authentication
	quoteGroup := api.Group("/quotes")
	quoteGroup.Use(authMiddleware.RequireAuth())
	{
		quoteGroup.GET("/random", quoteHandler.GetRandomQuote)
	}
}