package utils

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/nabil/go_book_api/internal/model"
)

// ErrorHandler provides reusable error handling functions
type ErrorHandler struct{}

// NewErrorHandler creates a new error handler instance
func NewErrorHandler() *ErrorHandler {
	return &ErrorHandler{}
}

// BadRequest handles 400 Bad Request errors
func (eh *ErrorHandler) BadRequest(c *gin.Context, message string, err error) {
	errorMsg := ""
	if err != nil {
		errorMsg = err.Error()
	}
	response := model.NewErrorResponse(message, errorMsg)
	c.JSON(http.StatusBadRequest, response)
}

// Unauthorized handles 401 Unauthorized errors
func (eh *ErrorHandler) Unauthorized(c *gin.Context, message string) {
	if message == "" {
		message = "Unauthorized access"
	}
	response := model.NewErrorResponse(message, "Authentication required")
	c.JSON(http.StatusUnauthorized, response)
}

// Forbidden handles 403 Forbidden errors
func (eh *ErrorHandler) Forbidden(c *gin.Context, message string) {
	if message == "" {
		message = "Access forbidden"
	}
	response := model.NewErrorResponse(message, "Insufficient permissions")
	c.JSON(http.StatusForbidden, response)
}

// NotFound handles 404 Not Found errors
func (eh *ErrorHandler) NotFound(c *gin.Context, message string) {
	if message == "" {
		message = "Resource not found"
	}
	response := model.NewErrorResponse(message, "The requested resource was not found")
	c.JSON(http.StatusNotFound, response)
}

// Conflict handles 409 Conflict errors
func (eh *ErrorHandler) Conflict(c *gin.Context, message string, err error) {
	errorMsg := ""
	if err != nil {
		errorMsg = err.Error()
	}
	response := model.NewErrorResponse(message, errorMsg)
	c.JSON(http.StatusConflict, response)
}

// UnprocessableEntity handles 422 Unprocessable Entity errors
func (eh *ErrorHandler) UnprocessableEntity(c *gin.Context, message string, err error) {
	errorMsg := ""
	if err != nil {
		errorMsg = err.Error()
	}
	response := model.NewErrorResponse(message, errorMsg)
	c.JSON(http.StatusUnprocessableEntity, response)
}

// InternalServerError handles 500 Internal Server Error
func (eh *ErrorHandler) InternalServerError(c *gin.Context, message string, err error) {
	if message == "" {
		message = "Internal server error"
	}
	errorMsg := ""
	if err != nil {
		errorMsg = err.Error()
	}
	response := model.NewErrorResponse(message, errorMsg)
	c.JSON(http.StatusInternalServerError, response)
}

// ServiceUnavailable handles 503 Service Unavailable errors
func (eh *ErrorHandler) ServiceUnavailable(c *gin.Context, message string, err error) {
	if message == "" {
		message = "Service temporarily unavailable"
	}
	errorMsg := ""
	if err != nil {
		errorMsg = err.Error()
	}
	response := model.NewErrorResponse(message, errorMsg)
	c.JSON(http.StatusServiceUnavailable, response)
}

// Global error handler instance
var GlobalErrorHandler = NewErrorHandler()

// Convenience functions that use the global error handler
func BadRequest(c *gin.Context, message string, err error) {
	GlobalErrorHandler.BadRequest(c, message, err)
}

func Unauthorized(c *gin.Context, message string) {
	GlobalErrorHandler.Unauthorized(c, message)
}

func Forbidden(c *gin.Context, message string) {
	GlobalErrorHandler.Forbidden(c, message)
}

func NotFound(c *gin.Context, message string) {
	GlobalErrorHandler.NotFound(c, message)
}

func Conflict(c *gin.Context, message string, err error) {
	GlobalErrorHandler.Conflict(c, message, err)
}

func UnprocessableEntity(c *gin.Context, message string, err error) {
	GlobalErrorHandler.UnprocessableEntity(c, message, err)
}

func InternalServerError(c *gin.Context, message string, err error) {
	GlobalErrorHandler.InternalServerError(c, message, err)
}

func ServiceUnavailable(c *gin.Context, message string, err error) {
	GlobalErrorHandler.ServiceUnavailable(c, message, err)
}