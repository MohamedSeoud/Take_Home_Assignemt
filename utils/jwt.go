// Package utils provides utility functions used across the application.
// This file contains JWT token generation and validation utilities.
package utils

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// Claims represents the custom claims structure for JWT tokens.
// Embeds jwt.RegisteredClaims for standard claims (exp, iat, etc.)
type Claims struct {
	UserID string `json:"user_id"` // User's MongoDB ObjectID
	Email  string `json:"email"`   // User's email address
	jwt.RegisteredClaims           // Standard JWT claims (exp, iat, etc.)
}

// GenerateToken creates a new JWT token for the given user.
// The token is valid for 24 hours from the time of creation.
// Uses HS256 (HMAC with SHA-256) signing method.
//
// Parameters:
//   - userID: User's MongoDB ObjectID as string
//   - email: User's email address
//   - secret: Secret key used to sign the token
//
// Returns:
//   - string: Signed JWT token
//   - error: Error if token generation fails
//
// Example:
//
//	token, err := GenerateToken("507f1f77bcf86cd799439011", "user@example.com", "secret-key")
//	if err != nil {
//	    log.Fatal(err)
//	}
func GenerateToken(userID, email, secret string) (string, error) {
	// Create claims with user information and expiration
	claims := &Claims{
		UserID: userID,
		Email:  email,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)), // Token expires in 24 hours
			IssuedAt:  jwt.NewNumericDate(time.Now()),                     // Current timestamp
		},
	}

	// Create token with claims and sign it
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(secret))
}

// ValidateToken verifies a JWT token and extracts its claims.
// Checks both the signature and expiration time.
//
// Parameters:
//   - tokenString: JWT token string to validate
//   - secret: Secret key used to verify the token signature
//
// Returns:
//   - *Claims: Extracted claims if token is valid
//   - error: Error if token is invalid, expired, or malformed
//
// Example:
//
//	claims, err := ValidateToken(tokenString, "secret-key")
//	if err != nil {
//	    return errors.New("unauthorized")
//	}
//	userID := claims.UserID
func ValidateToken(tokenString, secret string) (*Claims, error) {
	claims := &Claims{}

	// Parse and validate the token
	token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
		return []byte(secret), nil
	})

	if err != nil {
		return nil, err
	}

	// Verify token validity
	if !token.Valid {
		return nil, errors.New("invalid token")
	}

	return claims, nil
}
