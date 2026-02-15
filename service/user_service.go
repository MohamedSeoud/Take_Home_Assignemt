// Package service implements the business logic layer of the application.
// This file contains the UserService interface and implementation.
// It handles user operations including authentication, CRUD operations, and validation.
package service

import (
	"context"
	"errors"
	"user-management-api/models"
	"user-management-api/repository"
	"user-management-api/utils"

	"go.mongodb.org/mongo-driver/mongo"
)

// UserService defines the interface for user business logic operations.
// This interface allows for easy testing and potential implementation swapping.
type UserService interface {
	SignIn(ctx context.Context, email, password string) (*models.SignInResponse, error)
	GetUser(ctx context.Context, id string) (*models.User, error)
	UpdateUser(ctx context.Context, id string, req *models.UpdateUserRequest) (*models.User, error)
	ListUsers(ctx context.Context, emailSearch string) ([]models.User, error)
	CreateUser(ctx context.Context, email, password, name string) (*models.User, error)
}

// userService implements the UserService interface.
type userService struct {
	repo      repository.UserRepository // Repository for data access
	jwtSecret string                    // Secret key for JWT token generation
}

// NewUserService creates a new instance of UserService.
// Parameters:
//   - repo: User repository for data access
//   - jwtSecret: Secret key for signing JWT tokens
//
// Returns:
//   - UserService: Service instance ready for use
func NewUserService(repo repository.UserRepository, jwtSecret string) UserService {
	return &userService{
		repo:      repo,
		jwtSecret: jwtSecret,
	}
}

// SignIn authenticates a user and returns a JWT token.
// Validates credentials against hashed password in database.
// Returns "invalid credentials" for both incorrect password and non-existent users
// to prevent user enumeration attacks.
//
// Parameters:
//   - ctx: Context for request cancellation and timeout
//   - email: User's email address
//   - password: Plain text password
//
// Returns:
//   - *models.SignInResponse: Response containing JWT token and user info
//   - error: Validation error or authentication failure
func (s *userService) SignIn(ctx context.Context, email, password string) (*models.SignInResponse, error) {
	// Validate input
	if email == "" || password == "" {
		return nil, errors.New("email and password are required")
	}

	// Find user by email
	user, err := s.repo.FindByEmail(ctx, email)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, errors.New("invalid credentials")
		}
		return nil, err
	}

	// Verify password
	if !utils.CheckPassword(password, user.Password) {
		return nil, errors.New("invalid credentials")
	}

	// Generate JWT token
	token, err := utils.GenerateToken(user.ID.Hex(), user.Email, s.jwtSecret)
	if err != nil {
		return nil, err
	}

	return &models.SignInResponse{
		Token: token,
		User:  *user,
	}, nil
}

// GetUser retrieves a user by their ID.
//
// Parameters:
//   - ctx: Context for request cancellation and timeout
//   - id: User's MongoDB ObjectID as hex string
//
// Returns:
//   - *models.User: User object if found
//   - error: Validation error, not found error, or database error
func (s *userService) GetUser(ctx context.Context, id string) (*models.User, error) {
	// Validate input
	if id == "" {
		return nil, errors.New("user ID is required")
	}

	// Retrieve user from repository
	user, err := s.repo.FindByID(ctx, id)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, errors.New("user not found")
		}
		return nil, err
	}

	return user, nil
}

// UpdateUser updates a user's information (name and/or email).
// At least one field must be provided for update.
// Only updates fields that are non-empty in the request.
//
// Parameters:
//   - ctx: Context for request cancellation and timeout
//   - id: User's MongoDB ObjectID as hex string
//   - req: Update request containing new values for name and/or email
//
// Returns:
//   - *models.User: Updated user object
//   - error: Validation error, not found error, or database error
func (s *userService) UpdateUser(ctx context.Context, id string, req *models.UpdateUserRequest) (*models.User, error) {
	// Validate user ID
	if id == "" {
		return nil, errors.New("user ID is required")
	}

	// Validate at least one field is provided
	if req.Name == "" && req.Email == "" {
		return nil, errors.New("at least one field (name or email) must be provided")
	}

	// Retrieve existing user
	user, err := s.repo.FindByID(ctx, id)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, errors.New("user not found")
		}
		return nil, err
	}

	// Update fields if provided
	if req.Name != "" {
		user.Name = req.Name
	}
	if req.Email != "" {
		user.Email = req.Email
	}

	// Save updated user
	err = s.repo.Update(ctx, id, user)
	if err != nil {
		return nil, err
	}

	return user, nil
}

// ListUsers retrieves all users with optional email filtering.
// The email search is case-insensitive and performs partial matching.
// Returns an empty slice if no users are found (never returns nil).
//
// Parameters:
//   - ctx: Context for request cancellation and timeout
//   - emailSearch: Optional email filter (empty string for no filter)
//
// Returns:
//   - []models.User: List of users (empty slice if none found)
//   - error: Database error if any
func (s *userService) ListUsers(ctx context.Context, emailSearch string) ([]models.User, error) {
	users, err := s.repo.List(ctx, emailSearch)
	if err != nil {
		return nil, err
	}

	// Ensure we return an empty slice instead of nil
	if users == nil {
		users = []models.User{}
	}

	return users, nil
}

// CreateUser creates a new user account.
// Hashes the password using bcrypt before storing.
// All fields are required.
//
// Parameters:
//   - ctx: Context for request cancellation and timeout
//   - email: User's email address
//   - password: Plain text password (will be hashed)
//   - name: User's full name
//
// Returns:
//   - *models.User: Created user object with generated ID
//   - error: Validation error, hashing error, or database error
func (s *userService) CreateUser(ctx context.Context, email, password, name string) (*models.User, error) {
	// Validate all required fields
	if email == "" || password == "" || name == "" {
		return nil, errors.New("email, password, and name are required")
	}

	// Hash password
	hashedPassword, err := utils.HashPassword(password)
	if err != nil {
		return nil, err
	}

	// Create user object
	user := &models.User{
		Email:    email,
		Password: hashedPassword,
		Name:     name,
	}

	// Save to database
	err = s.repo.Create(ctx, user)
	if err != nil {
		return nil, err
	}

	return user, nil
}
