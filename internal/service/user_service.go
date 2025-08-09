package service

import (
	"errors"

	"github.com/nabil/go_book_api/internal/dto"
	"github.com/nabil/go_book_api/internal/model"
	"github.com/nabil/go_book_api/internal/repository"
	"github.com/nabil/go_book_api/pkg/utils"
)

// UserService defines the interface for user service operations
type UserService interface {
	Register(req dto.UserRegisterRequest) (*dto.UserResponse, error)
	Login(req dto.UserLoginRequest) (*dto.TokenResponse, error)
	GetUserByID(id string) (*dto.UserResponse, error)
	GenerateToken(user *model.User) (string, error)
}

// userService implements UserService interface
type userService struct {
	userRepo     repository.UserRepository
	jwtHelper    *utils.JWTHelper
	bcryptHelper *utils.BcryptHelper
}

// NewUserService creates a new user service
func NewUserService(userRepo repository.UserRepository, privateKeyPath, publicKeyPath string, jwtExpiration int) (UserService, error) {
	jwtHelper, err := utils.NewJWTHelper(privateKeyPath, publicKeyPath, jwtExpiration)
	if err != nil {
		return nil, err
	}

	return &userService{
		userRepo:     userRepo,
		jwtHelper:    jwtHelper,
		bcryptHelper: utils.NewBcryptHelper(12), // Default cost of 12
	}, nil
}

// Register registers a new user
func (s *userService) Register(req dto.UserRegisterRequest) (*dto.UserResponse, error) {
	// Check if user with the same email already exists
	existingUser, err := s.userRepo.FindByEmail(req.Email)
	if err != nil {
		return nil, err
	}

	if existingUser != nil {
		return nil, errors.New("user with this email already exists")
	}

	// Hash the password
	hashedPassword, err := s.bcryptHelper.HashPassword(req.Password)
	if err != nil {
		return nil, err
	}

	// Create the user
	user := &model.User{
		Username:     req.Username,
		Email:        req.Email,
		PasswordHash: hashedPassword,
	}

	err = s.userRepo.Create(user)
	if err != nil {
		return nil, err
	}

	// Return user response without password
	return &dto.UserResponse{
		ID:        user.ID,
		Username:  user.Username,
		Email:     user.Email,
		CreatedAt: user.CreatedAt,
	}, nil
}

// Login authenticates a user and returns a JWT token
func (s *userService) Login(req dto.UserLoginRequest) (*dto.TokenResponse, error) {
	// Find user by email
	user, err := s.userRepo.FindByEmail(req.Email)
	if err != nil {
		return nil, err
	}

	if user == nil {
		return nil, errors.New("invalid email or password")
	}

	// Check password
	err = s.bcryptHelper.ComparePassword(user.PasswordHash, req.Password)
	if err != nil {
		return nil, errors.New("invalid email or password")
	}

	// Generate JWT token
	token, err := s.GenerateToken(user)
	if err != nil {
		return nil, err
	}

	// Return token response
	return &dto.TokenResponse{
		AccessToken: token,
		User: dto.UserResponse{
			ID:        user.ID,
			Username:  user.Username,
			Email:     user.Email,
			CreatedAt: user.CreatedAt,
		},
	}, nil
}

// GetUserByID retrieves a user by ID
func (s *userService) GetUserByID(id string) (*dto.UserResponse, error) {
	user, err := s.userRepo.FindByID(id)
	if err != nil {
		return nil, err
	}

	if user == nil {
		return nil, errors.New("user not found")
	}

	return &dto.UserResponse{
		ID:        user.ID,
		Username:  user.Username,
		Email:     user.Email,
		CreatedAt: user.CreatedAt,
	}, nil
}

// GenerateToken generates a JWT token for a user
func (s *userService) GenerateToken(user *model.User) (string, error) {
	return s.jwtHelper.GenerateJWT(user.ID, user.Email)
}