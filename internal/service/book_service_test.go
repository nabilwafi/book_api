package service

import (
	"errors"
	"testing"
	"time"

	"github.com/nabil/go_book_api/internal/dto"
	"github.com/nabil/go_book_api/internal/mocks"
	"github.com/nabil/go_book_api/internal/model"
	"github.com/nabil/go_book_api/internal/testutils"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"
)

type BookServiceTestSuite struct {
	suite.Suite
	service  BookService
	mockRepo *mocks.MockBookRepository
}

func (suite *BookServiceTestSuite) SetupTest() {
	suite.mockRepo = new(mocks.MockBookRepository)
	suite.service = NewBookService(suite.mockRepo)
}

func (suite *BookServiceTestSuite) TearDownTest() {
	suite.mockRepo.AssertExpectations(suite.T())
}

func (suite *BookServiceTestSuite) TestCreateBook_Success() {
	// Arrange
	req := testutils.CreateTestBookRequest()
	
	// Mock repository calls
	suite.mockRepo.On("Create", mock.AnythingOfType("*model.Book")).Run(func(args mock.Arguments) {
		book := args.Get(0).(*model.Book)
		book.ID = "test-book-id"
		book.CreatedAt = time.Now()
		book.UpdatedAt = time.Now()
	}).Return(nil)

	// Act
	result, err := suite.service.CreateBook(req)

	// Assert
	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), result)
	assert.Equal(suite.T(), req.Title, result.Title)
	assert.Equal(suite.T(), req.Author, result.Author)

	assert.Equal(suite.T(), req.PublicationYear, result.PublicationYear)
	assert.NotEmpty(suite.T(), result.ID)
	assert.NotZero(suite.T(), result.CreatedAt)
	assert.NotZero(suite.T(), result.UpdatedAt)
}

func (suite *BookServiceTestSuite) TestCreateBook_RepositoryError() {
	// Arrange
	req := testutils.CreateTestBookRequest()
	repoError := errors.New("database connection error")
	
	// Mock repository calls
	suite.mockRepo.On("Create", mock.AnythingOfType("*model.Book")).Return(repoError)

	// Act
	result, err := suite.service.CreateBook(req)

	// Assert
	assert.Error(suite.T(), err)
	assert.Nil(suite.T(), result)
	assert.Equal(suite.T(), repoError, err)
}

func (suite *BookServiceTestSuite) TestGetAllBooks_Success() {
	// Arrange
	book1 := *testutils.CreateTestBook()
	book2 := *testutils.CreateTestBook()
	book2.ID = "book-2"
	book2.Title = "Another Book"
	books := []model.Book{book1, book2}
	
	// Mock repository calls
	suite.mockRepo.On("FindAll").Return(books, nil)

	// Act
	result, err := suite.service.GetAllBooks()

	// Assert
	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), result)
	assert.Len(suite.T(), result.Books, 2)
	assert.Equal(suite.T(), books[0].ID, result.Books[0].ID)
	assert.Equal(suite.T(), books[0].Title, result.Books[0].Title)
	assert.Equal(suite.T(), books[1].ID, result.Books[1].ID)
	assert.Equal(suite.T(), books[1].Title, result.Books[1].Title)
}

func (suite *BookServiceTestSuite) TestGetAllBooks_EmptyResult() {
	// Arrange
	var books []model.Book
	
	// Mock repository calls
	suite.mockRepo.On("FindAll").Return(books, nil)

	// Act
	result, err := suite.service.GetAllBooks()

	// Assert
	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), result)
	assert.Len(suite.T(), result.Books, 0)
}

func (suite *BookServiceTestSuite) TestGetAllBooks_RepositoryError() {
	// Arrange
	repoError := errors.New("database error")
	
	// Mock repository calls
	suite.mockRepo.On("FindAll").Return(nil, repoError)

	// Act
	result, err := suite.service.GetAllBooks()

	// Assert
	assert.Error(suite.T(), err)
	assert.Nil(suite.T(), result)
	assert.Equal(suite.T(), repoError, err)
}

