package utils

import (
	"golang.org/x/crypto/bcrypt"
)

// BcryptHelper provides password hashing utilities
type BcryptHelper struct {
	cost int
}

// NewBcryptHelper creates a new bcrypt helper with custom cost
func NewBcryptHelper(cost int) *BcryptHelper {
	if cost < bcrypt.MinCost || cost > bcrypt.MaxCost {
		cost = bcrypt.DefaultCost
	}
	return &BcryptHelper{
		cost: cost,
	}
}

// NewDefaultBcryptHelper creates a new bcrypt helper with default cost
func NewDefaultBcryptHelper() *BcryptHelper {
	return &BcryptHelper{
		cost: bcrypt.DefaultCost,
	}
}

// HashPassword hashes a password using bcrypt
func (b *BcryptHelper) HashPassword(password string) (string, error) {
	hashedBytes, err := bcrypt.GenerateFromPassword([]byte(password), b.cost)
	if err != nil {
		return "", err
	}
	return string(hashedBytes), nil
}

// ComparePassword compares a password with its hash
func (b *BcryptHelper) ComparePassword(hashedPassword, password string) error {
	return bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(password))
}

// GetCost returns the current cost setting
func (b *BcryptHelper) GetCost() int {
	return b.cost
}

// SetCost updates the cost setting
func (b *BcryptHelper) SetCost(cost int) {
	if cost >= bcrypt.MinCost && cost <= bcrypt.MaxCost {
		b.cost = cost
	}
}

// Static helper functions for convenience

// HashPasswordStatic hashes a password using bcrypt with default cost (static function)
func HashPasswordStatic(password string) (string, error) {
	hashedBytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hashedBytes), nil
}

// HashPasswordWithCostStatic hashes a password using bcrypt with custom cost (static function)
func HashPasswordWithCostStatic(password string, cost int) (string, error) {
	if cost < bcrypt.MinCost || cost > bcrypt.MaxCost {
		cost = bcrypt.DefaultCost
	}
	hashedBytes, err := bcrypt.GenerateFromPassword([]byte(password), cost)
	if err != nil {
		return "", err
	}
	return string(hashedBytes), nil
}

// ComparePasswordStatic compares a password with its hash (static function)
func ComparePasswordStatic(hashedPassword, password string) error {
	return bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(password))
}

// GetHashCost returns the cost used to generate the hash
func GetHashCost(hashedPassword string) (int, error) {
	return bcrypt.Cost([]byte(hashedPassword))
}