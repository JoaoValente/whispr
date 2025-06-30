package services

import (
	"fmt"
	"log"
	"time"

	"github.com/gorilla/websocket"
	"github.com/golang-jwt/jwt/v4"

	"backend/shared/clients/rabbitmq"
	"backend/shared/clients/mongodb"
	"backend/utils"
	"backend/microservices/gateway/api/models"
)

type GatewayService struct {
	rabbitmqClient *rabbitmq.Client
	mongoClient    *mongodb.Client
	encryption     *utils.EncryptionService
	clients        map[string]*websocket.Conn
	jwtSecret      string
}

func NewGatewayService(rmqClient *rabbitmq.Client, mongoClient *mongodb.Client) *GatewayService {
	encService, _ := utils.NewEncryptionService("chat-encryption-key")
	return &GatewayService{
		rabbitmqClient: rmqClient,
		mongoClient:    mongoClient,
		encryption:     encService,
		clients:        make(map[string]*websocket.Conn),
		jwtSecret:      "your-jwt-secret",
	}
}

func (s *GatewayService) GenerateJWT(userID, username string) (string, time.Time, error) {
	expirationTime := time.Now().Add(24 * time.Hour)
	claims := &models.JWTClaims{
		UserID:   userID,
		Username: username,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expirationTime),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString([]byte(s.jwtSecret))
	return tokenString, expirationTime, err
}

func (s *GatewayService) ValidateJWT(tokenString string) (*models.JWTClaims, error) {
	claims := &models.JWTClaims{}
	token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
		return []byte(s.jwtSecret), nil
	})

	if err != nil {
		return nil, err
	}

	if !token.Valid {
		return nil, fmt.Errorf("invalid token")
	}

	return claims, nil
}

func (s *GatewayService) ProcessLoginRequest(req models.LoginRequest) (*models.AuthResponse, error) {
	// Create auth request message
	authReq := models.AuthServiceRequest{
		Type:     "login",
		Username: req.Username,
		Password: req.Password,
	}

	// Publish to auth service queue
	err := s.rabbitmqClient.PublishMessage("chat.auth", authReq)
	if err != nil {
		return nil, fmt.Errorf("failed to publish auth request: %w", err)
	}

	// For demo purposes, simulate successful response
	userID := "user_" + req.Username
	token, _, err := s.GenerateJWT(userID, req.Username)
	if err != nil {
		return nil, fmt.Errorf("failed to generate JWT: %w", err)
	}

	user := models.User{
		ID:       userID,
		Username: req.Username,
		Email:    req.Username + "@example.com",
	}

	return &models.AuthResponse{
		User:  user,
		Token: token,
	}, nil
}

func (s *GatewayService) ProcessRegisterRequest(req models.RegisterRequest) (*models.AuthResponse, error) {
	// Create auth request message
	authReq := models.AuthServiceRequest{
		Type:     "register",
		Username: req.Username,
		Password: req.Password,
		Email:    req.Email,
	}

	// Publish to auth service queue
	err := s.rabbitmqClient.PublishMessage("chat.auth", authReq)
	if err != nil {
		return nil, fmt.Errorf("failed to publish auth request: %w", err)
	}

	// For demo purposes, simulate successful response
	userID := "user_" + req.Username
	token, _, err := s.GenerateJWT(userID, req.Username)
	if err != nil {
		return nil, fmt.Errorf("failed to generate JWT: %w", err)
	}

	user := models.User{
		ID:       userID,
		Username: req.Username,
		Email:    req.Email,
	}

	return &models.AuthResponse{
		User:  user,
		Token: token,
	}, nil
}

func (s *GatewayService) GetRooms() ([]models.Room, error) {
	// Create room request message
	roomReq := models.RoomServiceRequest{
		Type: "get_rooms",
	}

	// Publish to room service queue
	err := s.rabbitmqClient.PublishMessage("chat.rooms", roomReq)
	if err != nil {
		return nil, fmt.Errorf("failed to publish room request: %w", err)
	}

	// For demo purposes, return mock rooms
	rooms := []models.Room{
		{
			ID:          "room1",
			Name:        "General",
			Description: "General discussion",
			CreatedBy:   "admin",
			CreatedAt:   time.Now().Format(time.RFC3339),
		},
		{
			ID:          "room2",
			Name:        "Random",
			Description: "Random chats",
			CreatedBy:   "admin",
			CreatedAt:   time.Now().Format(time.RFC3339),
		},
	}

	return rooms, nil
}