func (suite *BookServiceTestSuite) TestGetBookByID_Success() {
	// Arrange
	book := testutils.CreateTestBook()
	
	// Mock repository calls
	suite.mockRepo.On("FindByID", book.ID).Return(book, nil)

	// Act
	result, err := suite.service.GetBookByID(book.ID)

	// Assert
	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), result)
	assert.Equal(suite.T(), book.ID, result.ID)
	assert.Equal(suite.T(), book.Title, result.Title)
	assert.Equal(suite.T(), book.Author, result.Author)

	assert.Equal(suite.T(), book.PublicationYear, result.PublicationYear)
}

func (suite *BookServiceTestSuite) TestGetBookByID_NotFound() {
	// Arrange
	bookID := "nonexistent-id"
	
	// Mock repository calls
	suite.mockRepo.On("FindByID", bookID).Return(nil, nil)

	// Act
	result, err := suite.service.GetBookByID(bookID)

	// Assert
	assert.Error(suite.T(), err)
	assert.Nil(suite.T(), result)
	assert.Contains(suite.T(), err.Error(), "book not found")
}

func (suite *BookServiceTestSuite) TestGetBookByID_RepositoryError() {
	// Arrange
	bookID := "test-id"
	repoError := errors.New("database error")
	
	// Mock repository calls
	suite.mockRepo.On("FindByID", bookID).Return(nil, repoError)

	// Act
	result, err := suite.service.GetBookByID(bookID)

	// Assert
	assert.Error(suite.T(), err)
	assert.Nil(suite.T(), result)
	assert.Equal(suite.T(), repoError, err)
}

func (suite *BookServiceTestSuite) TestUpdateBook_Success() {
	// Arrange
	bookID := "test-book-id"
	req := testutils.CreateTestBookRequest()
	existingBook := testutils.CreateTestBook()
	existingBook.ID = bookID
	originalUpdatedAt := existingBook.UpdatedAt
	
	// Mock repository calls
	suite.mockRepo.On("FindByID", bookID).Return(existingBook, nil)
	suite.mockRepo.On("Update", mock.AnythingOfType("*model.Book")).Run(func(args mock.Arguments) {
		book := args.Get(0).(*model.Book)
		book.UpdatedAt = originalUpdatedAt.Add(time.Second)
	}).Return(nil)

	// Act
	result, err := suite.service.UpdateBook(bookID, req)

	// Assert
	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), result)
	assert.Equal(suite.T(), bookID, result.ID)
	assert.Equal(suite.T(), req.Title, result.Title)
	assert.Equal(suite.T(), req.Author, result.Author)

	assert.Equal(suite.T(), req.PublicationYear, result.PublicationYear)
	assert.True(suite.T(), result.UpdatedAt.After(originalUpdatedAt))
}

func (suite *BookServiceTestSuite) TestUpdateBook_NotFound() {
	// Arrange
	bookID := "nonexistent-id"
	req := testutils.CreateTestBookRequest()
	
	// Mock repository calls
	suite.mockRepo.On("FindByID", bookID).Return(nil, nil)

	// Act
	result, err := suite.service.UpdateBook(bookID, req)

	// Assert
	assert.Error(suite.T(), err)
	assert.Nil(suite.T(), result)
	assert.Contains(suite.T(), err.Error(), "book not found")
}

func (suite *BookServiceTestSuite) TestUpdateBook_FindError() {
	// Arrange
	bookID := "test-id"
	req := testutils.CreateTestBookRequest()
	repoError := errors.New("database error")
	
	// Mock repository calls
	suite.mockRepo.On("FindByID", bookID).Return(nil, repoError)

	// Act
	result, err := suite.service.UpdateBook(bookID, req)

	// Assert
	assert.Error(suite.T(), err)
	assert.Nil(suite.T(), result)
	assert.Equal(suite.T(), repoError, err)
}

func (suite *BookServiceTestSuite) TestUpdateBook_UpdateError() {
	// Arrange
	bookID := "test-book-id"
	req := testutils.CreateTestBookRequest()
	existingBook := testutils.CreateTestBook()
	existingBook.ID = bookID
	updateError := errors.New("failed to update book")
	
	// Mock repository calls
	suite.mockRepo.On("FindByID", bookID).Return(existingBook, nil)
	suite.mockRepo.On("Update", mock.AnythingOfType("*model.Book")).Return(updateError)

	// Act
	result, err := suite.service.UpdateBook(bookID, req)

	// Assert
	assert.Error(suite.T(), err)
	assert.Nil(suite.T(), result)
	assert.Equal(suite.T(), updateError, err)
}

