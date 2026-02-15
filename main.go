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
