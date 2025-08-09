package repository

import (
	"errors"
	"sync"
	"time"

	"github.com/nabil/go_book_api/internal/model"
	"github.com/nabil/go_book_api/pkg/utils"
)

// In-memory implementations for testing

// memoryUserRepository implements UserRepository interface with in-memory storage
type memoryUserRepository struct {
	mu    sync.RWMutex
	users map[string]*model.User
	emails map[string]*model.User
}

// NewMemoryUserRepository creates a new in-memory user repository
func NewMemoryUserRepository() UserRepository {
	return &memoryUserRepository{
		users:  make(map[string]*model.User),
		emails: make(map[string]*model.User),
	}
}

func (r *memoryUserRepository) Create(user *model.User) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	// Check if email already exists
	if _, exists := r.emails[user.Email]; exists {
		return errors.New("user with this email already exists")
	}

	// Generate UUID for new user
	user.ID = utils.GenerateUUIDStatic()
	now := time.Now()
	user.CreatedAt = now
	user.UpdatedAt = now

	// Store user
	r.users[user.ID] = user
	r.emails[user.Email] = user

	return nil
}

func (r *memoryUserRepository) FindByEmail(email string) (*model.User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	user, exists := r.emails[email]
	if !exists {
		return nil, nil
	}

	return user, nil
}

func (r *memoryUserRepository) FindByID(id string) (*model.User, error) {
	// Validate UUID format
	if err := utils.ValidateUUIDStatic(id); err != nil {
		return nil, err
	}

	r.mu.RLock()
	defer r.mu.RUnlock()

	user, exists := r.users[id]
	if !exists {
		return nil, nil
	}

	return user, nil
}

// memoryBookRepository implements BookRepository interface with in-memory storage
type memoryBookRepository struct {
	mu    sync.RWMutex
	books map[string]*model.Book
}

// NewMemoryBookRepository creates a new in-memory book repository
func NewMemoryBookRepository() BookRepository {
	return &memoryBookRepository{
		books: make(map[string]*model.Book),
	}
}

func (r *memoryBookRepository) Create(book *model.Book) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	// Generate UUID for new book
	book.ID = utils.GenerateUUIDStatic()
	now := time.Now()
	book.CreatedAt = now
	book.UpdatedAt = now

	// Store book
	r.books[book.ID] = book

	return nil
}

func (r *memoryBookRepository) FindAll() ([]model.Book, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	books := make([]model.Book, 0, len(r.books))
	for _, book := range r.books {
		books = append(books, *book)
	}

	return books, nil
}

func (r *memoryBookRepository) FindByID(id string) (*model.Book, error) {
	// Validate UUID format
	if err := utils.ValidateUUIDStatic(id); err != nil {
		return nil, err
	}

	r.mu.RLock()
	defer r.mu.RUnlock()

	book, exists := r.books[id]
	if !exists {
		return nil, nil
	}

	return book, nil
}

func (r *memoryBookRepository) Update(book *model.Book) error {
	// Validate UUID format
	if err := utils.ValidateUUIDStatic(book.ID); err != nil {
		return err
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	// Check if book exists
	if _, exists := r.books[book.ID]; !exists {
		return errors.New("book not found")
	}

	// Update timestamp
	book.UpdatedAt = time.Now()

	// Store updated book
	r.books[book.ID] = book

	return nil
}

func (r *memoryBookRepository) Delete(id string) error {
	// Validate UUID format
	if err := utils.ValidateUUIDStatic(id); err != nil {
		return err
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	// Check if book exists
	if _, exists := r.books[id]; !exists {
		return errors.New("book not found")
	}

	// Delete book
	delete(r.books, id)

	return nil
}