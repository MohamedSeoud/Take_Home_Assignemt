// Package main is the entry point for the User Management API application.
// This file initializes the application, sets up dependencies, configures routes,
// and starts the HTTP server.
//
// Architecture:
// The application follows a layered architecture pattern:
//   - Handlers: HTTP request/response handling
//   - Service: Business logic and validation
//   - Repository: Data access and database operations
//   - Models: Data structures and DTOs
//   - Utils: Utility functions (JWT, password hashing)
//   - Middleware: HTTP middleware (authentication)
//   - Config: Application configuration and database connection
//
// The server runs on port 8080 by default and connects to MongoDB at localhost:27017.
package main

import (
	"context"
	"log"
	"net/http"
	"user-management-api/config"
	"user-management-api/handlers"
	"user-management-api/middleware"
	"user-management-api/repository"
	"user-management-api/service"

	"github.com/gorilla/mux"
)

// main is the application entry point.
// It performs the following initialization steps:
//  1. Loads application configuration
//  2. Establishes MongoDB connection
//  3. Initializes repository, service, and handler layers
//  4. Configures HTTP routes (public and protected)
//  5. Starts the HTTP server
func main() {
	// Load configuration
	cfg := config.NewConfig()

	// Connect to MongoDB
	client, err := config.ConnectDB(cfg)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	defer client.Disconnect(context.Background())

	// Get database instance
	db := client.Database(cfg.DBName)

	// Initialize layers (Dependency Injection)
	userRepo := repository.NewUserRepository(db)
	userService := service.NewUserService(userRepo, cfg.JWTSecret)
	userHandler := handlers.NewUserHandler(userService)

	// Setup router
	router := mux.NewRouter()

	// Public routes (no authentication required)
	router.HandleFunc("/api/signin", userHandler.SignIn).Methods("POST")
	router.HandleFunc("/api/users", userHandler.CreateUser).Methods("POST")

	// Protected routes (JWT authentication required)
	protected := router.PathPrefix("/api").Subrouter()
	protected.Use(middleware.AuthMiddleware(cfg.JWTSecret))
	protected.HandleFunc("/users/{id}", userHandler.GetUser).Methods("GET")
	protected.HandleFunc("/users/{id}", userHandler.UpdateUser).Methods("PUT")
	protected.HandleFunc("/users", userHandler.ListUsers).Methods("GET")

	// Start HTTP server
	log.Printf("Server starting on port %s...", cfg.ServerPort)
	log.Fatal(http.ListenAndServe(":"+cfg.ServerPort, router))
}
