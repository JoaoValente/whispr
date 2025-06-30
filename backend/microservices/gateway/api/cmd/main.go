package main

import (
	"context"
	"log"
	"net/http"
	"os"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"backend/microservices/gateway/config"
	"backend/shared/clients/rabbitmq"
	"backend/shared/clients/mongodb"
	"backend/microservices/gateway/api/controllers"
	"backend/microservices/gateway/api/services"
	"backend/microservices/gateway/api/routes"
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

	// Initialize services
	gatewayService := services.NewGatewayService(rabbitMQClient, mongoClient)

	// Initialize controllers
	gatewayController := controllers.NewGatewayController(gatewayService)

	// Setup Gin router
	r := gin.Default()

	// CORS middleware
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:4200"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
	}))

	// Setup WebSocket upgrader
	upgrader := websocket.Upgrader{
		CheckOrigin: func(r *http.Request) bool {
			return true // Allow all origins for development
		},
	}

	// API routes
	api := r.Group("/api/v1")
	routes.SetupAuthRoutes(api, gatewayController)
	routes.SetupRoomRoutes(api, gatewayController)
	
	// WebSocket routes
	routes.SetupWebSocketRoutes(r, gatewayController, &upgrader)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Gateway server starting on port %s", port)
	log.Fatal(http.ListenAndServe(":"+port, r))
}
