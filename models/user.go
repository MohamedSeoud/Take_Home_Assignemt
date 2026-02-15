// Package models defines the data structures used throughout the application.
// This file contains all model definitions including User entity and DTOs (Data Transfer Objects).
package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// User represents a user entity in the system.
// This struct is used for both database operations (via bson tags) and JSON serialization (via json tags).
type User struct {
	ID        primitive.ObjectID `json:"id" bson:"_id,omitempty"`         // MongoDB ObjectID
	Email     string             `json:"email" bson:"email"`              // User's email address (unique)
	Password  string             `json:"-" bson:"password"`               // Hashed password (excluded from JSON with "-")
	Name      string             `json:"name" bson:"name"`                // User's full name
	CreatedAt time.Time          `json:"created_at" bson:"created_at"`    // Timestamp when user was created
	UpdatedAt time.Time          `json:"updated_at" bson:"updated_at"`    // Timestamp of last update
}

// SignInRequest represents the request body for user authentication.
// Used in POST /api/signin endpoint.
type SignInRequest struct {
	Email    string `json:"email"`    // User's email address
	Password string `json:"password"` // User's password (plain text, will be compared with hashed password)
}

// SignInResponse represents the successful sign-in response.
// Contains the JWT token and user information.
type SignInResponse struct {
	Token string `json:"token"` // JWT token valid for 24 hours
	User  User   `json:"user"`  // User object (password excluded via json:"-" tag)
}

// UpdateUserRequest represents the request body for updating user information.
// Used in PUT /api/users/{id} endpoint.
// At least one field must be provided.
type UpdateUserRequest struct {
	Name  string `json:"name"`  // New name (optional)
	Email string `json:"email"` // New email (optional)
}

// ErrorResponse represents a standardized error response format.
// Used across all endpoints to maintain consistent error messaging.
type ErrorResponse struct {
	Error string `json:"error"` // Human-readable error message
}
