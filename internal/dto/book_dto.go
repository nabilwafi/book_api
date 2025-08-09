package dto

import "time"

// BookRequest represents the request body for creating or updating a book
type BookRequest struct {
	Title           string `json:"title" binding:"required,min=1,max=255"`
	Author          string `json:"author" binding:"required,min=1,max=255"`
	PublicationYear int    `json:"publication_year" binding:"required,min=1000,max=9999"`
	Description     string `json:"description" binding:"max=1000"`
}

// BookResponse represents the response body for book data
type BookResponse struct {
	ID              string    `json:"id"`
	Title           string    `json:"title"`
	Author          string    `json:"author"`
	PublicationYear int       `json:"publication_year"`
	Description     string    `json:"description"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

// BooksResponse represents the response body for a list of books
type BooksResponse struct {
	Books []BookResponse `json:"books"`
	Count int            `json:"count"`
}