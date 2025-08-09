package utils

import (
	"encoding/json"
	"io"
	"net/http"
	"time"
)

// HTTPClient is an interface for HTTP client
type HTTPClient interface {
	Do(req *http.Request) (*http.Response, error)
}

// DefaultHTTPClient is the default HTTP client
var DefaultHTTPClient = &http.Client{
	Timeout: 10 * time.Second,
}

// FetchJSON fetches JSON data from a URL
func FetchJSON(client HTTPClient, url string, target interface{}) error {
	// Create request
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return err
	}

	// Set headers
	req.Header.Set("Accept", "application/json")

	// Send request
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	// Read response body
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	// Parse JSON response
	return json.Unmarshal(body, target)
}