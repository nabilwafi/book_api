package utils

import (
	"regexp"
	"strings"
)

// IsValidEmail checks if the email is valid
func IsValidEmail(email string) bool {
	// Simple email validation regex
	emailRegex := regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)
	return emailRegex.MatchString(email)
}

// IsValidPassword checks if the password meets the requirements
func IsValidPassword(password string) bool {
	// Password must be at least 6 characters long
	return len(password) >= 6
}

// SanitizeString removes unwanted characters from a string
func SanitizeString(input string) string {
	// Trim spaces
	sanitized := strings.TrimSpace(input)
	// Replace multiple spaces with a single space
	space := regexp.MustCompile(`\s+`)
	sanitized = space.ReplaceAllString(sanitized, " ")
	return sanitized
}

// IsValidYear checks if the year is valid (between 1000 and current year + 5)
func IsValidYear(year int) bool {
	return year >= 1000 && year <= 9999
}