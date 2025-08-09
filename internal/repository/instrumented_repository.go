package repository

import (
	"time"

	"github.com/nabil/go_book_api/internal/logger"
	"github.com/nabil/go_book_api/internal/metrics"
	"github.com/nabil/go_book_api/internal/model"
)

// InstrumentedUserRepository wraps UserRepository with logging and metrics
type InstrumentedUserRepository struct {
	repo    UserRepository
	logger  *logger.Logger
	metrics *metrics.Metrics
}

// NewInstrumentedUserRepository creates a new instrumented user repository
func NewInstrumentedUserRepository(repo UserRepository, logger *logger.Logger, metrics *metrics.Metrics) UserRepository {
	return &InstrumentedUserRepository{
		repo:    repo,
		logger:  logger,
		metrics: metrics,
	}
}

// Create wraps the original Create method with instrumentation
func (r *InstrumentedUserRepository) Create(user *model.User) error {
	start := time.Now()
	err := r.repo.Create(user)
	duration := time.Since(start)

	// Log query time
	r.logger.LogQueryTime("INSERT INTO users", duration, err)

	// Record metrics
	r.metrics.RecordDBQuery("insert", "users", duration, err)

	return err
}

// FindByEmail wraps the original FindByEmail method with instrumentation
func (r *InstrumentedUserRepository) FindByEmail(email string) (*model.User, error) {
	start := time.Now()
	user, err := r.repo.FindByEmail(email)
	duration := time.Since(start)

	// Log query time
	r.logger.LogQueryTime("SELECT FROM users WHERE email = $1", duration, err)

	// Record metrics
	r.metrics.RecordDBQuery("select", "users", duration, err)

	return user, err
}

// FindByID wraps the original FindByID method with logging and metrics
func (r *InstrumentedUserRepository) FindByID(id string) (*model.User, error) {
	start := time.Now()
	user, err := r.repo.FindByID(id)
	duration := time.Since(start)

	// Log query time
	r.logger.LogQueryTime("SELECT FROM users WHERE id = $1", duration, err)

	// Record metrics
	r.metrics.RecordDBQuery("select", "users", duration, err)

	return user, err
}

// InstrumentedBookRepository wraps BookRepository with logging and metrics
type InstrumentedBookRepository struct {
	repo    BookRepository
	logger  *logger.Logger
	metrics *metrics.Metrics
}

// NewInstrumentedBookRepository creates a new instrumented book repository
func NewInstrumentedBookRepository(repo BookRepository, logger *logger.Logger, metrics *metrics.Metrics) BookRepository {
	return &InstrumentedBookRepository{
		repo:    repo,
		logger:  logger,
		metrics: metrics,
	}
}

// Create wraps the original Create method with instrumentation
func (r *InstrumentedBookRepository) Create(book *model.Book) error {
	start := time.Now()
	err := r.repo.Create(book)
	duration := time.Since(start)

	// Log query time
	r.logger.LogQueryTime("INSERT INTO books", duration, err)

	// Record metrics
	r.metrics.RecordDBQuery("insert", "books", duration, err)

	return err
}

// FindAll wraps the original FindAll method with instrumentation
func (r *InstrumentedBookRepository) FindAll() ([]model.Book, error) {
	start := time.Now()
	books, err := r.repo.FindAll()
	duration := time.Since(start)

	// Log query time
	r.logger.LogQueryTime("SELECT FROM books", duration, err)

	// Record metrics
	r.metrics.RecordDBQuery("select", "books", duration, err)

	return books, err
}

// FindByID wraps the original FindByID method with logging and metrics
func (r *InstrumentedBookRepository) FindByID(id string) (*model.Book, error) {
	start := time.Now()
	book, err := r.repo.FindByID(id)
	duration := time.Since(start)

	// Log query time
	r.logger.LogQueryTime("SELECT FROM books WHERE id = $1", duration, err)

	// Record metrics
	r.metrics.RecordDBQuery("select", "books", duration, err)

	return book, err
}

// Update wraps the original Update method with instrumentation
func (r *InstrumentedBookRepository) Update(book *model.Book) error {
	start := time.Now()
	err := r.repo.Update(book)
	duration := time.Since(start)

	// Log query time
	r.logger.LogQueryTime("UPDATE books SET title = $1, author = $2 WHERE id = $3", duration, err)

	// Record metrics
	r.metrics.RecordDBQuery("update", "books", duration, err)

	return err
}

// Delete wraps the original Delete method with logging and metrics
func (r *InstrumentedBookRepository) Delete(id string) error {
	start := time.Now()
	err := r.repo.Delete(id)
	duration := time.Since(start)

	// Log query time
	r.logger.LogQueryTime("DELETE FROM books WHERE id = $1", duration, err)

	// Record metrics
	r.metrics.RecordDBQuery("delete", "books", duration, err)

	return err
}