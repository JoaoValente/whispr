package models

// Room service specific models
type RoomServiceRequest struct {
	Type        string `json:"type"`
	Name        string `json:"name,omitempty"`
	Description string `json:"description,omitempty"`
	UserID      string `json:"user_id,omitempty"`
}

type RoomServiceResponse struct {
	Type    string `json:"type"`
	Success bool   `json:"success"`
	RoomID  string `json:"room_id,omitempty"`
	Message string `json:"message,omitempty"`
	Error   string `json:"error,omitempty"`
}

// Room model for room service
type Room struct {
	ID          string `json:"id" bson:"_id,omitempty"`
	Name        string `json:"name" bson:"name"`
	Description string `json:"description" bson:"description"`
	CreatedBy   string `json:"created_by" bson:"created_by"`
	CreatedAt   string `json:"created_at" bson:"created_at"`
}
