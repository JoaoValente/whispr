package services

import (
	"encoding/json"
	"log"
	"time"

	"backend/microservices/room-service/config"
	"backend/shared/clients/rabbitmq"
	"backend/shared/clients/mongodb"
	"backend/utils"
	"backend/microservices/room-service/api/models"
)

type RoomService struct {
	rabbitmqClient *rabbitmq.Client
	mongoClient    *mongodb.Client
	encryption     *utils.EncryptionService
	config         *config.Config
}

func NewRoomService(rmqClient *rabbitmq.Client, mongoClient *mongodb.Client) *RoomService {
	encService, _ := utils.NewEncryptionService("room-encryption-key")
	cfg := config.LoadConfig()
	
	return &RoomService{
		rabbitmqClient: rmqClient,
		mongoClient:    mongoClient,
		encryption:     encService,
		config:         cfg,
	}
}

func (rs *RoomService) StartConsuming() error {
	// Start consuming messages from the room queue
	return rs.rabbitmqClient.ConsumeMessages("chat.rooms", func(msg rabbitmq.Message) error {
		data, _ := json.Marshal(msg.Payload)
		return rs.handleMessage(data)
	})
}

func (rs *RoomService) handleMessage(data []byte) error {
	var roomReq models.RoomServiceRequest
	if err := json.Unmarshal(data, &roomReq); err != nil {
		log.Printf("Failed to unmarshal room request: %v", err)
		return err
	}

	switch roomReq.Type {
	case "create_room":
		return rs.handleCreateRoom(roomReq)
	case "get_rooms":
		return rs.handleGetRooms(roomReq)
	default:
		log.Printf("Unknown room request type: %s", roomReq.Type)
		return nil
	}
}

func (rs *RoomService) handleCreateRoom(roomReq models.RoomServiceRequest) error {
	log.Printf("Processing create room request: %s", roomReq.Name)
	
	// Create room object
	room := models.Room{
		Name:        roomReq.Name,
		Description: roomReq.Description,
		CreatedBy:   roomReq.UserID,
		CreatedAt:   time.Now().Format(time.RFC3339),
	}
	
	// In a real implementation, you'd save to MongoDB
	log.Printf("Created room: %+v", room)
	
	response := models.RoomServiceResponse{
		Type:    "create_room_response",
		Success: true,
		RoomID:  "room_" + roomReq.Name,
		Message: "Room created successfully",
	}
	
	return rs.publishResponse(response)
}

func (rs *RoomService) handleGetRooms(roomReq models.RoomServiceRequest) error {
	log.Printf("Processing get rooms request")
	
	// In a real implementation, you'd query MongoDB
	response := models.RoomServiceResponse{
		Type:    "get_rooms_response",
		Success: true,
		Message: "Rooms retrieved successfully",
	}
	
	return rs.publishResponse(response)
}

func (rs *RoomService) publishResponse(response models.RoomServiceResponse) error {
	// In a real implementation, this would publish to a response queue
	responseJSON, _ := json.Marshal(response)
	log.Printf("Room response: %s", string(responseJSON))
	return nil
}

// HTTP handler methods for direct API calls
func (rs *RoomService) HandleCreateRoom(roomReq models.RoomServiceRequest) error {
	return rs.handleCreateRoom(roomReq)
}

func (rs *RoomService) HandleGetRooms(roomReq models.RoomServiceRequest) error {
	return rs.handleGetRooms(roomReq)
}

func (rs *RoomService) CreateRoom(name, description string) (*models.Room, error) {
	log.Printf("Creating room: %s", name)
	
	room := &models.Room{
		ID:          "room_" + name,
		Name:        name,
		Description: description,
		CreatedBy:   "user123",
		CreatedAt:   time.Now().Format(time.RFC3339),
	}
	
	// In a real implementation, this would save to MongoDB
	log.Printf("Created room: %+v", room)
	
	return room, nil
}

func (rs *RoomService) GetRooms() ([]models.Room, error) {
	log.Printf("Getting all rooms")
	
	// In a real implementation, this would query MongoDB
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

func (rs *RoomService) GetRoom(roomID string) (*models.Room, error) {
	log.Printf("Getting room: %s", roomID)
	
	// In a real implementation, this would query MongoDB
	// For demo purposes, return a mock room
	room := &models.Room{
		ID:          roomID,
		Name:        "Sample Room",
		Description: "A sample room",
		CreatedBy:   "user123",
		CreatedAt:   time.Now().Format(time.RFC3339),
	}
	
	return room, nil
}
