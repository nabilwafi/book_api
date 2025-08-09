package handler

import (
	"github.com/gin-gonic/gin"
	"github.com/nabil/go_book_api/internal/dto"
	"github.com/nabil/go_book_api/internal/service"
	"github.com/nabil/go_book_api/pkg/utils"
)

// UserHandler handles HTTP requests related to users
type UserHandler struct {
	userService service.UserService
}

// NewUserHandler creates a new user handler
func NewUserHandler(userService service.UserService) *UserHandler {
	return &UserHandler{
		userService: userService,
	}
}

// Register handles user registration
func (h *UserHandler) Register(c *gin.Context) {
	var req dto.UserRegisterRequest

	// Bind and validate request body
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "Invalid request", err)
		return
	}

	// Register user
	user, err := h.userService.Register(req)
	if err != nil {
		utils.BadRequest(c, "Registration failed", err)
		return
	}

	// Return success response
	utils.Created(c, "User registered successfully", user)
}

// Login handles user login
func (h *UserHandler) Login(c *gin.Context) {
	var req dto.UserLoginRequest

	// Bind and validate request body
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "Invalid request", err)
		return
	}

	// Login user
	token, err := h.userService.Login(req)
	if err != nil {
		utils.Unauthorized(c, "Login failed")
		return
	}

	// Return success response with token
	utils.Success(c, "Login successful", token)
}

// GetProfile handles getting the user's profile
func (h *UserHandler) GetProfile(c *gin.Context) {
	// Get user ID from context (set by auth middleware)
	userID, exists := c.Get("user_id")
	if !exists {
		utils.Unauthorized(c, "User ID not found in context")
		return
	}

	// Get user profile
	user, err := h.userService.GetUserByID(userID.(string))
	if err != nil {
		utils.InternalServerError(c, "Failed to get profile", err)
		return
	}

	// Return success response
	utils.Success(c, "Profile retrieved successfully", user)
}

// GetUserByID handles getting a user by ID
func (h *UserHandler) GetUserByID(c *gin.Context) {
	userID := c.Param("id")

	// Get user by ID
	user, err := h.userService.GetUserByID(userID)
	if err != nil {
		utils.NotFound(c, "User not found")
		return
	}

	// Return success response
	utils.Success(c, "User retrieved successfully", user)
}