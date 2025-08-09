package integration

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/nabil/go_book_api/internal/dto"
	"github.com/nabil/go_book_api/internal/handler"
	"github.com/nabil/go_book_api/internal/mocks"
	"github.com/nabil/go_book_api/internal/testutils"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"
)

type HandlerIntegrationTestSuite struct {
	suite.Suite
	router         *gin.Engine
	mockUserService *mocks.MockUserService
	mockBookService *mocks.MockBookService
	mockQuoteService *mocks.MockQuoteService
}

func (suite *HandlerIntegrationTestSuite) SetupTest() {
	// Set Gin to test mode
	gin.SetMode(gin.TestMode)

	// Initialize mocks
	suite.mockUserService = new(mocks.MockUserService)
	suite.mockBookService = new(mocks.MockBookService)
	suite.mockQuoteService = new(mocks.MockQuoteService)

	// Create router
	suite.router = gin.New()

	// Initialize handlers
	userHandler := handler.NewUserHandler(suite.mockUserService)
	bookHandler := handler.NewBookHandler(suite.mockBookService)
	quoteHandler := handler.NewQuoteHandler(suite.mockQuoteService)

	// Setup routes
	api := suite.router.Group("/api")
	{
		// User routes
		api.POST("/users/register", userHandler.Register)
		api.POST("/users/login", userHandler.Login)
		api.GET("/users/:id", userHandler.GetUserByID)

		// Book routes
		api.POST("/books", bookHandler.CreateBook)
		api.GET("/books", bookHandler.GetAllBooks)
		api.GET("/books/:id", bookHandler.GetBookByID)
		api.PUT("/books/:id", bookHandler.UpdateBook)
		api.DELETE("/books/:id", bookHandler.DeleteBook)

		// Quote routes
		api.GET("/quotes/random", quoteHandler.GetRandomQuote)
	}

	// Health check
	suite.router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})
}

func (suite *HandlerIntegrationTestSuite) TearDownTest() {
	suite.mockUserService.AssertExpectations(suite.T())
	suite.mockBookService.AssertExpectations(suite.T())
	suite.mockQuoteService.AssertExpectations(suite.T())
}

// User Handler Integration Tests
func (suite *HandlerIntegrationTestSuite) TestUserRegister_Success() {
	// Arrange
	req := testutils.CreateTestUserRegisterRequest()
	expectedResponse := testutils.CreateTestUserResponse()

	suite.mockUserService.On("Register", mock.AnythingOfType("dto.UserRegisterRequest")).Return(expectedResponse, nil)

	// Act
	w := httptest.NewRecorder()
	body, _ := json.Marshal(req)
	request, _ := http.NewRequest("POST", "/api/users/register", bytes.NewBuffer(body))
	request.Header.Set("Content-Type", "application/json")
	suite.router.ServeHTTP(w, request)

	// Assert
	assert.Equal(suite.T(), http.StatusCreated, w.Code)

	var apiResponse map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &apiResponse)
	assert.NoError(suite.T(), err)
	
	data, ok := apiResponse["data"]
	assert.True(suite.T(), ok)
	
	dataBytes, _ := json.Marshal(data)
	var response dto.UserResponse
	err = json.Unmarshal(dataBytes, &response)
	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), expectedResponse.ID, response.ID)
	assert.Equal(suite.T(), expectedResponse.Username, response.Username)
	assert.Equal(suite.T(), expectedResponse.Email, response.Email)
}

func (suite *HandlerIntegrationTestSuite) TestUserRegister_InvalidJSON() {
	// Act
	w := httptest.NewRecorder()
	request, _ := http.NewRequest("POST", "/api/users/register", bytes.NewBuffer([]byte("invalid json")))
	request.Header.Set("Content-Type", "application/json")
	suite.router.ServeHTTP(w, request)

	// Assert
	assert.Equal(suite.T(), http.StatusBadRequest, w.Code)
}

