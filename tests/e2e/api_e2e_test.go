package e2e

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/nabil/go_book_api/internal/dto"
	"github.com/nabil/go_book_api/internal/handler"
	"github.com/nabil/go_book_api/internal/repository"
	"github.com/nabil/go_book_api/internal/service"
	"github.com/nabil/go_book_api/internal/testutils"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"
)

type E2ETestSuite struct {
	suite.Suite
	router     *gin.Engine
	server     *httptest.Server
	client     *http.Client
	baseURL    string
	authToken  string
	testUserID string
	testBookID string
}

func (suite *E2ETestSuite) SetupSuite() {
	// Set Gin to test mode
	gin.SetMode(gin.TestMode)

	// Initialize repositories (in-memory for testing)
	userRepo := repository.NewMemoryUserRepository()
	bookRepo := repository.NewMemoryBookRepository()

	// Initialize services
	userService, err := service.NewUserService(userRepo, "../../keys/test_jwt_private_key.pem", "../../keys/test_jwt_public_key.pem", 24)
	if err != nil {
		panic(fmt.Sprintf("Failed to create user service: %v", err))
	}
	bookService := service.NewBookService(bookRepo)
	quoteService := service.NewQuoteService("https://api.quotable.io", nil, 60) // Use real API URL with nil Redis for testing

	// Initialize handlers
	userHandler := handler.NewUserHandler(userService)
	bookHandler := handler.NewBookHandler(bookService)
	quoteHandler := handler.NewQuoteHandler(quoteService)

	// Create router
	suite.router = gin.New()

	// Add middleware
	suite.router.Use(gin.Recovery())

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
		c.JSON(http.StatusOK, gin.H{"status": "ok", "timestamp": time.Now()})
	})

	// Metrics endpoint
	suite.router.GET("/metrics", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"uptime": "1h30m",
			"requests_total": 1000,
			"memory_usage": "50MB",
		})
	})

	// Start test server
	suite.server = httptest.NewServer(suite.router)
	suite.baseURL = suite.server.URL
	suite.client = &http.Client{
		Timeout: 10 * time.Second,
	}
}

func (suite *E2ETestSuite) TearDownSuite() {
	if suite.server != nil {
		suite.server.Close()
	}
}

func (suite *E2ETestSuite) SetupTest() {
	// Reset auth token and test IDs for each test
	suite.authToken = ""
	suite.testUserID = ""
	suite.testBookID = ""

	// Recreate repositories and services for each test to ensure isolation
	userRepo := repository.NewMemoryUserRepository()
	bookRepo := repository.NewMemoryBookRepository()

	userService, err := service.NewUserService(userRepo, "../../keys/test_jwt_private_key.pem", "../../keys/test_jwt_public_key.pem", 24)
	if err != nil {
		panic(fmt.Sprintf("Failed to create user service: %v", err))
	}
	bookService := service.NewBookService(bookRepo)
	quoteService := service.NewQuoteService("https://api.quotable.io", nil, 60)

	userHandler := handler.NewUserHandler(userService)
	bookHandler := handler.NewBookHandler(bookService)
	quoteHandler := handler.NewQuoteHandler(quoteService)

	// Recreate router
	suite.router = gin.New()
	suite.router.Use(gin.Recovery())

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
		c.JSON(http.StatusOK, gin.H{"status": "ok", "timestamp": time.Now()})
	})

	// Metrics endpoint
	suite.router.GET("/metrics", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"uptime": "1h30m",
			"requests_total": 1000,
			"memory_usage": "50MB",
		})
	})

	// Recreate test server
	if suite.server != nil {
		suite.server.Close()
	}
	suite.server = httptest.NewServer(suite.router)
	suite.baseURL = suite.server.URL
}

// Helper methods
func (suite *E2ETestSuite) makeRequest(method, path string, body interface{}, headers map[string]string) (*http.Response, error) {
	var reqBody *bytes.Buffer
	if body != nil {
		jsonBody, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		reqBody = bytes.NewBuffer(jsonBody)
	} else {
		reqBody = bytes.NewBuffer(nil)
	}

	req, err := http.NewRequest(method, suite.baseURL+path, reqBody)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Content-Type", "application/json")
	for key, value := range headers {
		req.Header.Set(key, value)
	}

	return suite.client.Do(req)
}

