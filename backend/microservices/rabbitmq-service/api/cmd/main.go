package main

import (
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"

	"backend/microservices/rabbitmq-service/config"
	"backend/shared/clients/rabbitmq"
	"backend/microservices/rabbitmq-service/api/services"
	"backend/microservices/rabbitmq-service/api/controllers"
)

func main() {
	// Load configuration
	cfg := config.LoadConfig()

	// Initialize RabbitMQ
	rabbitMQClient, err := rabbitmq.NewClient(cfg.RabbitMQURL)
	if err != nil {
		log.Fatal("Failed to connect to RabbitMQ:", err)
	}
	defer rabbitMQClient.Close()

	// Initialize RabbitMQ management service
	rabbitmqService := services.NewRabbitMQService(rabbitMQClient)

	// Start the management service (message consumer)
	go func() {
		err := rabbitmqService.StartManagementService()
		if err != nil {
			log.Printf("Error starting management service: %v", err)
		}
	}()

	// Initialize controller
	rabbitmqController := controllers.NewRabbitMQController(rabbitmqService)

	// Setup Gin router for HTTP API
	r := gin.Default()

	// CORS middleware
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:4200"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
	}))

	// Management API routes
	api := r.Group("/api/v1/rabbitmq")
	{
		api.GET("/stats", rabbitmqController.GetStats)
		api.GET("/routing-rules", rabbitmqController.GetRoutingRules)
		api.POST("/publish", rabbitmqController.PublishMessage)
		api.GET("/health", rabbitmqController.HealthCheck)
	}

	// Start HTTP server in a goroutine
	port := os.Getenv("RABBITMQ_PORT")
	if port == "" {
		port = "8083"
	}

	go func() {
		log.Printf("RabbitMQ Management API server starting on port %s", port)
		if err := http.ListenAndServe(":"+port, r); err != nil {
			log.Printf("HTTP server error: %v", err)
		}
	}()

	log.Println("RabbitMQ Management Service started")

	// Wait for interrupt signal to gracefully shutdown
	c := make(chan os.Signal, 1)
	signal.Notify(c, os.Interrupt, syscall.SIGTERM)
	<-c

	log.Println("RabbitMQ Management Service shutting down...")
}