func (suite *HandlerIntegrationTestSuite) TestUserLogin_Success() {
	// Arrange
	req := testutils.CreateTestUserLoginRequest()
	expectedResponse := &dto.TokenResponse{
		AccessToken: "jwt-token-here",
		User: dto.UserResponse{
			ID:       "550e8400-e29b-41d4-a716-446655440000",
			Username: "testuser",
			Email:    "test@example.com",
		},
	}

	suite.mockUserService.On("Login", mock.AnythingOfType("dto.UserLoginRequest")).Return(expectedResponse, nil)

	// Act
	w := httptest.NewRecorder()
	body, _ := json.Marshal(req)
	request, _ := http.NewRequest("POST", "/api/users/login", bytes.NewBuffer(body))
	request.Header.Set("Content-Type", "application/json")
	suite.router.ServeHTTP(w, request)

	// Assert
	assert.Equal(suite.T(), http.StatusOK, w.Code)

	var apiResponse map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &apiResponse)
	assert.NoError(suite.T(), err)
	
	data, ok := apiResponse["data"]
	assert.True(suite.T(), ok)
	
	dataBytes, _ := json.Marshal(data)
	var response dto.TokenResponse
	err = json.Unmarshal(dataBytes, &response)
	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), expectedResponse.AccessToken, response.AccessToken)
	assert.Equal(suite.T(), expectedResponse.User.ID, response.User.ID)
	assert.Equal(suite.T(), expectedResponse.User.Username, response.User.Username)
	assert.Equal(suite.T(), expectedResponse.User.Email, response.User.Email)
}

func (suite *HandlerIntegrationTestSuite) TestGetUserByID_Success() {
	// Arrange
	userID := "test-user-id"
	expectedResponse := testutils.CreateTestUserResponse()
	expectedResponse.ID = userID

	suite.mockUserService.On("GetUserByID", userID).Return(expectedResponse, nil)

	// Act
	w := httptest.NewRecorder()
	request, _ := http.NewRequest("GET", "/api/users/"+userID, nil)
	suite.router.ServeHTTP(w, request)

	// Assert
	assert.Equal(suite.T(), http.StatusOK, w.Code)

	var apiResponse map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &apiResponse)
	assert.NoError(suite.T(), err)
	
	data, ok := apiResponse["data"]
	assert.True(suite.T(), ok)
	
	dataBytes, _ := json.Marshal(data)
	var response dto.UserResponse
	err = json.Unmarshal(dataBytes, &response)
	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), expectedResponse.ID, response.ID)
}

// Book Handler Integration Tests
func (suite *HandlerIntegrationTestSuite) TestCreateBook_Success() {
	// Arrange
	req := testutils.CreateTestBookRequest()
	expectedResponse := testutils.CreateTestBookResponse()

	suite.mockBookService.On("CreateBook", mock.AnythingOfType("dto.BookRequest")).Return(expectedResponse, nil)

	// Act
	w := httptest.NewRecorder()
	body, _ := json.Marshal(req)
	request, _ := http.NewRequest("POST", "/api/books", bytes.NewBuffer(body))
	request.Header.Set("Content-Type", "application/json")
	suite.router.ServeHTTP(w, request)

	// Assert
	assert.Equal(suite.T(), http.StatusCreated, w.Code)

	var apiResponse map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &apiResponse)
	assert.NoError(suite.T(), err)
	
	data, ok := apiResponse["data"]
	assert.True(suite.T(), ok)
	
	dataBytes, _ := json.Marshal(data)
	var response dto.BookResponse
	err = json.Unmarshal(dataBytes, &response)
	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), expectedResponse.ID, response.ID)
	assert.Equal(suite.T(), expectedResponse.Title, response.Title)
}

