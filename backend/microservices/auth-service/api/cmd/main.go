package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/gin-gonic/gin"

	"backend/microservices/auth-service/config"
	"backend/shared/clients/rabbitmq"
	"backend/shared/clients/mongodb"
	"backend/microservices/auth-service/api/services"
	"backend/microservices/auth-service/api/controllers"
)

func main() {
	// Load configuration
	cfg := config.LoadConfig()

	// Initialize MongoDB
	mongoClient, err := mongodb.NewClient(cfg.MongoDBURL, "chatapp")
	if err != nil {
		log.Fatal("Failed to connect to MongoDB:", err)
	}
	defer func() {
		if err := mongoClient.Close(context.Background()); err != nil {
			log.Printf("Error closing MongoDB client: %v", err)
		}
	}()

	// Initialize RabbitMQ
	rabbitMQClient, err := rabbitmq.NewClient(cfg.RabbitMQURL)
	if err != nil {
		log.Fatal("Failed to connect to RabbitMQ:", err)
	}
	defer rabbitMQClient.Close()

	// Initialize auth service
	authService := services.NewAuthService(rabbitMQClient, mongoClient)

	// Start consuming messages
	go func() {
		err := authService.StartConsuming()
		if err != nil {
			log.Fatal("Failed to start consuming messages:", err)
		}
	}()

	// Initialize HTTP server
	router := gin.Default()
	authController := controllers.NewAuthController(authService)

	// Setup routes
	api := router.Group("/api/v1")
	{
		api.GET("/health", authController.HealthCheck)
		api.POST("/register", authController.Register)
		api.POST("/login", authController.Login)
	}

	// Start HTTP server
	go func() {
		port := os.Getenv("PORT")
		if port == "" {
			port = "8079"
		}
		log.Printf("Auth service HTTP API starting on port %s", port)
		if err := http.ListenAndServe(":"+port, router); err != nil {
			log.Fatal("Failed to start HTTP server:", err)
		}
	}()

	log.Println("Auth service started. Waiting for messages...")

	// Wait for interrupt signal to gracefully shutdown
	c := make(chan os.Signal, 1)
	signal.Notify(c, os.Interrupt, syscall.SIGTERM)
	<-c

	log.Println("Auth service shutting down...")
}
