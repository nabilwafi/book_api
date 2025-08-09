package repository

import (
	"errors"
	"testing"
	"time"

	"github.com/nabil/go_book_api/internal/model"
	"github.com/nabil/go_book_api/internal/testutils"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"
)

type BookRepositoryTestSuite struct {
	suite.Suite
	repo *mockBookRepository
}

type mockBookRepository struct {
	books map[string]*model.Book
}

func (m *mockBookRepository) Create(book *model.Book) error {
	book.ID = "generated-id-" + book.Title
	book.CreatedAt = time.Now()
	book.UpdatedAt = book.CreatedAt
	m.books[book.ID] = book
	return nil
}

func (m *mockBookRepository) FindAll() ([]model.Book, error) {
	books := make([]model.Book, 0, len(m.books))
	for _, book := range m.books {
		books = append(books, *book)
	}
	return books, nil
}

func (m *mockBookRepository) FindByID(id string) (*model.Book, error) {
	book, exists := m.books[id]
	if !exists {
		return nil, nil
	}
	return book, nil
}

func (m *mockBookRepository) Update(book *model.Book) error {
	if _, exists := m.books[book.ID]; !exists {
		return errors.New("book not found")
	}
	book.UpdatedAt = time.Now()
	m.books[book.ID] = book
	return nil
}

func (m *mockBookRepository) Delete(id string) error {
	if _, exists := m.books[id]; !exists {
		return errors.New("book not found")
	}
	delete(m.books, id)
	return nil
}

func (suite *BookRepositoryTestSuite) SetupTest() {
	suite.repo = &mockBookRepository{
		books: make(map[string]*model.Book),
	}
}

func (suite *BookRepositoryTestSuite) TestCreate_Success() {
	// Arrange
	book := testutils.CreateTestBook()
	book.ID = "" // ID should be generated

	// Act
	err := suite.repo.Create(book)

	// Assert
	assert.NoError(suite.T(), err)
	assert.NotEmpty(suite.T(), book.ID)
	assert.NotZero(suite.T(), book.CreatedAt)
	assert.NotZero(suite.T(), book.UpdatedAt)
	assert.Equal(suite.T(), book.CreatedAt, book.UpdatedAt)

	// Verify book is stored
	storedBook, exists := suite.repo.books[book.ID]
	assert.True(suite.T(), exists)
	assert.Equal(suite.T(), book, storedBook)
}

func (suite *BookRepositoryTestSuite) TestFindAll_Success() {
	// Arrange
	book1 := testutils.CreateTestBook()
	book1.ID = "book-1"
	book1.Title = "Book 1"
	suite.repo.books[book1.ID] = book1

	book2 := testutils.CreateTestBook()
	book2.ID = "book-2"
	book2.Title = "Book 2"
	suite.repo.books[book2.ID] = book2

	// Act
	books, err := suite.repo.FindAll()

	// Assert
	assert.NoError(suite.T(), err)
	assert.Len(suite.T(), books, 2)

	// Verify books are returned (order may vary)
	titles := make([]string, len(books))
	for i, book := range books {
		titles[i] = book.Title
	}
	assert.Contains(suite.T(), titles, "Book 1")
	assert.Contains(suite.T(), titles, "Book 2")
}

func (suite *BookRepositoryTestSuite) TestFindAll_Empty() {
	// Act
	books, err := suite.repo.FindAll()

	// Assert
	assert.NoError(suite.T(), err)
	assert.Empty(suite.T(), books)
}

func (suite *BookRepositoryTestSuite) TestFindByID_Success() {
	// Arrange
	book := testutils.CreateTestBook()
	suite.repo.books[book.ID] = book

	// Act
	foundBook, err := suite.repo.FindByID(book.ID)

	// Assert
	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), foundBook)
	assert.Equal(suite.T(), book.ID, foundBook.ID)
	assert.Equal(suite.T(), book.Title, foundBook.Title)
}

func (suite *BookRepositoryTestSuite) TestFindByID_NotFound() {
	// Act
	foundBook, err := suite.repo.FindByID("nonexistent-id")

	// Assert
	assert.NoError(suite.T(), err)
	assert.Nil(suite.T(), foundBook)
}

func (suite *BookRepositoryTestSuite) TestUpdate_Success() {
	// Arrange
	book := testutils.CreateTestBook()
	suite.repo.books[book.ID] = book
	originalUpdatedAt := book.UpdatedAt

	// Wait a bit to ensure UpdatedAt changes
	time.Sleep(time.Millisecond)

	// Modify book
	book.Title = "Updated Title"
	book.Author = "Updated Author"
	book.PublicationYear = 2024

	// Act
	err := suite.repo.Update(book)

	// Assert
	assert.NoError(suite.T(), err)
	assert.True(suite.T(), book.UpdatedAt.After(originalUpdatedAt))

	// Verify changes are persisted
	updatedBook := suite.repo.books[book.ID]
	assert.Equal(suite.T(), "Updated Title", updatedBook.Title)
	assert.Equal(suite.T(), "Updated Author", updatedBook.Author)
	assert.Equal(suite.T(), 2024, updatedBook.PublicationYear)
}

func (suite *BookRepositoryTestSuite) TestUpdate_NotFound() {
	// Arrange
	book := testutils.CreateTestBook()
	book.ID = "nonexistent-id"

	// Act
	err := suite.repo.Update(book)

	// Assert
	assert.Error(suite.T(), err)
	assert.Contains(suite.T(), err.Error(), "book not found")
}

func (suite *BookRepositoryTestSuite) TestDelete_Success() {
	// Arrange
	book := testutils.CreateTestBook()
	suite.repo.books[book.ID] = book

	// Act
	err := suite.repo.Delete(book.ID)

	// Assert
	assert.NoError(suite.T(), err)

	// Verify book is deleted
	_, exists := suite.repo.books[book.ID]
	assert.False(suite.T(), exists)
}

func (suite *BookRepositoryTestSuite) TestDelete_NotFound() {
	// Act
	err := suite.repo.Delete("nonexistent-id")

	// Assert
	assert.Error(suite.T(), err)
	assert.Contains(suite.T(), err.Error(), "book not found")
}

func TestBookRepositoryTestSuite(t *testing.T) {
	suite.Run(t, new(BookRepositoryTestSuite))
}