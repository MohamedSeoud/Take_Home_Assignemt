// Package config handles application configuration and database connectivity.
// This file contains configuration settings and MongoDB connection logic.
package config

import (
	"context"
	"log"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// Config holds all application configuration settings.
// In production, these should be loaded from environment variables or a config file.
type Config struct {
	MongoURI   string // MongoDB connection URI
	DBName     string // Database name to use
	JWTSecret  string // Secret key for signing JWT tokens
	ServerPort string // Port number for the HTTP server
}

// NewConfig creates and returns a new Config instance with default values.
// Default configuration:
//   - MongoDB URI: mongodb://localhost:27017
//   - Database Name: usermanagement
//   - JWT Secret: your-secret-key-change-in-production (CHANGE THIS IN PRODUCTION!)
//   - Server Port: 8080
//
// For production use, modify this function to read from environment variables.
func NewConfig() *Config {
	return &Config{
		MongoURI:   "mongodb://localhost:27017",
		DBName:     "usermanagement",
		JWTSecret:  "your-secret-key-change-in-production",
		ServerPort: "8080",
	}
}

// ConnectDB establishes a connection to MongoDB and verifies it with a ping.
// Parameters:
//   - config: Application configuration containing MongoDB URI
//
// Returns:
//   - *mongo.Client: Connected MongoDB client
//   - error: Connection error if any
//
// The function uses a 10-second timeout for both connection and ping operations.
// It will log a success message if the connection is established.
func ConnectDB(config *Config) (*mongo.Client, error) {
	// Create a context with 10-second timeout
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Configure MongoDB client options
	clientOptions := options.Client().ApplyURI(config.MongoURI)

	// Attempt to connect to MongoDB
	client, err := mongo.Connect(ctx, clientOptions)
	if err != nil {
		return nil, err
	}

	// Verify the connection with a ping
	err = client.Ping(ctx, nil)
	if err != nil {
		return nil, err
	}

	log.Println("Connected to MongoDB!")
	return client, nil
}
