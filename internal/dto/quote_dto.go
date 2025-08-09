package dto

// QuoteResponse represents the response from the third-party API
type QuoteResponse struct {
	Quote  QuoteData `json:"quote"`
	Cached bool      `json:"cached"` // Indicates if the response was served from cache
}

// QuoteData represents the quote data in the response
type QuoteData struct {
	ID        string   `json:"_id"`
	Content   string   `json:"content"`
	Author    string   `json:"author"`
	Tags      []string `json:"tags"`
	Length    int      `json:"length"`
	DateAdded string   `json:"dateAdded"`
}