func (suite *HandlerIntegrationTestSuite) TestGetAllBooks_Success() {
	// Arrange
	expectedBooks := []*dto.BookResponse{
		testutils.CreateTestBookResponse(),
		testutils.CreateTestBookResponse(),
	}
	expectedBooks[1].ID = "book-2"
	expectedBooks[1].Title = "Another Book"

	booksResponse := &dto.BooksResponse{
		Books: []dto.BookResponse{*expectedBooks[0], *expectedBooks[1]},
		Count: 2,
	}

	suite.mockBookService.On("GetAllBooks").Return(booksResponse, nil)

	// Act
	w := httptest.NewRecorder()
	request, _ := http.NewRequest("GET", "/api/books", nil)
	suite.router.ServeHTTP(w, request)

	// Assert
	assert.Equal(suite.T(), http.StatusOK, w.Code)

	var apiResponse map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &apiResponse)
	assert.NoError(suite.T(), err)
	
	data, ok := apiResponse["data"]
	assert.True(suite.T(), ok)
	
	dataBytes, _ := json.Marshal(data)
	var response dto.BooksResponse
	err = json.Unmarshal(dataBytes, &response)
	assert.NoError(suite.T(), err)
	assert.Len(suite.T(), response.Books, 2)
	assert.Equal(suite.T(), expectedBooks[0].ID, response.Books[0].ID)
	assert.Equal(suite.T(), expectedBooks[1].ID, response.Books[1].ID)
}

func (suite *HandlerIntegrationTestSuite) TestGetBookByID_Success() {
	// Arrange
	bookID := "550e8400-e29b-41d4-a716-446655440001" // Valid UUID format
	expectedResponse := testutils.CreateTestBookResponse()
	expectedResponse.ID = bookID

	suite.mockBookService.On("GetBookByID", bookID).Return(expectedResponse, nil)

	// Act
	w := httptest.NewRecorder()
	request, _ := http.NewRequest("GET", "/api/books/"+bookID, nil)
	suite.router.ServeHTTP(w, request)

	// Assert
	assert.Equal(suite.T(), http.StatusOK, w.Code)

	var apiResponse map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &apiResponse)
	assert.NoError(suite.T(), err)
	
	data, ok := apiResponse["data"]
	assert.True(suite.T(), ok)
	
	dataBytes, _ := json.Marshal(data)
	var response dto.BookResponse
	err = json.Unmarshal(dataBytes, &response)
	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), expectedResponse.ID, response.ID)
}

func (suite *HandlerIntegrationTestSuite) TestUpdateBook_Success() {
	// Arrange
	bookID := "550e8400-e29b-41d4-a716-446655440002" // Valid UUID format
	req := testutils.CreateTestBookRequest()
	expectedResponse := testutils.CreateTestBookResponse()
	expectedResponse.ID = bookID
	expectedResponse.Title = req.Title

	suite.mockBookService.On("UpdateBook", bookID, mock.AnythingOfType("dto.BookRequest")).Return(expectedResponse, nil)

	// Act
	w := httptest.NewRecorder()
	body, _ := json.Marshal(req)
	request, _ := http.NewRequest("PUT", "/api/books/"+bookID, bytes.NewBuffer(body))
	request.Header.Set("Content-Type", "application/json")
	suite.router.ServeHTTP(w, request)

	// Assert
	assert.Equal(suite.T(), http.StatusOK, w.Code)

	var apiResponse map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &apiResponse)
	assert.NoError(suite.T(), err)
	
	data, ok := apiResponse["data"]
	assert.True(suite.T(), ok)
	
	dataBytes, _ := json.Marshal(data)
	var response dto.BookResponse
	err = json.Unmarshal(dataBytes, &response)
	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), expectedResponse.ID, response.ID)
	assert.Equal(suite.T(), expectedResponse.Title, response.Title)
}

func (suite *HandlerIntegrationTestSuite) TestDeleteBook_Success() {
	// Arrange
	bookID := "550e8400-e29b-41d4-a716-446655440000" // Valid UUID format

	suite.mockBookService.On("DeleteBook", bookID).Return(nil)

	// Act
	w := httptest.NewRecorder()
	request, _ := http.NewRequest("DELETE", "/api/books/"+bookID, nil)
	suite.router.ServeHTTP(w, request)

	// Assert
	assert.Equal(suite.T(), http.StatusNoContent, w.Code)
}

