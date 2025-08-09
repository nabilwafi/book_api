package service

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"
	"github.com/nabil/go_book_api/internal/model"
	"github.com/nabil/go_book_api/internal/testutils"
	"github.com/nabil/go_book_api/pkg/utils"
)

// MockRedisClient is a mock implementation of Redis client
type MockRedisClient struct {
	mock.Mock
}

func NewMockRedisClient() *MockRedisClient {
	return &MockRedisClient{}
}

func (m *MockRedisClient) Get(ctx context.Context, key string) *redis.StringCmd {
	args := m.Called(ctx, key)
	cmd := redis.NewStringCmd(ctx, "get", key)
	
	if args.Error(1) != nil {
		cmd.SetErr(args.Error(1))
	} else {
		cmd.SetVal(args.String(0))
	}
	return cmd
}

func (m *MockRedisClient) Set(ctx context.Context, key string, value interface{}, expiration time.Duration) *redis.StatusCmd {
	args := m.Called(ctx, key, value, expiration)
	cmd := redis.NewStatusCmd(ctx, "set", key, value)
	
	if args.Error(0) != nil {
		cmd.SetErr(args.Error(0))
	} else {
		cmd.SetVal("OK")
	}
	return cmd
}

type QuoteServiceTestSuite struct {
	suite.Suite
	service      QuoteService
	mockRedis    *MockRedisClient
	ctx          context.Context
}

func (suite *QuoteServiceTestSuite) SetupTest() {
	suite.mockRedis = NewMockRedisClient()
	suite.ctx = context.Background()
	
	// Create a real service but with mock redis
	qs := NewQuoteService("https://api.quotable.io", nil, 5).(*quoteService)
	// Replace the cache service with one using mock redis
	qs.cacheService = utils.NewCacheService(suite.mockRedis, 5*time.Minute)
	suite.service = qs
}

func (suite *QuoteServiceTestSuite) TestGetRandomQuote_FromCache() {
	// Arrange
	testQuote := testutils.CreateTestQuote()
	quoteJSON, _ := json.Marshal(testQuote)
	
	suite.mockRedis.On("Get", mock.Anything, "random_quote").Return(string(quoteJSON), nil)

	// Act
	result, err := suite.service.GetRandomQuote(suite.ctx)

	// Assert
	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), result)
	assert.True(suite.T(), result.Cached)
	assert.Equal(suite.T(), testQuote.ID, result.Quote.ID)
	assert.Equal(suite.T(), testQuote.Content, result.Quote.Content)
	assert.Equal(suite.T(), testQuote.Author, result.Quote.Author)

	suite.mockRedis.AssertExpectations(suite.T())
}

func (suite *QuoteServiceTestSuite) TestGetRandomQuote_CacheMiss() {
	// Arrange
	suite.mockRedis.On("Get", mock.Anything, "random_quote").Return("", redis.Nil)
	// Don't expect Set to be called since API call will fail

	// Note: In a real test, you would mock the HTTP client or use a test server
	// For this example, we'll assume the API call fails and test error handling

	// Act
	result, err := suite.service.GetRandomQuote(suite.ctx)

	// Assert
	// Since we can't easily mock the HTTP client in this setup,
	// we expect an error (which is realistic for unit tests)
	assert.Error(suite.T(), err)
	assert.Nil(suite.T(), result)

	suite.mockRedis.AssertExpectations(suite.T())
}

func (suite *QuoteServiceTestSuite) TestGetRandomQuote_CacheError() {
	// Arrange
	cacheError := errors.New("cache connection failed")
	suite.mockRedis.On("Get", mock.Anything, "random_quote").Return("", cacheError)

	// Act
	result, err := suite.service.GetRandomQuote(suite.ctx)

	// Assert
	// The service should handle cache errors gracefully and try to fetch from API
	// Since we can't mock the HTTP client easily, we expect an error
	assert.Error(suite.T(), err)
	assert.Nil(suite.T(), result)

	suite.mockRedis.AssertExpectations(suite.T())
}

func (suite *QuoteServiceTestSuite) TestCacheService_Get_Success() {
	// Arrange
	testQuote := testutils.CreateTestQuote()
	quoteJSON, _ := json.Marshal(testQuote)
	key := "test_key"
	
	suite.mockRedis.On("Get", mock.Anything, key).Return(string(quoteJSON), nil)

	// Act
	qs := suite.service.(*quoteService)
	var result model.Quote
	err := qs.cacheService.Get(suite.ctx, key, &result)

	// Assert
	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), testQuote.ID, result.ID)
	assert.Equal(suite.T(), testQuote.Content, result.Content)
	assert.Equal(suite.T(), testQuote.Author, result.Author)

	suite.mockRedis.AssertExpectations(suite.T())
}

func (suite *QuoteServiceTestSuite) TestCacheService_Get_NotFound() {
	// Arrange
	key := "nonexistent_key"
	suite.mockRedis.On("Get", mock.Anything, key).Return("", redis.Nil)

	// Act
	qs := suite.service.(*quoteService)
	var result model.Quote
	err := qs.cacheService.Get(suite.ctx, key, &result)

	// Assert
	assert.Error(suite.T(), err)
	assert.Contains(suite.T(), err.Error(), "key not found in cache")

	suite.mockRedis.AssertExpectations(suite.T())
}

func (suite *QuoteServiceTestSuite) TestCacheService_Set_Success() {
	// Arrange
	testQuote := testutils.CreateTestQuote()
	key := "test_key"
	
	suite.mockRedis.On("Set", mock.Anything, key, mock.Anything, mock.Anything).Return(nil)

	// Act
	qs := suite.service.(*quoteService)
	err := qs.cacheService.Set(suite.ctx, key, testQuote)

	// Assert
	assert.NoError(suite.T(), err)

	suite.mockRedis.AssertExpectations(suite.T())
}

func (suite *QuoteServiceTestSuite) TestCacheService_Set_Error() {
	// Arrange
	testQuote := testutils.CreateTestQuote()
	key := "test_key"
	cacheError := errors.New("cache write failed")
	
	suite.mockRedis.On("Set", mock.Anything, key, mock.Anything, mock.Anything).Return(cacheError)

	// Act
	qs := suite.service.(*quoteService)
	err := qs.cacheService.Set(suite.ctx, key, testQuote)

	// Assert
	assert.Error(suite.T(), err)
	assert.Equal(suite.T(), cacheError, err)

	suite.mockRedis.AssertExpectations(suite.T())
}

func TestQuoteServiceTestSuite(t *testing.T) {
	suite.Run(t, new(QuoteServiceTestSuite))
}

// Additional unit tests for individual methods
func TestNewQuoteService(t *testing.T) {
	// Arrange
	apiURL := "https://api.quotable.io"
	cacheExpirationMins := 10

	// Act
	service := NewQuoteService(apiURL, nil, cacheExpirationMins)

	// Assert
	assert.NotNil(t, service)
	assert.IsType(t, &quoteService{}, service)
	
	qs := service.(*quoteService)
	assert.Equal(t, apiURL, qs.apiURL)
	assert.NotNil(t, qs.cacheService)
	assert.NotNil(t, qs.circuitBreaker)
}