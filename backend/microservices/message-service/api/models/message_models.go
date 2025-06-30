package models

// Message service specific models
type MessageServiceRequest struct {
	Type      string `json:"type"`
	RoomID    string `json:"room_id,omitempty"`
	UserID    string `json:"user_id,omitempty"`
	Content   string `json:"content,omitempty"`
	Encrypted bool   `json:"encrypted,omitempty"`
}

type MessageServiceResponse struct {
	Type      string `json:"type"`
	Success   bool   `json:"success"`
	MessageID string `json:"message_id,omitempty"`
	Message   string `json:"message,omitempty"`
	Error     string `json:"error,omitempty"`
}

// Message model for message service
type Message struct {
	ID        string `json:"id" bson:"_id,omitempty"`
	RoomID    string `json:"room_id" bson:"room_id"`
	UserID    string `json:"user_id" bson:"user_id"`
	Username  string `json:"username" bson:"username"`
	Content   string `json:"content" bson:"content"`
	Encrypted bool   `json:"encrypted" bson:"encrypted"`
	Timestamp string `json:"timestamp" bson:"timestamp"`
}
