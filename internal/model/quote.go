package model

// Quote represents a quote from the third-party API
type Quote struct {
	ID        string   `json:"_id"`
	Content   string   `json:"content"`
	Author    string   `json:"author"`
	Tags      []string `json:"tags"`
	Length    int      `json:"length"`
	DateAdded string   `json:"dateAdded"`
}