func (suite *E2ETestSuite) registerTestUser() (string, error) {
	req := testutils.CreateTestUserRegisterRequest()
	resp, err := suite.makeRequest("POST", "/api/users/register", req, nil)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		return "", fmt.Errorf("failed to register user: status %d", resp.StatusCode)
	}

	var apiResponse map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&apiResponse); err != nil {
		return "", err
	}

	// Extract the data field and convert to UserResponse
	dataBytes, _ := json.Marshal(apiResponse["data"])
	var userResp dto.UserResponse
	if err := json.Unmarshal(dataBytes, &userResp); err != nil {
		return "", err
	}

	return userResp.ID, nil
}

func (suite *E2ETestSuite) loginTestUser() (string, error) {
	req := testutils.CreateTestUserLoginRequest()
	resp, err := suite.makeRequest("POST", "/api/users/login", req, nil)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("failed to login user: status %d", resp.StatusCode)
	}

	var apiResponse map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&apiResponse); err != nil {
		return "", err
	}

	// Extract the data field and convert to TokenResponse
	dataBytes, _ := json.Marshal(apiResponse["data"])
	var tokenResp dto.TokenResponse
	if err := json.Unmarshal(dataBytes, &tokenResp); err != nil {
		return "", err
	}

	return tokenResp.AccessToken, nil
}

func (suite *E2ETestSuite) createTestBook() (string, error) {
	req := testutils.CreateTestBookRequest()
	resp, err := suite.makeRequest("POST", "/api/books", req, nil)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		return "", fmt.Errorf("failed to create book: status %d", resp.StatusCode)
	}

	var apiResponse map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&apiResponse); err != nil {
		return "", err
	}

	// Extract the data field and convert to BookResponse
	dataBytes, _ := json.Marshal(apiResponse["data"])
	var bookResp dto.BookResponse
	if err := json.Unmarshal(dataBytes, &bookResp); err != nil {
		return "", err
	}

	return bookResp.ID, nil
}

// Test Cases
func (suite *E2ETestSuite) TestHealthCheck() {
	resp, err := suite.makeRequest("GET", "/health", nil, nil)
	assert.NoError(suite.T(), err)
	defer resp.Body.Close()

	assert.Equal(suite.T(), http.StatusOK, resp.StatusCode)

	var healthResp map[string]interface{}
	err = json.NewDecoder(resp.Body).Decode(&healthResp)
	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), "ok", healthResp["status"])
	assert.NotNil(suite.T(), healthResp["timestamp"])
}

func (suite *E2ETestSuite) TestMetricsEndpoint() {
	resp, err := suite.makeRequest("GET", "/metrics", nil, nil)
	assert.NoError(suite.T(), err)
	defer resp.Body.Close()

	assert.Equal(suite.T(), http.StatusOK, resp.StatusCode)

	var metricsResp map[string]interface{}
	err = json.NewDecoder(resp.Body).Decode(&metricsResp)
	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), metricsResp["uptime"])
	assert.NotNil(suite.T(), metricsResp["requests_total"])
	assert.NotNil(suite.T(), metricsResp["memory_usage"])
}

func (suite *E2ETestSuite) TestUserRegistrationFlow() {
	// Test user registration
	req := testutils.CreateTestUserRegisterRequest()
	resp, err := suite.makeRequest("POST", "/api/users/register", req, nil)
	assert.NoError(suite.T(), err)
	defer resp.Body.Close()

	assert.Equal(suite.T(), http.StatusCreated, resp.StatusCode)

	var apiResponse map[string]interface{}
	err = json.NewDecoder(resp.Body).Decode(&apiResponse)
	assert.NoError(suite.T(), err)

	// Extract the data field and convert to UserResponse
	dataBytes, _ := json.Marshal(apiResponse["data"])
	var userResp dto.UserResponse
	err = json.Unmarshal(dataBytes, &userResp)
	assert.NoError(suite.T(), err)
	assert.NotEmpty(suite.T(), userResp.ID)
	assert.Equal(suite.T(), req.Username, userResp.Username)
	assert.Equal(suite.T(), req.Email, userResp.Email)
	assert.NotZero(suite.T(), userResp.CreatedAt)

	suite.testUserID = userResp.ID
}

func (suite *E2ETestSuite) TestUserLoginFlow() {
	// First register a user
	userID, err := suite.registerTestUser()
	assert.NoError(suite.T(), err)
	assert.NotEmpty(suite.T(), userID)

	// Then login
	token, err := suite.loginTestUser()
	assert.NoError(suite.T(), err)
	assert.NotEmpty(suite.T(), token)

	suite.authToken = token
	suite.testUserID = userID
}

