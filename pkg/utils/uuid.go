package utils

import (
	"errors"
	"regexp"

	"github.com/google/uuid"
)

// UUIDHelper provides UUID utilities
type UUIDHelper struct{}

// NewUUIDHelper creates a new UUID helper
func NewUUIDHelper() *UUIDHelper {
	return &UUIDHelper{}
}

// GenerateUUID generates a new UUID v4
func (u *UUIDHelper) GenerateUUID() string {
	return uuid.New().String()
}

// ValidateUUID validates if a string is a valid UUID
func (u *UUIDHelper) ValidateUUID(id string) error {
	_, err := uuid.Parse(id)
	if err != nil {
		return errors.New("invalid UUID format")
	}
	return nil
}

// IsValidUUID checks if a string is a valid UUID (returns boolean)
func (u *UUIDHelper) IsValidUUID(id string) bool {
	_, err := uuid.Parse(id)
	return err == nil
}

// ParseUUID parses a string to UUID
func (u *UUIDHelper) ParseUUID(id string) (uuid.UUID, error) {
	return uuid.Parse(id)
}

// Static helper functions for convenience

// GenerateUUIDStatic generates a new UUID v4 (static function)
func GenerateUUIDStatic() string {
	return uuid.New().String()
}

// ValidateUUIDStatic validates if a string is a valid UUID (static function)
func ValidateUUIDStatic(id string) error {
	_, err := uuid.Parse(id)
	if err != nil {
		return errors.New("invalid UUID format")
	}
	return nil
}

// IsValidUUIDStatic checks if a string is a valid UUID (static function)
func IsValidUUIDStatic(id string) bool {
	_, err := uuid.Parse(id)
	return err == nil
}

// IsValidUUIDRegex validates UUID using regex (alternative method)
func IsValidUUIDRegex(id string) bool {
	uuidRegex := regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)
	return uuidRegex.MatchString(id)
}

// NilUUID returns the nil UUID (00000000-0000-0000-0000-000000000000)
func NilUUID() string {
	return uuid.Nil.String()
}

// IsNilUUID checks if the UUID is nil
func IsNilUUID(id string) bool {
	return id == uuid.Nil.String()
}