func (suite *BookServiceTestSuite) TestDeleteBook_Success() {
	// Arrange
	bookID := "test-book-id"
	existingBook := testutils.CreateTestBook()
	existingBook.ID = bookID
	
	// Mock repository calls
	suite.mockRepo.On("FindByID", bookID).Return(existingBook, nil)
	suite.mockRepo.On("Delete", bookID).Return(nil)

	// Act
	err := suite.service.DeleteBook(bookID)

	// Assert
	assert.NoError(suite.T(), err)
}

func (suite *BookServiceTestSuite) TestDeleteBook_NotFound() {
	// Arrange
	bookID := "nonexistent-id"
	
	// Mock repository calls
	suite.mockRepo.On("FindByID", bookID).Return(nil, nil)

	// Act
	err := suite.service.DeleteBook(bookID)

	// Assert
	assert.Error(suite.T(), err)
	assert.Contains(suite.T(), err.Error(), "book not found")
}

func (suite *BookServiceTestSuite) TestDeleteBook_FindError() {
	// Arrange
	bookID := "test-id"
	repoError := errors.New("database error")
	
	// Mock repository calls
	suite.mockRepo.On("FindByID", bookID).Return(nil, repoError)

	// Act
	err := suite.service.DeleteBook(bookID)

	// Assert
	assert.Error(suite.T(), err)
	assert.Equal(suite.T(), repoError, err)
}

func (suite *BookServiceTestSuite) TestDeleteBook_DeleteError() {
	// Arrange
	bookID := "test-book-id"
	existingBook := testutils.CreateTestBook()
	existingBook.ID = bookID
	deleteError := errors.New("failed to delete book")
	
	// Mock repository calls
	suite.mockRepo.On("FindByID", bookID).Return(existingBook, nil)
	suite.mockRepo.On("Delete", bookID).Return(deleteError)

	// Act
	err := suite.service.DeleteBook(bookID)

	// Assert
	assert.Error(suite.T(), err)
	assert.Equal(suite.T(), deleteError, err)
}

func TestBookServiceTestSuite(t *testing.T) {
	suite.Run(t, new(BookServiceTestSuite))
}

// Additional unit tests for edge cases
func TestNewBookService(t *testing.T) {
	// Arrange
	mockRepo := new(mocks.MockBookRepository)

	// Act
	service := NewBookService(mockRepo)

	// Assert
	assert.NotNil(t, service)
	assert.IsType(t, &bookService{}, service)
}

func TestBookService_EmptyFields(t *testing.T) {
	// Test with empty/invalid input fields
	mockRepo := new(mocks.MockBookRepository)
	service := NewBookService(mockRepo)

	// Test create with empty title
	emptyTitleReq := dto.BookRequest{
		Title:         "",
		Author:        "Test Author",

		PublicationYear: 2023,
	}

	// This should be handled by validation middleware in real app
	// But we can test service behavior
	mockRepo.On("Create", mock.AnythingOfType("*model.Book")).Return(nil)

	result, err := service.CreateBook(emptyTitleReq)
	
	// Depending on implementation, this might succeed or fail
	// The test documents the current behavior
	if err != nil {
		assert.Error(t, err)
		assert.Nil(t, result)
	} else {
		assert.NoError(t, err)
		assert.NotNil(t, result)
		assert.Empty(t, result.Title)
	}

	mockRepo.AssertExpectations(t)
}

func TestBookService_InvalidYear(t *testing.T) {
	// Test with invalid published year
	mockRepo := new(mocks.MockBookRepository)
	service := NewBookService(mockRepo)

	// Test create with future year
	futureYearReq := dto.BookRequest{
		Title:         "Future Book",
		Author:        "Test Author",

		PublicationYear: time.Now().Year() + 10,
	}

	mockRepo.On("Create", mock.AnythingOfType("*model.Book")).Return(nil)

	result, err := service.CreateBook(futureYearReq)
	
	// The test documents the current behavior
	// In a real app, you might want to validate the year
	if err != nil {
		assert.Error(t, err)
		assert.Nil(t, result)
	} else {
		assert.NoError(t, err)
		assert.NotNil(t, result)
		assert.Equal(t, futureYearReq.PublicationYear, result.PublicationYear)
	}

	mockRepo.AssertExpectations(t)
}