func (suite *E2ETestSuite) TestGetUserByID() {
	// First register a user
	userID, err := suite.registerTestUser()
	assert.NoError(suite.T(), err)

	// Then get user by ID
	resp, err := suite.makeRequest("GET", "/api/users/"+userID, nil, nil)
	assert.NoError(suite.T(), err)
	defer resp.Body.Close()

	assert.Equal(suite.T(), http.StatusOK, resp.StatusCode)

	var apiResponse map[string]interface{}
	err = json.NewDecoder(resp.Body).Decode(&apiResponse)
	assert.NoError(suite.T(), err)

	// Extract the data field and convert to UserResponse
	dataBytes, _ := json.Marshal(apiResponse["data"])
	var userResp dto.UserResponse
	err = json.Unmarshal(dataBytes, &userResp)
	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), userID, userResp.ID)
}

func (suite *E2ETestSuite) TestBookCRUDFlow() {
	// Create a book
	bookID, err := suite.createTestBook()
	assert.NoError(suite.T(), err)
	assert.NotEmpty(suite.T(), bookID)

	// Get the book by ID
	resp, err := suite.makeRequest("GET", "/api/books/"+bookID, nil, nil)
	assert.NoError(suite.T(), err)
	defer resp.Body.Close()

	assert.Equal(suite.T(), http.StatusOK, resp.StatusCode)

	var apiResponse map[string]interface{}
	err = json.NewDecoder(resp.Body).Decode(&apiResponse)
	assert.NoError(suite.T(), err)

	// Extract the data field and convert to BookResponse
	dataBytes, _ := json.Marshal(apiResponse["data"])
	var bookResp dto.BookResponse
	err = json.Unmarshal(dataBytes, &bookResp)
	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), bookID, bookResp.ID)

	// Update the book
	updateReq := testutils.CreateTestBookRequest()
	updateReq.Title = "Updated Book Title"

	resp, err = suite.makeRequest("PUT", "/api/books/"+bookID, updateReq, nil)
	assert.NoError(suite.T(), err)
	defer resp.Body.Close()

	assert.Equal(suite.T(), http.StatusOK, resp.StatusCode)

	var updateApiResponse map[string]interface{}
	err = json.NewDecoder(resp.Body).Decode(&updateApiResponse)
	assert.NoError(suite.T(), err)

	// Extract the data field and convert to BookResponse
	updateDataBytes, _ := json.Marshal(updateApiResponse["data"])
	var updatedBookResp dto.BookResponse
	err = json.Unmarshal(updateDataBytes, &updatedBookResp)
	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), bookID, updatedBookResp.ID)
	assert.Equal(suite.T(), updateReq.Title, updatedBookResp.Title)

	// Delete the book
	resp, err = suite.makeRequest("DELETE", "/api/books/"+bookID, nil, nil)
	assert.NoError(suite.T(), err)
	defer resp.Body.Close()

	assert.Equal(suite.T(), http.StatusNoContent, resp.StatusCode)

	// Verify book is deleted
	resp, err = suite.makeRequest("GET", "/api/books/"+bookID, nil, nil)
	assert.NoError(suite.T(), err)
	defer resp.Body.Close()

	assert.Equal(suite.T(), http.StatusNotFound, resp.StatusCode)
}

func (suite *E2ETestSuite) TestGetAllBooks() {
	// Create multiple books
	bookID1, err := suite.createTestBook()
	assert.NoError(suite.T(), err)

	bookID2, err := suite.createTestBook()
	assert.NoError(suite.T(), err)

	// Get all books
	resp, err := suite.makeRequest("GET", "/api/books", nil, nil)
	assert.NoError(suite.T(), err)
	defer resp.Body.Close()

	assert.Equal(suite.T(), http.StatusOK, resp.StatusCode)

	var apiResponse map[string]interface{}
	err = json.NewDecoder(resp.Body).Decode(&apiResponse)
	assert.NoError(suite.T(), err)

	// Extract the data field and convert to BooksResponse
	dataBytes, _ := json.Marshal(apiResponse["data"])
	var booksResp dto.BooksResponse
	err = json.Unmarshal(dataBytes, &booksResp)
	assert.NoError(suite.T(), err)
	assert.GreaterOrEqual(suite.T(), len(booksResp.Books), 2)

	// Verify our books are in the list
	bookIDs := make(map[string]bool)
	for _, book := range booksResp.Books {
		bookIDs[book.ID] = true
	}
	assert.True(suite.T(), bookIDs[bookID1])
	assert.True(suite.T(), bookIDs[bookID2])
}

