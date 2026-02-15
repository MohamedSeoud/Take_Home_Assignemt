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
	cfg := config.NewConfig()

	client, err := config.ConnectDB(cfg)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	defer client.Disconnect(context.Background())

	db := client.Database(cfg.DBName)

	userRepo := repository.NewUserRepository(db)
	userService := service.NewUserService(userRepo, cfg.JWTSecret)
	userHandler := handlers.NewUserHandler(userService)

	router := mux.NewRouter()

	router.HandleFunc("/api/signin", userHandler.SignIn).Methods("POST")
	router.HandleFunc("/api/users", userHandler.CreateUser).Methods("POST")

	protected := router.PathPrefix("/api").Subrouter()
	protected.Use(middleware.AuthMiddleware(cfg.JWTSecret))
	protected.HandleFunc("/users/{id}", userHandler.GetUser).Methods("GET")
	protected.HandleFunc("/users/{id}", userHandler.UpdateUser).Methods("PUT")
	protected.HandleFunc("/users", userHandler.ListUsers).Methods("GET")

	log.Printf("Server starting on port %s...", cfg.ServerPort)
	log.Fatal(http.ListenAndServe(":"+cfg.ServerPort, router))
}
