package models

// Auth service specific request models
type AuthServiceRequest struct {
	Type     string `json:"type"`
	Username string `json:"username"`
	Password string `json:"password"`
	Email    string `json:"email,omitempty"`
}

type AuthServiceResponse struct {
	Type      string `json:"type"`
	Success   bool   `json:"success"`
	UserID    string `json:"user_id,omitempty"`
	Username  string `json:"username,omitempty"`
	Token     string `json:"token,omitempty"`
	Message   string `json:"message,omitempty"`
}

// User model for auth service
type User struct {
	ID       string `json:"id" bson:"_id,omitempty"`
	Username string `json:"username" bson:"username"`
	Email    string `json:"email" bson:"email"`
	Password string `json:"password" bson:"password"`
	CreatedAt string `json:"created_at" bson:"created_at"`
}
