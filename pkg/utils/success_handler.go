package utils

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/nabil/go_book_api/internal/model"
)

// SuccessHandler provides reusable success response functions
type SuccessHandler struct{}

// NewSuccessHandler creates a new success handler instance
func NewSuccessHandler() *SuccessHandler {
	return &SuccessHandler{}
}

// Success handles 200 OK responses
func (sh *SuccessHandler) Success(c *gin.Context, message string, data interface{}) {
	response := model.NewSuccessResponse(message, data)
	c.JSON(http.StatusOK, response)
}

// Created handles 201 Created responses
func (sh *SuccessHandler) Created(c *gin.Context, message string, data interface{}) {
	response := model.NewSuccessResponse(message, data)
	c.JSON(http.StatusCreated, response)
}

// Accepted handles 202 Accepted responses
func (sh *SuccessHandler) Accepted(c *gin.Context, message string, data interface{}) {
	response := model.NewSuccessResponse(message, data)
	c.JSON(http.StatusAccepted, response)
}

// NoContent handles 204 No Content responses
func (sh *SuccessHandler) NoContent(c *gin.Context) {
	c.Status(http.StatusNoContent)
}

// Global success handler instance
var GlobalSuccessHandler = NewSuccessHandler()

// Convenience functions that use the global success handler
func Success(c *gin.Context, message string, data interface{}) {
	GlobalSuccessHandler.Success(c, message, data)
}

func Created(c *gin.Context, message string, data interface{}) {
	GlobalSuccessHandler.Created(c, message, data)
}

func Accepted(c *gin.Context, message string, data interface{}) {
	GlobalSuccessHandler.Accepted(c, message, data)
}

func NoContent(c *gin.Context) {
	GlobalSuccessHandler.NoContent(c)
}