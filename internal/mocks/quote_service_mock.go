package mocks

import (
	"context"
	"github.com/stretchr/testify/mock"
	"github.com/nabil/go_book_api/internal/dto"
)

// MockQuoteService is a mock implementation of QuoteService
type MockQuoteService struct {
	mock.Mock
}

// GetRandomQuote mocks the GetRandomQuote method
func (m *MockQuoteService) GetRandomQuote(ctx context.Context) (*dto.QuoteResponse, error) {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*dto.QuoteResponse), args.Error(1)
}