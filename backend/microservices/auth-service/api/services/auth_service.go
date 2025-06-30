package services

import (
	"encoding/json"
	"log"
	"time"

	"backend/microservices/auth-service/config"
	"backend/shared/clients/rabbitmq"
	"backend/shared/clients/mongodb"
	"backend/utils"
	"backend/microservices/auth-service/api/models"
)

type AuthService struct {
	rabbitmqClient *rabbitmq.Client
	mongoClient    *mongodb.Client
	encryption     *utils.EncryptionService
	config         *config.Config
}

func NewAuthService(rmqClient *rabbitmq.Client, mongoClient *mongodb.Client) *AuthService {
	encService, _ := utils.NewEncryptionService("auth-encryption-key")
	cfg := config.LoadConfig()
	
	return &AuthService{
		rabbitmqClient: rmqClient,
		mongoClient:    mongoClient,
		encryption:     encService,
		config:         cfg,
	}
}

func (as *AuthService) StartConsuming() error {
	// Start consuming messages from the auth queue
	return as.rabbitmqClient.ConsumeMessages("chat.auth", func(msg rabbitmq.Message) error {
		data, _ := json.Marshal(msg.Payload)
		return as.handleMessage(data)
	})
}

func (as *AuthService) handleMessage(data []byte) error {
	var authReq models.AuthServiceRequest
	if err := json.Unmarshal(data, &authReq); err != nil {
		log.Printf("Failed to unmarshal auth request: %v", err)
		return err
	}

	switch authReq.Type {
	case "login":
		return as.handleLogin(authReq)
	case "register":
		return as.handleRegister(authReq)
	default:
		log.Printf("Unknown auth request type: %s", authReq.Type)
		return nil
	}
}

func (as *AuthService) handleLogin(authReq models.AuthServiceRequest) error {
	log.Printf("Processing login request for user: %s", authReq.Username)
	
	// In a real implementation, you'd query MongoDB for the user
	// For demo purposes, we'll simulate the authentication
	
	response := models.AuthServiceResponse{
		Type:     "login_response",
		Success:  true,
		UserID:   "user_" + authReq.Username,
		Username: authReq.Username,
		Message:  "Login successful",
	}
	
	// Publish response (in real implementation, this would go to a response queue)
	return as.publishResponse(response)
}

func (as *AuthService) handleRegister(authReq models.AuthServiceRequest) error {
	log.Printf("Processing register request for user: %s", authReq.Username)
	
	// Hash the password
	hashedPassword, err := as.encryption.HashPassword(authReq.Password)
	if err != nil {
		log.Printf("Failed to hash password: %v", err)
		return err
	}
	
	// Create user object
	user := models.User{
		Username:  authReq.Username,
		Email:     authReq.Email,
		Password:  hashedPassword,
		CreatedAt: time.Now().Format(time.RFC3339),
	}
	
	// In a real implementation, you'd save to MongoDB
	// For now, we'll just log it
	log.Printf("Created user: %+v", user)
	
	response := models.AuthServiceResponse{
		Type:     "register_response",
		Success:  true,
		UserID:   "user_" + authReq.Username,
		Username: authReq.Username,
		Message:  "Registration successful",
	}
	
	return as.publishResponse(response)
}

func (as *AuthService) publishResponse(response models.AuthServiceResponse) error {
	// In a real implementation, this would publish to a response queue
	// For demo purposes, we'll just log it
	responseJSON, _ := json.Marshal(response)
	log.Printf("Auth response: %s", string(responseJSON))
	return nil
}

// HTTP handler methods for direct API calls
func (as *AuthService) HandleLogin(authReq models.AuthServiceRequest) error {
	return as.handleLogin(authReq)
}

func (as *AuthService) HandleRegister(authReq models.AuthServiceRequest) error {
	return as.handleRegister(authReq)
}
