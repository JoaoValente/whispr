package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/gin-gonic/gin"

	"backend/microservices/message-service/api/controllers"
	"backend/microservices/message-service/api/services"
	"backend/microservices/message-service/config"
	"backend/shared/clients/mongodb"
	"backend/shared/clients/rabbitmq"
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

	// Initialize queues
	if err := rabbitMQClient.InitializeQueues(); err != nil {
		log.Fatal("Failed to initialize RabbitMQ queues:", err)
	}

	// Initialize message service
	messageService := services.NewMessageService(rabbitMQClient, mongoClient)

	// Start consuming messages
	go func() {
		err := messageService.StartConsuming()
		if err != nil {
			log.Fatal("Failed to start consuming messages:", err)
		}
	}()

	// Initialize HTTP server
	router := gin.Default()
	messageController := controllers.NewMessageController(messageService)

	// Setup routes
	api := router.Group("/api/v1")
	{
		api.GET("/health", messageController.HealthCheck)
		api.POST("/messages", messageController.CreateMessage)
		api.GET("/messages/:roomId", messageController.GetMessages)
	}

	// Start HTTP server
	go func() {
		port := os.Getenv("PORT")
		if port == "" {
			port = "8081"
		}
		log.Printf("Message service HTTP API starting on port %s", port)
		if err := http.ListenAndServe(":"+port, router); err != nil {
			log.Fatal("Failed to start HTTP server:", err)
		}
	}()

	log.Println("Message service started. Waiting for messages...")

	// Wait for interrupt signal to gracefully shutdown
	c := make(chan os.Signal, 1)
	signal.Notify(c, os.Interrupt, syscall.SIGTERM)
	<-c

	log.Println("Message service shutting down...")
}
