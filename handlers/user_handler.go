// Package handlers implements the HTTP request handlers (controllers) for the application.
// This file contains the UserHandler which handles all user-related HTTP endpoints.
// It receives HTTP requests, delegates to the service layer, and formats responses.
package handlers

import (
	"encoding/json"
	"net/http"
	"user-management-api/models"
	"user-management-api/service"

	"github.com/gorilla/mux"
)

// UserHandler handles HTTP requests for user operations.
type UserHandler struct {
	service service.UserService // Service layer for business logic
}

// NewUserHandler creates a new instance of UserHandler.
// Parameters:
//   - service: User service for business logic operations
//
// Returns:
//   - *UserHandler: Handler instance ready to handle HTTP requests
func NewUserHandler(service service.UserService) *UserHandler {
	return &UserHandler{
		service: service,
	}
}

// SignIn handles user authentication requests.
// Endpoint: POST /api/signin
// Request Body: {"email": "user@example.com", "password": "password123"}
// Response: {"token": "jwt-token", "user": {...}}
//
// Status Codes:
//   - 200 OK: Successfully authenticated
//   - 400 Bad Request: Invalid request payload
//   - 401 Unauthorized: Invalid credentials
func (h *UserHandler) SignIn(w http.ResponseWriter, r *http.Request) {
	var req models.SignInRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request payload")
		return
	}

	response, err := h.service.SignIn(r.Context(), req.Email, req.Password)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, err.Error())
		return
	}

	respondWithJSON(w, http.StatusOK, response)
}

// GetUser retrieves a specific user by ID.
// Endpoint: GET /api/users/{id}
// URL Parameter: id (MongoDB ObjectID)
// Response: {"id": "...", "email": "...", "name": "...", ...}
//
// Status Codes:
//   - 200 OK: User found and returned
//   - 404 Not Found: User not found or invalid ID
func (h *UserHandler) GetUser(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	user, err := h.service.GetUser(r.Context(), id)
	if err != nil {
		respondWithError(w, http.StatusNotFound, err.Error())
		return
	}

	respondWithJSON(w, http.StatusOK, user)
}

// UpdateUser updates an existing user's information.
// Endpoint: PUT /api/users/{id}
// URL Parameter: id (MongoDB ObjectID)
// Request Body: {"name": "New Name", "email": "new@example.com"} (both fields optional)
// Response: Updated user object
//
// Status Codes:
//   - 200 OK: User successfully updated
//   - 400 Bad Request: Invalid payload or no fields provided
//   - 404 Not Found: User not found
func (h *UserHandler) UpdateUser(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	var req models.UpdateUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request payload")
		return
	}

	user, err := h.service.UpdateUser(r.Context(), id, &req)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, err.Error())
		return
	}

	respondWithJSON(w, http.StatusOK, user)
}

// ListUsers retrieves all users with optional email search filtering.
// Endpoint: GET /api/users OR GET /api/users?email=search_term
// Query Parameter: email (optional, case-insensitive partial match)
// Response: Array of user objects
//
// Status Codes:
//   - 200 OK: Successfully retrieved users (empty array if none found)
//   - 500 Internal Server Error: Database error
func (h *UserHandler) ListUsers(w http.ResponseWriter, r *http.Request) {
	emailSearch := r.URL.Query().Get("email")

	users, err := h.service.ListUsers(r.Context(), emailSearch)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondWithJSON(w, http.StatusOK, users)
}

// CreateUser handles new user registration.
// Endpoint: POST /api/users
// Request Body: {"email": "user@example.com", "password": "password123", "name": "John Doe"}
// Response: Created user object
//
// Status Codes:
//   - 201 Created: User successfully created
//   - 400 Bad Request: Invalid payload or validation error
func (h *UserHandler) CreateUser(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Email    string `json:"email"`
		Password string `json:"password"`
		Name     string `json:"name"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request payload")
		return
	}

	user, err := h.service.CreateUser(r.Context(), req.Email, req.Password, req.Name)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, err.Error())
		return
	}

	respondWithJSON(w, http.StatusCreated, user)
}

// respondWithError is a helper function to send error responses.
// Formats the error message in a standardized ErrorResponse structure.
//
// Parameters:
//   - w: HTTP response writer
//   - code: HTTP status code
//   - message: Error message
func respondWithError(w http.ResponseWriter, code int, message string) {
	respondWithJSON(w, code, models.ErrorResponse{Error: message})
}

// respondWithJSON is a helper function to send JSON responses.
// Marshals the payload to JSON and sets appropriate headers.
//
// Parameters:
//   - w: HTTP response writer
//   - code: HTTP status code
//   - payload: Data to be marshaled to JSON
func respondWithJSON(w http.ResponseWriter, code int, payload interface{}) {
	response, _ := json.Marshal(payload)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	w.Write(response)
}
