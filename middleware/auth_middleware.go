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
func respondWithError(w http.ResponseWriter, code int, message string) {
	response, _ := json.Marshal(models.ErrorResponse{Error: message})
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	w.Write(response)
}
