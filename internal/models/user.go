package models

import (
	"time"
)

// User represents a user in the AI agent system
type User struct {
	UserID      string                 `db:"user_id" json:"user_id"`
	Email       string                 `db:"email" json:"email"`
	Name        string                 `db:"name" json:"name"`
	Preferences map[string]interface{} `db:"preferences" json:"preferences"`
	CreatedAt   time.Time              `db:"created_at" json:"created_at"`
	UpdatedAt   time.Time              `db:"updated_at" json:"updated_at"`
	LastActive  time.Time              `db:"last_active" json:"last_active"`
}

// UserPreferences represents structured user preferences
type UserPreferences struct {
	DietaryRestrictions []string `json:"dietary_restrictions"`
	RoomPreferences     []string `json:"room_preferences"`
	Language            string   `json:"language"`
	Timezone            string   `json:"timezone"`
	CommunicationStyle  string   `json:"communication_style"`
	Role                string   `json:"role"`
}

// CreateUserRequest represents a request to create a new user
type CreateUserRequest struct {
	Email       string                 `json:"email" binding:"required"`
	Name        string                 `json:"name"`
	Preferences map[string]interface{} `json:"preferences"`
}

// UpdateUserRequest represents a request to update a user
type UpdateUserRequest struct {
	Name        string                 `json:"name"`
	Preferences map[string]interface{} `json:"preferences"`
}

// UserResponse represents a user in API responses
type UserResponse struct {
	UserID      string                 `json:"user_id"`
	Email       string                 `json:"email"`
	Name        string                 `json:"name"`
	Preferences map[string]interface{} `json:"preferences"`
	CreatedAt   time.Time              `json:"created_at"`
	LastActive  time.Time              `json:"last_active"`
}
