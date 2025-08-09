package testutils

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/nabil/go_book_api/internal/dto"
	"github.com/nabil/go_book_api/internal/model"
	"github.com/stretchr/testify/assert"
)

// SetupTestGin sets up a test Gin engine
func SetupTestGin() *gin.Engine {
	gin.SetMode(gin.TestMode)
	return gin.New()
}

// CreateTestUser creates a test user model
func CreateTestUser() *model.User {
	return &model.User{
		ID:           "test-user-id",
		Username:     "testuser",
		Email:        "test@example.com",
		PasswordHash: "hashedpassword",
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}
}

// CreateTestBook creates a test book model
func CreateTestBook() *model.Book {
	return &model.Book{
		ID:              "test-book-id",
		Title:           "Test Book",
		Author:          "Test Author",
		PublicationYear: 2023,
		Description:     "Test Description",
		CreatedAt:       time.Now(),
		UpdatedAt:       time.Now(),
	}
}

// CreateTestQuote creates a test quote model
func CreateTestQuote() *model.Quote {
	return &model.Quote{
		ID:        "test-quote-id",
		Content:   "Test quote content",
		Author:    "Test Author",
		Tags:      []string{"test", "quote"},
		Length:    18,
		DateAdded: "2023-01-01",
	}
}

// CreateTestUserRegisterRequest creates a test user register request
func CreateTestUserRegisterRequest() dto.UserRegisterRequest {
	return dto.UserRegisterRequest{
		Username: "testuser",
		Email:    "test@example.com",
		Password: "password123",
	}
}

// CreateTestUserLoginRequest creates a test user login request
func CreateTestUserLoginRequest() dto.UserLoginRequest {
	return dto.UserLoginRequest{
		Email:    "test@example.com",
		Password: "password123",
	}
}

// CreateTestBookRequest creates a test book request
func CreateTestBookRequest() dto.BookRequest {
	return dto.BookRequest{
		Title:           "Test Book",
		Author:          "Test Author",
		PublicationYear: 2023,
		Description:     "Test Description",
	}
}

// MakeJSONRequest creates a JSON HTTP request
func MakeJSONRequest(method, url string, body interface{}) (*http.Request, error) {
	var buf bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&buf).Encode(body); err != nil {
			return nil, err
		}
	}
	req, err := http.NewRequest(method, url, &buf)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	return req, nil
}

// PerformRequest performs a request and returns the response recorder
func PerformRequest(r *gin.Engine, req *http.Request) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

// AssertJSONResponse asserts that the response is valid JSON and matches expected status
func AssertJSONResponse(t *testing.T, w *httptest.ResponseRecorder, expectedStatus int) {
	assert.Equal(t, expectedStatus, w.Code)
	assert.Equal(t, "application/json; charset=utf-8", w.Header().Get("Content-Type"))
	
	// Verify that response body is valid JSON
	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err, "Response should be valid JSON")
}

// CreateTestUserResponse creates a test user response
func CreateTestUserResponse() *dto.UserResponse {
	return &dto.UserResponse{
		ID:        "test-user-id",
		Username:  "testuser",
		Email:     "test@example.com",
		CreatedAt: time.Now(),
	}
}

// CreateTestBookResponse creates a test book response
func CreateTestBookResponse() *dto.BookResponse {
	return &dto.BookResponse{
		ID:              "test-book-id",
		Title:           "Test Book",
		Author:          "Test Author",
		PublicationYear: 2023,
		Description:     "Test Description",
		CreatedAt:       time.Now(),
		UpdatedAt:       time.Now(),
	}
}

// ParseJSONResponse parses JSON response into a map
func ParseJSONResponse(t *testing.T, w *httptest.ResponseRecorder) map[string]interface{} {
	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	return response
}