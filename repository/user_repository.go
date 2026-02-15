// Package repository implements the data access layer for the application.
// This file contains the UserRepository interface and its MongoDB implementation.
// It handles all database operations for user entities.
package repository

import (
	"context"
	"time"
	"user-management-api/models"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

// UserRepository defines the interface for user data operations.
// This interface allows for easy testing and potential implementation swapping.
type UserRepository interface {
	Create(ctx context.Context, user *models.User) error
	FindByEmail(ctx context.Context, email string) (*models.User, error)
	FindByID(ctx context.Context, id string) (*models.User, error)
	Update(ctx context.Context, id string, user *models.User) error
	List(ctx context.Context, emailSearch string) ([]models.User, error)
}

// userRepository is the MongoDB implementation of UserRepository.
type userRepository struct {
	collection *mongo.Collection // MongoDB users collection
}

// NewUserRepository creates a new instance of UserRepository.
// Parameters:
//   - db: MongoDB database instance
//
// Returns:
//   - UserRepository: Repository instance connected to the "users" collection
func NewUserRepository(db *mongo.Database) UserRepository {
	return &userRepository{
		collection: db.Collection("users"),
	}
}

// Create inserts a new user into the database.
// Automatically sets CreatedAt and UpdatedAt timestamps.
// Updates the user object with the generated MongoDB ObjectID.
//
// Parameters:
//   - ctx: Context for request cancellation and timeout
//   - user: User object to create (ID will be populated)
//
// Returns:
//   - error: Database error if any
func (r *userRepository) Create(ctx context.Context, user *models.User) error {
	// Set timestamps
	user.CreatedAt = time.Now()
	user.UpdatedAt = time.Now()

	// Insert user into database
	result, err := r.collection.InsertOne(ctx, user)
	if err != nil {
		return err
	}

	// Update user with generated ID
	user.ID = result.InsertedID.(primitive.ObjectID)
	return nil
}

// FindByEmail retrieves a user by their email address.
// Email lookup is case-sensitive.
//
// Parameters:
//   - ctx: Context for request cancellation and timeout
//   - email: Email address to search for
//
// Returns:
//   - *models.User: Found user or nil
//   - error: mongo.ErrNoDocuments if not found, or database error
func (r *userRepository) FindByEmail(ctx context.Context, email string) (*models.User, error) {
	var user models.User
	err := r.collection.FindOne(ctx, bson.M{"email": email}).Decode(&user)
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// FindByID retrieves a user by their MongoDB ObjectID.
//
// Parameters:
//   - ctx: Context for request cancellation and timeout
//   - id: MongoDB ObjectID as hex string
//
// Returns:
//   - *models.User: Found user or nil
//   - error: Error if ID is invalid, user not found, or database error
func (r *userRepository) FindByID(ctx context.Context, id string) (*models.User, error) {
	// Convert hex string to ObjectID
	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil, err
	}

	// Find user by ID
	var user models.User
	err = r.collection.FindOne(ctx, bson.M{"_id": objectID}).Decode(&user)
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// Update modifies an existing user's information.
// Only updates name and email fields. Automatically updates UpdatedAt timestamp.
// Does not modify password or other fields.
//
// Parameters:
//   - ctx: Context for request cancellation and timeout
//   - id: MongoDB ObjectID as hex string
//   - user: User object containing updated fields
//
// Returns:
//   - error: Error if ID is invalid, user not found, or database error
func (r *userRepository) Update(ctx context.Context, id string, user *models.User) error {
	// Convert hex string to ObjectID
	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return err
	}

	// Update timestamp
	user.UpdatedAt = time.Now()

	// Prepare update document (only update specific fields)
	update := bson.M{
		"$set": bson.M{
			"name":       user.Name,
			"email":      user.Email,
			"updated_at": user.UpdatedAt,
		},
	}

	// Execute update
	_, err = r.collection.UpdateOne(ctx, bson.M{"_id": objectID}, update)
	return err
}

// List retrieves all users, with optional email filtering.
// The email search is case-insensitive and performs partial matching.
//
// Parameters:
//   - ctx: Context for request cancellation and timeout
//   - emailSearch: Optional email filter (empty string for no filter)
//
// Returns:
//   - []models.User: List of users (empty slice if none found)
//   - error: Database error if any
//
// Example:
//   - emailSearch = "" → returns all users
//   - emailSearch = "john" → returns users with "john" in email (case-insensitive)
func (r *userRepository) List(ctx context.Context, emailSearch string) ([]models.User, error) {
	filter := bson.M{}

	// Add email filter if provided (case-insensitive regex search)
	if emailSearch != "" {
		filter["email"] = bson.M{"$regex": emailSearch, "$options": "i"}
	}

	// Execute query
	cursor, err := r.collection.Find(ctx, filter)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	// Decode all results
	var users []models.User
	if err = cursor.All(ctx, &users); err != nil {
		return nil, err
	}

	return users, nil
}
