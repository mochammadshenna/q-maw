package models

import (
	"time"
)

// Message represents a message in a chat conversation
type Message struct {
	MessageID  string                 `db:"message_id" json:"message_id"`
	ChatID     string                 `db:"chat_id" json:"chat_id"`
	Role       string                 `db:"role" json:"role"`
	Content    string                 `db:"content" json:"content"`
	Metadata   map[string]interface{} `db:"metadata" json:"metadata"`
	TokensUsed int                    `db:"tokens_used" json:"tokens_used"`
	CreatedAt  time.Time              `db:"created_at" json:"created_at"`
}

// MessageRole represents the role of a message
type MessageRole string

const (
	MessageRoleUser      MessageRole = "user"
	MessageRoleAssistant MessageRole = "assistant"
	MessageRoleSystem    MessageRole = "system"
)

// CreateMessageRequest represents a request to create a new message
type CreateMessageRequest struct {
	ChatID     string                 `json:"chat_id" binding:"required"`
	Role       string                 `json:"role" binding:"required"`
	Content    string                 `json:"content" binding:"required"`
	Metadata   map[string]interface{} `json:"metadata"`
	TokensUsed int                    `json:"tokens_used"`
}

// SendMessageRequest represents a request to send a message
type SendMessageRequest struct {
	ChatID    string `json:"chat_id" binding:"required"`
	UserID    string `json:"user_id" binding:"required"`
	SessionID string `json:"session_id"`
	Message   string `json:"message" binding:"required"`
}

// MessageResponse represents a message in API responses
type MessageResponse struct {
	MessageID  string                 `json:"message_id"`
	ChatID     string                 `json:"chat_id"`
	Role       string                 `json:"role"`
	Content    string                 `json:"content"`
	Metadata   map[string]interface{} `json:"metadata"`
	TokensUsed int                    `json:"tokens_used"`
	CreatedAt  time.Time              `json:"created_at"`
}

// ProcessMessageRequest represents a request to process a message through the AI agent
type ProcessMessageRequest struct {
	UserID    string `json:"user_id" binding:"required"`
	ChatID    string `json:"chat_id"`
	SessionID string `json:"session_id"`
	Message   string `json:"message" binding:"required"`
}

// ProcessMessageResponse represents the response from processing a message
type ProcessMessageResponse struct {
	MessageID    string        `json:"message_id"`
	Content      string        `json:"content"`
	ChatID       string        `json:"chat_id"`
	SessionID    string        `json:"session_id"`
	ResponseTime time.Duration `json:"response_time"`
}
