package config

import (
	"fmt"

	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq" // PostgreSQL driver
)

// InitDatabase initializes the database connection
func InitDatabase(config *Config) (*sqlx.DB, error) {
	// Open database connection
	db, err := sqlx.Connect("postgres", config.GetDBConnectionString())
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	// Check if connection is alive
	err = db.Ping()
	if err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	// Create tables if they don't exist
	err = createTables(db)
	if err != nil {
		return nil, fmt.Errorf("failed to create tables: %w", err)
	}

	return db, nil
}

// createTables creates the necessary tables in the database
func createTables(db *sqlx.DB) error {
	// Create users table
	usersTable := `
	CREATE TABLE IF NOT EXISTS users (
		id SERIAL PRIMARY KEY,
		username VARCHAR(50) NOT NULL,
		email VARCHAR(100) NOT NULL UNIQUE,
		password VARCHAR(100) NOT NULL,
		created_at TIMESTAMP NOT NULL,
		updated_at TIMESTAMP NOT NULL
	);
	`

	// Create books table
	booksTable := `
	CREATE TABLE IF NOT EXISTS books (
		id SERIAL PRIMARY KEY,
		judul VARCHAR(255) NOT NULL,
		penulis VARCHAR(255) NOT NULL,
		tahun_terbit INTEGER NOT NULL,
		deskripsi TEXT,
		created_at TIMESTAMP NOT NULL,
		updated_at TIMESTAMP NOT NULL
	);
	`

	// Execute create tables queries
	_, err := db.Exec(usersTable)
	if err != nil {
		return fmt.Errorf("failed to create users table: %w", err)
	}

	_, err = db.Exec(booksTable)
	if err != nil {
		return fmt.Errorf("failed to create books table: %w", err)
	}

	return nil
}