// Quote Handler Integration Tests
func (suite *HandlerIntegrationTestSuite) TestGetRandomQuote_Success() {
	// Arrange
	expectedResponse := &dto.QuoteResponse{
		Quote: dto.QuoteData{
			ID:          "quote-1",
			Content:     "Test quote content",
			Author:      "Test Author",
			Tags:        []string{"inspiration", "test"},
			Length:      18,
			DateAdded:   "2023-01-01",
		},
	}

	suite.mockQuoteService.On("GetRandomQuote", mock.Anything).Return(expectedResponse, nil)

	// Act
	w := httptest.NewRecorder()
	request, _ := http.NewRequest("GET", "/api/quotes/random", nil)
	suite.router.ServeHTTP(w, request)

	// Assert
	assert.Equal(suite.T(), http.StatusOK, w.Code)

	var apiResponse map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &apiResponse)
	assert.NoError(suite.T(), err)
	
	data, ok := apiResponse["data"]
	assert.True(suite.T(), ok)
	
	dataBytes, _ := json.Marshal(data)
	var response dto.QuoteResponse
	err = json.Unmarshal(dataBytes, &response)
	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), expectedResponse.Quote.ID, response.Quote.ID)
	assert.Equal(suite.T(), expectedResponse.Quote.Content, response.Quote.Content)
	assert.Equal(suite.T(), expectedResponse.Quote.Author, response.Quote.Author)
}

// Health Check Test
func (suite *HandlerIntegrationTestSuite) TestHealthCheck() {
	// Act
	w := httptest.NewRecorder()
	request, _ := http.NewRequest("GET", "/health", nil)
	suite.router.ServeHTTP(w, request)

	// Assert
	assert.Equal(suite.T(), http.StatusOK, w.Code)

	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), "ok", response["status"])
}

// Error Handling Tests
func (suite *HandlerIntegrationTestSuite) TestGetBookByID_NotFound() {
	// Arrange
	bookID := "550e8400-e29b-41d4-a716-446655440000" // Valid UUID format

	suite.mockBookService.On("GetBookByID", bookID).Return(nil, assert.AnError)

	// Act
	w := httptest.NewRecorder()
	request, _ := http.NewRequest("GET", "/api/books/"+bookID, nil)
	suite.router.ServeHTTP(w, request)

	// Assert
	assert.Equal(suite.T(), http.StatusNotFound, w.Code)
}

func (suite *HandlerIntegrationTestSuite) TestCreateBook_InvalidJSON() {
	// Act
	w := httptest.NewRecorder()
	request, _ := http.NewRequest("POST", "/api/books", bytes.NewBuffer([]byte("invalid json")))
	request.Header.Set("Content-Type", "application/json")
	suite.router.ServeHTTP(w, request)

	// Assert
	assert.Equal(suite.T(), http.StatusBadRequest, w.Code)
}

// Run the test suite
func TestHandlerIntegrationTestSuite(t *testing.T) {
	suite.Run(t, new(HandlerIntegrationTestSuite))
}

// Additional integration tests for edge cases
func TestCORSHeaders(t *testing.T) {
	// This test would check CORS headers if implemented
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.GET("/test", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "test"})
	})

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/test", nil)
	req.Header.Set("Origin", "http://localhost:3000")
	router.ServeHTTP(w, req)

	// In a real app with CORS middleware, you would check for CORS headers
	// For now, we just verify the endpoint exists
	assert.Equal(t, http.StatusOK, w.Code)
}

func TestContentTypeValidation(t *testing.T) {
	// Test that endpoints properly handle different content types
	gin.SetMode(gin.TestMode)
	router := gin.New()
	mockBookService := new(mocks.MockBookService)
	bookHandler := handler.NewBookHandler(mockBookService)
	router.POST("/books", bookHandler.CreateBook)

	// Test with wrong content type
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/books", bytes.NewBuffer([]byte("test")))
	req.Header.Set("Content-Type", "text/plain")
	router.ServeHTTP(w, req)

	// Should return bad request for non-JSON content
	assert.Equal(t, http.StatusBadRequest, w.Code)
}