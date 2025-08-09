package service

import (
	"errors"

	"github.com/nabil/go_book_api/internal/dto"
	"github.com/nabil/go_book_api/internal/model"
	"github.com/nabil/go_book_api/internal/repository"
)

// BookService defines the interface for book service operations
type BookService interface {
	CreateBook(req dto.BookRequest) (*dto.BookResponse, error)
	GetAllBooks() (*dto.BooksResponse, error)
	GetBookByID(id string) (*dto.BookResponse, error)
	UpdateBook(id string, req dto.BookRequest) (*dto.BookResponse, error)
	DeleteBook(id string) error
}

// bookService implements BookService interface
type bookService struct {
	bookRepo repository.BookRepository
}

// NewBookService creates a new book service
func NewBookService(bookRepo repository.BookRepository) BookService {
	return &bookService{
		bookRepo: bookRepo,
	}
}

// CreateBook creates a new book
func (s *bookService) CreateBook(req dto.BookRequest) (*dto.BookResponse, error) {
	// Create book entity from request
	book := &model.Book{
		Title:           req.Title,
		Author:          req.Author,
		PublicationYear: req.PublicationYear,
		Description:     req.Description,
	}

	// Save book to database
	err := s.bookRepo.Create(book)
	if err != nil {
		return nil, err
	}

	// Return book response
	return &dto.BookResponse{
		ID:              book.ID,
		Title:           book.Title,
		Author:          book.Author,
		PublicationYear: book.PublicationYear,
		Description:     book.Description,
		CreatedAt:       book.CreatedAt,
		UpdatedAt:       book.UpdatedAt,
	}, nil
}

// GetAllBooks retrieves all books
func (s *bookService) GetAllBooks() (*dto.BooksResponse, error) {
	// Get all books from database
	books, err := s.bookRepo.FindAll()
	if err != nil {
		return nil, err
	}

	// Convert to response format
	bookResponses := make([]dto.BookResponse, len(books))
	for i, book := range books {
		bookResponses[i] = dto.BookResponse{
			ID:              book.ID,
			Title:           book.Title,
			Author:          book.Author,
			PublicationYear: book.PublicationYear,
			Description:     book.Description,
			CreatedAt:       book.CreatedAt,
			UpdatedAt:       book.UpdatedAt,
		}
	}

	return &dto.BooksResponse{
		Books: bookResponses,
		Count: len(bookResponses),
	}, nil
}

// GetBookByID retrieves a book by ID
func (s *bookService) GetBookByID(id string) (*dto.BookResponse, error) {
	// Get book from database
	book, err := s.bookRepo.FindByID(id)
	if err != nil {
		return nil, err
	}

	if book == nil {
		return nil, errors.New("book not found")
	}

	// Return book response
	return &dto.BookResponse{
		ID:              book.ID,
		Title:           book.Title,
		Author:          book.Author,
		PublicationYear: book.PublicationYear,
		Description:     book.Description,
		CreatedAt:       book.CreatedAt,
		UpdatedAt:       book.UpdatedAt,
	}, nil
}

// UpdateBook updates a book
func (s *bookService) UpdateBook(id string, req dto.BookRequest) (*dto.BookResponse, error) {
	// Check if book exists
	existingBook, err := s.bookRepo.FindByID(id)
	if err != nil {
		return nil, err
	}

	if existingBook == nil {
		return nil, errors.New("book not found")
	}

	// Update book fields
	existingBook.Title = req.Title
	existingBook.Author = req.Author
	existingBook.PublicationYear = req.PublicationYear
	existingBook.Description = req.Description

	// Save updated book to database
	err = s.bookRepo.Update(existingBook)
	if err != nil {
		return nil, err
	}

	// Return updated book response
	return &dto.BookResponse{
		ID:              existingBook.ID,
		Title:           existingBook.Title,
		Author:          existingBook.Author,
		PublicationYear: existingBook.PublicationYear,
		Description:     existingBook.Description,
		CreatedAt:       existingBook.CreatedAt,
		UpdatedAt:       existingBook.UpdatedAt,
	}, nil
}

// DeleteBook deletes a book
func (s *bookService) DeleteBook(id string) error {
	// Check if book exists
	existingBook, err := s.bookRepo.FindByID(id)
	if err != nil {
		return err
	}

	if existingBook == nil {
		return errors.New("book not found")
	}

	// Delete book from database
	return s.bookRepo.Delete(id)
}