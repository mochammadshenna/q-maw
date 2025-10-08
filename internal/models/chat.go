package models

import (
	"time"
)

// Chat represents a chat conversation in the AI agent system
type Chat struct {
	ChatID    string                 `db:"chat_id" json:"chat_id"`
	SessionID string                 `db:"session_id" json:"session_id"`
	UserID    string                 `db:"user_id" json:"user_id"`
	Title     string                 `db:"title" json:"title"`
	ChatType  string                 `db:"chat_type" json:"chat_type"`
	Context   map[string]interface{} `db:"context" json:"context"`
	CreatedAt time.Time              `db:"created_at" json:"created_at"`
	UpdatedAt time.Time              `db:"updated_at" json:"updated_at"`
}

// ChatType represents the type of chat
type ChatType string

const (
	ChatTypeGeneral         ChatType = "general"
	ChatTypeMenu            ChatType = "menu"
	ChatTypeCodeReview      ChatType = "code_review"
	ChatTypeHotelManagement ChatType = "hotel_management"
)

// CreateChatRequest represents a request to create a new chat
type CreateChatRequest struct {
	SessionID string                 `json:"session_id" binding:"required"`
	UserID    string                 `json:"user_id" binding:"required"`
	Title     string                 `json:"title"`
	ChatType  string                 `json:"chat_type"`
	Context   map[string]interface{} `json:"context"`
}

// ChatResponse represents a chat in API responses
type ChatResponse struct {
	ChatID    string                 `json:"chat_id"`
	SessionID string                 `json:"session_id"`
	UserID    string                 `json:"user_id"`
	Title     string                 `json:"title"`
	ChatType  string                 `json:"chat_type"`
	Context   map[string]interface{} `json:"context"`
	CreatedAt time.Time              `json:"created_at"`
	UpdatedAt time.Time              `json:"updated_at"`
}
