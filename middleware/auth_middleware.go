// Package middleware implements HTTP middleware functions for the application.
// This file contains authentication middleware for protecting endpoints with JWT validation.
package middleware

import (
	"encoding/json"
	"net/http"
	"strings"
	"user-management-api/models"
	"user-management-api/utils"
)

// AuthMiddleware is a middleware factory that creates JWT authentication middleware.
// It validates the JWT token in the Authorization header and blocks unauthorized requests.
//
// Expected header format: "Authorization: Bearer <jwt-token>"
//
// Parameters:
//   - jwtSecret: Secret key used to validate JWT tokens
//
// Returns:
//   - func(http.Handler) http.Handler: Middleware function that can be used with routers
//
// The middleware performs the following checks:
//  1. Verifies that Authorization header is present
//  2. Validates the header format (must be "Bearer <token>")
//  3. Validates the JWT token signature and expiration
//  4. If all checks pass, forwards request to the next handler
//  5. If any check fails, returns 401 Unauthorized
//
// Example usage:
//
//	protected := router.PathPrefix("/api").Subrouter()
//	protected.Use(middleware.AuthMiddleware("your-secret-key"))
func AuthMiddleware(jwtSecret string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Check if Authorization header is present
			authHeader := r.Header.Get("Authorization")
			if authHeader == "" {
				respondWithError(w, http.StatusUnauthorized, "Authorization header required")
				return
			}

			// Validate header format: "Bearer <token>"
			parts := strings.Split(authHeader, " ")
			if len(parts) != 2 || parts[0] != "Bearer" {
				respondWithError(w, http.StatusUnauthorized, "Invalid authorization header format")
				return
			}

			// Extract and validate the JWT token
			token := parts[1]
			_, err := utils.ValidateToken(token, jwtSecret)
			if err != nil {
				respondWithError(w, http.StatusUnauthorized, "Invalid or expired token")
				return
			}

			// Token is valid, proceed to next handler
			next.ServeHTTP(w, r)
		})
	}
}

// respondWithError is a helper function to send error responses.
// Formats the error message in a standardized ErrorResponse structure.
//
// Parameters:
//   - w: HTTP response writer
//   - code: HTTP status code
//   - message: Error message
func respondWithError(w http.ResponseWriter, code int, message string) {
	response, _ := json.Marshal(models.ErrorResponse{Error: message})
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	w.Write(response)
}