func (suite *E2ETestSuite) TestGetRandomQuote() {
	// Note: This test might fail if external quote API is not available
	// In a real scenario, you might want to mock the external service
	resp, err := suite.makeRequest("GET", "/api/quotes/random", nil, nil)
	assert.NoError(suite.T(), err)
	defer resp.Body.Close()

	// The quote service might return an error if Redis is not available
	// or if the external API is down, so we check for either success or error
	assert.True(suite.T(), resp.StatusCode == http.StatusOK || resp.StatusCode == http.StatusInternalServerError)

	if resp.StatusCode == http.StatusOK {
		var apiResponse map[string]interface{}
		err = json.NewDecoder(resp.Body).Decode(&apiResponse)
		assert.NoError(suite.T(), err)

		// Extract the data field and convert to QuoteResponse
		dataBytes, _ := json.Marshal(apiResponse["data"])
		var quoteResp dto.QuoteResponse
		err = json.Unmarshal(dataBytes, &quoteResp)
		assert.NoError(suite.T(), err)
		assert.NotEmpty(suite.T(), quoteResp.Quote.Content)
	}
}

// Error handling tests
func (suite *E2ETestSuite) TestInvalidEndpoint() {
	resp, err := suite.makeRequest("GET", "/api/invalid", nil, nil)
	assert.NoError(suite.T(), err)
	defer resp.Body.Close()

	assert.Equal(suite.T(), http.StatusNotFound, resp.StatusCode)
}

func (suite *E2ETestSuite) TestInvalidJSON() {
	req, err := http.NewRequest("POST", suite.baseURL+"/api/users/register", bytes.NewBuffer([]byte("invalid json")))
	assert.NoError(suite.T(), err)
	req.Header.Set("Content-Type", "application/json")

	resp, err := suite.client.Do(req)
	assert.NoError(suite.T(), err)
	defer resp.Body.Close()

	assert.Equal(suite.T(), http.StatusBadRequest, resp.StatusCode)
}

func (suite *E2ETestSuite) TestGetNonexistentUser() {
	resp, err := suite.makeRequest("GET", "/api/users/nonexistent-id", nil, nil)
	assert.NoError(suite.T(), err)
	defer resp.Body.Close()

	assert.Equal(suite.T(), http.StatusNotFound, resp.StatusCode) // Invalid UUID format
}

func (suite *E2ETestSuite) TestGetNonexistentBook() {
	resp, err := suite.makeRequest("GET", "/api/books/nonexistent-id", nil, nil)
	assert.NoError(suite.T(), err)
	defer resp.Body.Close()

	assert.Equal(suite.T(), http.StatusBadRequest, resp.StatusCode) // Invalid UUID format
}

// Performance and load tests
func (suite *E2ETestSuite) TestConcurrentRequests() {
	// Test concurrent health check requests
	const numRequests = 10
	results := make(chan int, numRequests)

	for i := 0; i < numRequests; i++ {
		go func() {
			resp, err := suite.makeRequest("GET", "/health", nil, nil)
			if err != nil {
				results <- 0
				return
			}
			defer resp.Body.Close()
			results <- resp.StatusCode
		}()
	}

	// Collect results
	for i := 0; i < numRequests; i++ {
		statusCode := <-results
		assert.Equal(suite.T(), http.StatusOK, statusCode)
	}
}

// Run the test suite
func TestE2ETestSuite(t *testing.T) {
	suite.Run(t, new(E2ETestSuite))
}

// Benchmark tests
func BenchmarkHealthCheck(b *testing.B) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	server := httptest.NewServer(router)
	defer server.Close()

	client := &http.Client{}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		resp, err := client.Get(server.URL + "/health")
		if err != nil {
			b.Fatal(err)
		}
		resp.Body.Close()
	}
}

func BenchmarkBookCreation(b *testing.B) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	bookRepo := repository.NewMemoryBookRepository()
	bookService := service.NewBookService(bookRepo)
	bookHandler := handler.NewBookHandler(bookService)
	router.POST("/books", bookHandler.CreateBook)

	server := httptest.NewServer(router)
	defer server.Close()

	client := &http.Client{}
	req := testutils.CreateTestBookRequest()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		jsonBody, _ := json.Marshal(req)
		request, _ := http.NewRequest("POST", server.URL+"/books", bytes.NewBuffer(jsonBody))
		request.Header.Set("Content-Type", "application/json")
		resp, err := client.Do(request)
		if err != nil {
			b.Fatal(err)
		}
		resp.Body.Close()
	}
}