package handler

import (
	"github.com/gin-gonic/gin"
	"github.com/nabil/go_book_api/internal/dto"
	"github.com/nabil/go_book_api/internal/service"
	"github.com/nabil/go_book_api/pkg/utils"
)

// BookHandler handles HTTP requests related to books
type BookHandler struct {
	bookService service.BookService
}

// NewBookHandler creates a new book handler
func NewBookHandler(bookService service.BookService) *BookHandler {
	return &BookHandler{
		bookService: bookService,
	}
}

// CreateBook handles creating a new book
func (h *BookHandler) CreateBook(c *gin.Context) {
	var req dto.BookRequest

	// Bind and validate request body
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "Invalid request", err)
		return
	}

	// Create book
	book, err := h.bookService.CreateBook(req)
	if err != nil {
		utils.InternalServerError(c, "Failed to create book", err)
		return
	}

	// Return success response
	utils.Created(c, "Book created successfully", book)
}

// GetAllBooks handles getting all books
func (h *BookHandler) GetAllBooks(c *gin.Context) {
	// Get all books
	books, err := h.bookService.GetAllBooks()
	if err != nil {
		utils.InternalServerError(c, "Failed to get books", err)
		return
	}

	// Return success response
	utils.Success(c, "Books retrieved successfully", books)
}

// GetBookByID handles getting a book by ID
func (h *BookHandler) GetBookByID(c *gin.Context) {
	// Get book ID from URL parameter
	id := c.Param("id")
	
	// Validate UUID format
	if err := utils.ValidateUUIDStatic(id); err != nil {
		utils.BadRequest(c, "Invalid book ID", err)
		return
	}

	// Get book by ID
	book, err := h.bookService.GetBookByID(id)
	if err != nil {
		utils.NotFound(c, "Book not found")
		return
	}

	// Return success response
	utils.Success(c, "Book retrieved successfully", book)
}

// UpdateBook handles updating a book
func (h *BookHandler) UpdateBook(c *gin.Context) {
	// Get book ID from URL parameter
	id := c.Param("id")
	
	// Validate UUID format
	if err := utils.ValidateUUIDStatic(id); err != nil {
		utils.BadRequest(c, "Invalid book ID", err)
		return
	}

	var req dto.BookRequest

	// Bind and validate request body
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "Invalid request", err)
		return
	}

	// Update book
	book, err := h.bookService.UpdateBook(id, req)
	if err != nil {
		utils.InternalServerError(c, "Failed to update book", err)
		return
	}

	// Return success response
	utils.Success(c, "Book updated successfully", book)
}

// DeleteBook handles deleting a book
func (h *BookHandler) DeleteBook(c *gin.Context) {
	// Get book ID from URL parameter
	id := c.Param("id")
	
	// Validate UUID format
	if err := utils.ValidateUUIDStatic(id); err != nil {
		utils.BadRequest(c, "Invalid book ID", err)
		return
	}

	// Delete book
	err := h.bookService.DeleteBook(id)
	if err != nil {
		utils.InternalServerError(c, "Failed to delete book", err)
		return
	}

	// Return no content response
	utils.NoContent(c)
}