package utils

import (
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"fmt"
	"io/ioutil"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// JWTClaims represents the structure of JWT claims
type JWTClaims struct {
	UserID string `json:"user_id"`
	Email  string `json:"email"`
	jwt.RegisteredClaims
}

// JWTHelper provides JWT token utilities using RSA keys
type JWTHelper struct {
	privateKey    *rsa.PrivateKey
	publicKey     *rsa.PublicKey
	jwtExpiration int // in hours
}

// NewJWTHelper creates a new JWT helper with RSA keys
func NewJWTHelper(privateKeyPath, publicKeyPath string, jwtExpiration int) (*JWTHelper, error) {
	privateKey, err := loadPrivateKey(privateKeyPath)
	if err != nil {
		return nil, fmt.Errorf("failed to load private key: %w", err)
	}

	publicKey, err := loadPublicKey(publicKeyPath)
	if err != nil {
		return nil, fmt.Errorf("failed to load public key: %w", err)
	}

	return &JWTHelper{
		privateKey:    privateKey,
		publicKey:     publicKey,
		jwtExpiration: jwtExpiration,
	}, nil
}

// loadPrivateKey loads RSA private key from PEM file
func loadPrivateKey(keyPath string) (*rsa.PrivateKey, error) {
	keyData, err := ioutil.ReadFile(keyPath)
	if err != nil {
		return nil, err
	}

	block, _ := pem.Decode(keyData)
	if block == nil {
		return nil, errors.New("failed to parse PEM block containing the key")
	}

	// Try PKCS1 format first
	privateKey, err := x509.ParsePKCS1PrivateKey(block.Bytes)
	if err == nil {
		return privateKey, nil
	}

	// If PKCS1 fails, try PKCS8 format
	parsedKey, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		return nil, err
	}

	// Ensure it's an RSA private key
	rsaPrivateKey, ok := parsedKey.(*rsa.PrivateKey)
	if !ok {
		return nil, errors.New("not an RSA private key")
	}

	return rsaPrivateKey, nil
}

// loadPublicKey loads RSA public key from PEM file
func loadPublicKey(keyPath string) (*rsa.PublicKey, error) {
	keyData, err := ioutil.ReadFile(keyPath)
	if err != nil {
		return nil, err
	}

	block, _ := pem.Decode(keyData)
	if block == nil {
		return nil, errors.New("failed to parse PEM block containing the key")
	}

	pubKey, err := x509.ParsePKIXPublicKey(block.Bytes)
	if err != nil {
		return nil, err
	}

	rsaPublicKey, ok := pubKey.(*rsa.PublicKey)
	if !ok {
		return nil, errors.New("not an RSA public key")
	}

	return rsaPublicKey, nil
}

// GenerateJWT generates a JWT token with user claims using RSA256
func (j *JWTHelper) GenerateJWT(userID string, email string) (string, error) {
	// Create claims with user ID and expiration time
	claims := &JWTClaims{
		UserID: userID,
		Email:  email,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour * time.Duration(j.jwtExpiration))),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	// Create token with claims using RSA256
	token := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)

	// Generate encoded token using private key
	tokenString, err := token.SignedString(j.privateKey)
	if err != nil {
		return "", err
	}

	return tokenString, nil
}

// ValidateJWT validates a JWT token and returns the claims using RSA256
func (j *JWTHelper) ValidateJWT(tokenString string) (*JWTClaims, error) {
	claims := &JWTClaims{}
	token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
		// Validate the signing method
		if _, ok := token.Method.(*jwt.SigningMethodRSA); !ok {
			return nil, errors.New("unexpected signing method")
		}

		// Return the public key for validation
		return j.publicKey, nil
	})

	if err != nil {
		return nil, err
	}

	// Check if the token is valid
	if !token.Valid {
		return nil, errors.New("invalid token")
	}

	return claims, nil
}

// ExtractUserIDFromClaims extracts user ID from JWT claims
func (j *JWTHelper) ExtractUserIDFromClaims(claims *JWTClaims) (string, error) {
	if claims.UserID == "" {
		return "", errors.New("invalid user ID in token")
	}
	return claims.UserID, nil
}

// GenerateJWTStatic generates a JWT token with user claims using RSA256 (static function)
func GenerateJWTStatic(userID, email, privateKeyPath string, jwtExpiration int) (string, error) {
	// Load private key
	privateKey, err := loadPrivateKey(privateKeyPath)
	if err != nil {
		return "", fmt.Errorf("failed to load private key: %w", err)
	}

	// Create claims with user ID and expiration time
	claims := &JWTClaims{
		UserID: userID,
		Email:  email,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour * time.Duration(jwtExpiration))),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	// Create token with claims using RSA256
	token := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)

	// Generate encoded token using private key
	tokenString, err := token.SignedString(privateKey)
	if err != nil {
		return "", err
	}

	return tokenString, nil
}

// ValidateJWTStatic validates a JWT token and returns the claims using RSA256 (static function)
func ValidateJWTStatic(tokenString, publicKeyPath string) (*JWTClaims, error) {
	// Load public key
	publicKey, err := loadPublicKey(publicKeyPath)
	if err != nil {
		return nil, fmt.Errorf("failed to load public key: %w", err)
	}

	claims := &JWTClaims{}
	token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
		// Validate the signing method
		if _, ok := token.Method.(*jwt.SigningMethodRSA); !ok {
			return nil, errors.New("unexpected signing method")
		}

		// Return the public key for validation
		return publicKey, nil
	})

	if err != nil {
		return nil, err
	}

	// Check if the token is valid
	if !token.Valid {
		return nil, errors.New("invalid token")
	}

	return claims, nil
}

// ExtractUserIDFromClaimsStatic extracts user ID from JWT claims (static function)
func ExtractUserIDFromClaimsStatic(claims *JWTClaims) (string, error) {
	if claims.UserID == "" {
		return "", errors.New("invalid user ID in token")
	}
	return claims.UserID, nil
}