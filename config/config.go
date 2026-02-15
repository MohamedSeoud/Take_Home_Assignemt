package config

import (
	"context"
	"log"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type Config struct {
	MongoURI   string // MongoDB connection URI
	DBName     string // Database name to use
	JWTSecret  string // Secret key for signing JWT tokens
	ServerPort string // Port number for the HTTP server
}

func NewConfig() *Config {
	return &Config{
		MongoURI:   "mongodb://localhost:27017",
		DBName:     "usermanagement",
		JWTSecret:  "your-secret-key-change-in-production",
		ServerPort: "8080",
	}
}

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
