package services

import (
	"encoding/json"
	"log"
	"time"

	"backend/microservices/message-service/config"
	"backend/shared/clients/rabbitmq"
	"backend/shared/clients/mongodb"
	"backend/utils"
	"backend/microservices/message-service/api/models"
)

type MessageService struct {
	rabbitmqClient *rabbitmq.Client
	mongoClient    *mongodb.Client
	encryption     *utils.EncryptionService
	config         *config.Config
}

func NewMessageService(rmqClient *rabbitmq.Client, mongoClient *mongodb.Client) *MessageService {
	encService, _ := utils.NewEncryptionService("message-encryption-key")
	cfg := config.LoadConfig()
	
	return &MessageService{
		rabbitmqClient: rmqClient,
		mongoClient:    mongoClient,
		encryption:     encService,
		config:         cfg,
	}
}

func (ms *MessageService) StartConsuming() error {
	// Start consuming messages from the message queue
	return ms.rabbitmqClient.ConsumeMessages("chat.messages", func(msg rabbitmq.Message) error {
		data, _ := json.Marshal(msg.Payload)
		return ms.handleMessage(data)
	})
}

func (ms *MessageService) handleMessage(data []byte) error {
	var msgReq models.MessageServiceRequest
	if err := json.Unmarshal(data, &msgReq); err != nil {
		log.Printf("Failed to unmarshal message request: %v", err)
		return err
	}

	switch msgReq.Type {
	case "send_message":
		return ms.handleSendMessage(msgReq)
	case "get_messages":
		return ms.handleGetMessages(msgReq)
	default:
		log.Printf("Unknown message request type: %s", msgReq.Type)
		return nil
	}
}

func (ms *MessageService) handleSendMessage(msgReq models.MessageServiceRequest) error {
	log.Printf("Processing send message request for room: %s", msgReq.RoomID)
	
	// Create message object
	message := models.Message{
		RoomID:    msgReq.RoomID,
		UserID:    msgReq.UserID,
		Content:   msgReq.Content,
		Encrypted: msgReq.Encrypted,
		Timestamp: time.Now().Format(time.RFC3339),
	}
	
	// In a real implementation, you'd save to MongoDB
	log.Printf("Saved message: %+v", message)
	
	response := models.MessageServiceResponse{
		Type:      "send_message_response",
		Success:   true,
		MessageID: "msg_" + msgReq.RoomID + "_" + time.Now().Format("20060102150405"),
		Message:   "Message sent successfully",
	}
	
	return ms.publishResponse(response)
}

func (ms *MessageService) handleGetMessages(msgReq models.MessageServiceRequest) error {
	log.Printf("Processing get messages request for room: %s", msgReq.RoomID)
	
	// In a real implementation, you'd query MongoDB
	// For demo purposes, return mock messages
	response := models.MessageServiceResponse{
		Type:    "get_messages_response",
		Success: true,
		Message: "Messages retrieved successfully",
	}
	
	return ms.publishResponse(response)
}

func (ms *MessageService) publishResponse(response models.MessageServiceResponse) error {
	// In a real implementation, this would publish to a response queue
	responseJSON, _ := json.Marshal(response)
	log.Printf("Message response: %s", string(responseJSON))
	return nil
}

// HTTP handler methods for direct API calls
func (ms *MessageService) HandleSendMessage(msgReq models.MessageServiceRequest) error {
	return ms.handleSendMessage(msgReq)
}

func (ms *MessageService) HandleGetMessages(msgReq models.MessageServiceRequest) error {
	return ms.handleGetMessages(msgReq)
}

func (ms *MessageService) CreateMessage(msgReq interface{}) error {
	log.Printf("Creating message: %+v", msgReq)
	
	// In a real implementation, this would save to MongoDB
	// For now, just log and simulate success
	return nil
}

func (ms *MessageService) GetMessages(roomID string) ([]models.Message, error) {
	log.Printf("Getting messages for room: %s", roomID)
	
	// In a real implementation, this would query MongoDB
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
