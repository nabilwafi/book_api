package mocks

import (
	"github.com/stretchr/testify/mock"
	"github.com/nabil/go_book_api/internal/dto"
	"github.com/nabil/go_book_api/internal/model"
)

// MockUserService is a mock implementation of UserService
type MockUserService struct {
	mock.Mock
}

// Register mocks the Register method
func (m *MockUserService) Register(req dto.UserRegisterRequest) (*dto.UserResponse, error) {
	args := m.Called(req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*dto.UserResponse), args.Error(1)
}

// Login mocks the Login method
func (m *MockUserService) Login(req dto.UserLoginRequest) (*dto.TokenResponse, error) {
	args := m.Called(req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*dto.TokenResponse), args.Error(1)
}

// GetUserByID mocks the GetUserByID method
func (m *MockUserService) GetUserByID(id string) (*dto.UserResponse, error) {
	args := m.Called(id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*dto.UserResponse), args.Error(1)
}

// GenerateToken mocks the GenerateToken method
func (m *MockUserService) GenerateToken(user *model.User) (string, error) {
	args := m.Called(user)
	return args.String(0), args.Error(1)
}