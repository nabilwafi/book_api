package handler

import (
	"github.com/gin-gonic/gin"
	"github.com/nabil/go_book_api/internal/service"
	"github.com/nabil/go_book_api/pkg/utils"
)

// QuoteHandler handles HTTP requests related to quotes
type QuoteHandler struct {
	quoteService service.QuoteService
}

// NewQuoteHandler creates a new quote handler
func NewQuoteHandler(quoteService service.QuoteService) *QuoteHandler {
	return &QuoteHandler{
		quoteService: quoteService,
	}
}

// GetRandomQuote handles getting a random quote
func (h *QuoteHandler) GetRandomQuote(c *gin.Context) {
	// Get random quote
	quote, err := h.quoteService.GetRandomQuote(c.Request.Context())
	if err != nil {
		utils.InternalServerError(c, "Failed to get quote", err)
		return
	}

	// Return success response
	utils.Success(c, "Quote retrieved successfully", quote)
}