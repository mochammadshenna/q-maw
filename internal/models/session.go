package models

import (
	"time"
)

// Session represents a user session in the AI agent system
type Session struct {
	SessionID    string                 `db:"session_id" json:"session_id"`
	UserID       string                 `db:"user_id" json:"user_id"`
	SessionType  string                 `db:"session_type" json:"session_type"`
	Status       string                 `db:"status" json:"status"`
	Metadata     map[string]interface{} `db:"metadata" json:"metadata"`
	CreatedAt    time.Time              `db:"created_at" json:"created_at"`
	UpdatedAt    time.Time              `db:"updated_at" json:"updated_at"`
	LastActivity time.Time              `db:"last_activity" json:"last_activity"`
	ExpiresAt    time.Time              `db:"expires_at" json:"expires_at"`
}

// SessionType represents the type of session
type SessionType string

const (
	SessionTypeChat            SessionType = "chat"
	SessionTypeCodeReview      SessionType = "code_review"
	SessionTypeMenuGeneration  SessionType = "menu_generation"
	SessionTypeHotelManagement SessionType = "hotel_management"
)

// SessionStatus represents the status of a session
type SessionStatus string

const (
	SessionStatusActive  SessionStatus = "active"
	SessionStatusPaused  SessionStatus = "paused"
	SessionStatusExpired SessionStatus = "expired"
	SessionStatusClosed  SessionStatus = "closed"
)

// CreateSessionRequest represents a request to create a new session
type CreateSessionRequest struct {
	UserID      string                 `json:"user_id" binding:"required"`
	SessionType string                 `json:"session_type"`
	Metadata    map[string]interface{} `json:"metadata"`
}

// SessionResponse represents a session in API responses
type SessionResponse struct {
	SessionID    string                 `json:"session_id"`
	UserID       string                 `json:"user_id"`
	SessionType  string                 `json:"session_type"`
	Status       string                 `json:"status"`
	Metadata     map[string]interface{} `json:"metadata"`
	CreatedAt    time.Time              `json:"created_at"`
	LastActivity time.Time              `json:"last_activity"`
	ExpiresAt    time.Time              `json:"expires_at"`
}
