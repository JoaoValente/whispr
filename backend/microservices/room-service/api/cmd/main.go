package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/gin-gonic/gin"

	"backend/microservices/room-service/config"
	"backend/shared/clients/rabbitmq"
	"backend/shared/clients/mongodb"
	"backend/microservices/room-service/api/services"
	"backend/microservices/room-service/api/controllers"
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

	// Initialize room service
	roomService := services.NewRoomService(rabbitMQClient, mongoClient)

	// Start consuming messages
	go func() {
		err := roomService.StartConsuming()
		if err != nil {
			log.Fatal("Failed to start consuming messages:", err)
		}
	}()

	// Initialize HTTP server
	router := gin.Default()
	roomController := controllers.NewRoomController(roomService)

	// Setup routes
	api := router.Group("/api/v1")
	{
		api.GET("/health", roomController.HealthCheck)
		api.POST("/rooms", roomController.CreateRoom)
		api.GET("/rooms", roomController.GetRooms)
		api.GET("/rooms/:id", roomController.GetRoom)
	}

	// Start HTTP server
	go func() {
		port := os.Getenv("PORT")
		if port == "" {
			port = "8082"
		}
		log.Printf("Room service HTTP API starting on port %s", port)
		if err := http.ListenAndServe(":"+port, router); err != nil {
			log.Fatal("Failed to start HTTP server:", err)
		}
	}()

	log.Println("Room service started. Waiting for messages...")

	// Wait for interrupt signal to gracefully shutdown
	c := make(chan os.Signal, 1)
	signal.Notify(c, os.Interrupt, syscall.SIGTERM)
	<-c

	log.Println("Room service shutting down...")
}