func (s *GatewayService) CreateRoom(req models.CreateRoomRequest) (*models.Room, error) {
	// Create room request message
	roomReq := models.RoomServiceRequest{
		Type:        "create_room",
		Name:        req.Name,
		Description: req.Description,
	}

	// Publish to room service queue
	err := s.rabbitmqClient.PublishMessage("chat.rooms", roomReq)
	if err != nil {
		return nil, fmt.Errorf("failed to publish room request: %w", err)
	}

	// For demo purposes, return mock room
	room := &models.Room{
		ID:          "room_" + req.Name,
		Name:        req.Name,
		Description: req.Description,
		CreatedBy:   "user123",
		CreatedAt:   time.Now().Format(time.RFC3339),
	}

	return room, nil
}

func (s *GatewayService) GetMessages(roomID string) ([]models.Message, error) {
	// Create message request
	msgReq := models.MessageServiceRequest{
		Type:   "get_messages",
		RoomID: roomID,
	}

	// Publish to message service queue
	err := s.rabbitmqClient.PublishMessage("chat.messages", msgReq)
	if err != nil {
		return nil, fmt.Errorf("failed to publish message request: %w", err)
	}

	// For demo purposes, return mock messages
	messages := []models.Message{
		{
			ID:        "msg1",
			RoomID:    roomID,
			UserID:    "user1",
			Username:  "alice",
			Content:   "Hello everyone!",
			Encrypted: false,
			Timestamp: time.Now().Add(-time.Hour).Format(time.RFC3339),
		},
		{
			ID:        "msg2",
			RoomID:    roomID,
			UserID:    "user2",
			Username:  "bob",
			Content:   "Hi Alice!",
			Encrypted: false,
			Timestamp: time.Now().Add(-30 * time.Minute).Format(time.RFC3339),
		},
	}

	return messages, nil
}

func (s *GatewayService) HandleWebSocketMessage(msg models.WSMessage) error {
	// Encrypt message if requested
	content := msg.Content
	encrypted := false
	if msg.Encrypted {
		encryptedContent, err := s.encryption.EncryptMessage(msg.Content, utils.AES256)
		if err != nil {
			log.Printf("Failed to encrypt message: %v", err)
		} else {
			content = encryptedContent
			encrypted = true
		}
	}

	// Create message request
	msgReq := models.MessageServiceRequest{
		Type:      "send_message",
		RoomID:    msg.RoomID,
		UserID:    msg.UserID,
		Content:   content,
		Encrypted: encrypted,
	}

	// Publish to message service queue
	err := s.rabbitmqClient.PublishMessage("chat.messages", msgReq)
	if err != nil {
		return fmt.Errorf("failed to publish message request: %w", err)
	}

	// Broadcast to connected clients
	s.broadcastToClients(msg)

	return nil
}

func (s *GatewayService) AddClient(userID string, conn *websocket.Conn) {
	s.clients[userID] = conn
}

func (s *GatewayService) RemoveClient(userID string) {
	delete(s.clients, userID)
}

func (s *GatewayService) broadcastToClients(msg models.WSMessage) {
	for userID, conn := range s.clients {
		if userID != msg.UserID { // Don't send back to sender
			err := conn.WriteJSON(msg)
			if err != nil {
				log.Printf("Failed to send message to client %s: %v", userID, err)
				// Remove disconnected client
				delete(s.clients, userID)
			}
		}
	}
}

func (s *GatewayService) HandleWebSocketConnection(conn *websocket.Conn, userID string) {
	// Add client to the map
	s.AddClient(userID, conn)
	defer s.RemoveClient(userID)

	// Listen for messages
	for {
		var msg models.WSMessage
		err := conn.ReadJSON(&msg)
		if err != nil {
			log.Printf("WebSocket read error: %v", err)
			break
		}

		// Set the user ID from the connection
		msg.UserID = userID
		msg.Timestamp = time.Now().Format(time.RFC3339)

		// Handle the message
		err = s.HandleWebSocketMessage(msg)
		if err != nil {
			log.Printf("Failed to handle WebSocket message: %v", err)
		}
	}
}
