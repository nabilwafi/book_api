package mocks

import (
	"github.com/stretchr/testify/mock"
	"github.com/nabil/go_book_api/internal/model"
)

// MockBookRepository is a mock implementation of BookRepository
type MockBookRepository struct {
	mock.Mock
}

// Create mocks the Create method
func (m *MockBookRepository) Create(book *model.Book) error {
	args := m.Called(book)
	return args.Error(0)
}

// FindAll mocks the FindAll method
func (m *MockBookRepository) FindAll() ([]model.Book, error) {
	args := m.Called()
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]model.Book), args.Error(1)
}

// FindByID mocks the FindByID method
func (m *MockBookRepository) FindByID(id string) (*model.Book, error) {
	args := m.Called(id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.Book), args.Error(1)
}

// Update mocks the Update method
func (m *MockBookRepository) Update(book *model.Book) error {
	args := m.Called(book)
	return args.Error(0)
}

// Delete mocks the Delete method
func (m *MockBookRepository) Delete(id string) error {
	args := m.Called(id)
	return args.Error(0)
}