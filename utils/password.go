// Package utils provides utility functions used across the application.
// This file contains password hashing and verification utilities using bcrypt.
package utils

import "golang.org/x/crypto/bcrypt"

// HashPassword generates a bcrypt hash of the given password.
// Uses bcrypt.DefaultCost (currently 10) for the hashing rounds.
//
// Parameters:
//   - password: Plain text password to hash
//
// Returns:
//   - string: Bcrypt hashed password
//   - error: Error if hashing fails
//
// Example:
//
//	hash, err := HashPassword("myPassword123")
//	if err != nil {
//	    log.Fatal(err)
//	}
func HashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(bytes), err
}

// CheckPassword compares a plain text password with a bcrypt hash.
// Returns true if the password matches the hash, false otherwise.
//
// Parameters:
//   - password: Plain text password to check
//   - hash: Bcrypt hash to compare against
//
// Returns:
//   - bool: true if password matches, false otherwise
//
// Example:
//
//	isValid := CheckPassword("myPassword123", storedHash)
//	if !isValid {
//	    return errors.New("invalid password")
//	}
func CheckPassword(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}
