package mocks

import (
	"github.com/stretchr/testify/mock"
	"github.com/nabil/go_book_api/internal/dto"
)

// MockBookService is a mock implementation of BookService
type MockBookService struct {
	mock.Mock
}

// CreateBook mocks the CreateBook method
func (m *MockBookService) CreateBook(req dto.BookRequest) (*dto.BookResponse, error) {
	args := m.Called(req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*dto.BookResponse), args.Error(1)
}

// GetAllBooks mocks the GetAllBooks method
func (m *MockBookService) GetAllBooks() (*dto.BooksResponse, error) {
	args := m.Called()
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*dto.BooksResponse), args.Error(1)
}

// GetBookByID mocks the GetBookByID method
func (m *MockBookService) GetBookByID(id string) (*dto.BookResponse, error) {
	args := m.Called(id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*dto.BookResponse), args.Error(1)
}

// UpdateBook mocks the UpdateBook method
func (m *MockBookService) UpdateBook(id string, req dto.BookRequest) (*dto.BookResponse, error) {
	args := m.Called(id, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*dto.BookResponse), args.Error(1)
}

// DeleteBook mocks the DeleteBook method
func (m *MockBookService) DeleteBook(id string) error {
	args := m.Called(id)
	return args.Error(0)
}