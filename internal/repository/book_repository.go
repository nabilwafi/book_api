package repository

import (
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/nabil/go_book_api/internal/model"
	"github.com/nabil/go_book_api/pkg/utils"
)

// BookRepository defines the interface for book repository operations
type BookRepository interface {
	Create(book *model.Book) error
	FindAll() ([]model.Book, error)
	FindByID(id string) (*model.Book, error)
	Update(book *model.Book) error
	Delete(id string) error
}

// bookRepository implements BookRepository interface
type bookRepository struct {
	db *sqlx.DB
}

// NewBookRepository creates a new book repository
func NewBookRepository(db *sqlx.DB) BookRepository {
	return &bookRepository{
		db: db,
	}
}

// Create inserts a new book into the database
func (r *bookRepository) Create(book *model.Book) error {
	// Generate UUID for new book
	book.ID = utils.GenerateUUIDStatic()
	
	query := `
		INSERT INTO books (id, title, author, publication_year, description, created_at, updated_at)
		VALUES (:id, :title, :author, :publication_year, :description, :created_at, :updated_at)
	`

	now := time.Now()
	book.CreatedAt = now
	book.UpdatedAt = now

	_, err := r.db.NamedExec(query, book)
	return err
}

// FindAll retrieves all books from the database
func (r *bookRepository) FindAll() ([]model.Book, error) {
	query := `
		SELECT id, title, author, publication_year, description, created_at, updated_at
		FROM books
		ORDER BY created_at DESC
	`

	books := []model.Book{}
	err := r.db.Select(&books, query)
	if err != nil {
		return nil, err
	}

	return books, nil
}

// FindByID finds a book by ID
func (r *bookRepository) FindByID(id string) (*model.Book, error) {
	// Validate UUID format
	if err := utils.ValidateUUIDStatic(id); err != nil {
		return nil, err
	}
	
	query := `
		SELECT id, title, author, publication_year, description, created_at, updated_at
		FROM books
		WHERE id = $1
	`

	book := &model.Book{}
	err := r.db.Get(book, query, id)
	if err != nil {
		if err.Error() == "sql: no rows in result set" {
			return nil, nil
		}
		return nil, err
	}

	return book, nil
}

// Update updates a book in the database
func (r *bookRepository) Update(book *model.Book) error {
	query := `
		UPDATE books
		SET title = :title, author = :author, publication_year = :publication_year, 
		    description = :description, updated_at = :updated_at
		WHERE id = :id
	`

	book.UpdatedAt = time.Now()

	_, err := r.db.NamedExec(query, book)
	return err
}

// Delete deletes a book from the database
func (r *bookRepository) Delete(id string) error {
	// Validate UUID format
	if err := utils.ValidateUUIDStatic(id); err != nil {
		return err
	}
	
	query := `DELETE FROM books WHERE id = $1`
	_, err := r.db.Exec(query, id)
	return err
}