package models

import (
	"time"
)

// ContextMemory represents AI context memory for conversation continuity
type ContextMemory struct {
	MemoryID        string                 `db:"memory_id" json:"memory_id"`
	UserID          string                 `db:"user_id" json:"user_id"`
	SessionID       string                 `db:"session_id" json:"session_id"`
	MemoryType      string                 `db:"memory_type" json:"memory_type"`
	Key             string                 `db:"key" json:"key"`
	Value           map[string]interface{} `db:"value" json:"value"`
	ImportanceScore float64                `db:"importance_score" json:"importance_score"`
	CreatedAt       time.Time              `db:"created_at" json:"created_at"`
	UpdatedAt       time.Time              `db:"updated_at" json:"updated_at"`
}

// MemoryType represents the type of context memory
type MemoryType string

const (
	MemoryTypeCodeContext         MemoryType = "code_context"
	MemoryTypeConversationContext MemoryType = "conversation_context"
	MemoryTypeProjectContext      MemoryType = "project_context"
	MemoryTypeUserContext         MemoryType = "user_context"
)

// CreateContextMemoryRequest represents a request to create context memory
type CreateContextMemoryRequest struct {
	UserID          string                 `json:"user_id" binding:"required"`
	SessionID       string                 `json:"session_id"`
	MemoryType      string                 `json:"memory_type" binding:"required"`
	Key             string                 `json:"key" binding:"required"`
	Value           map[string]interface{} `json:"value" binding:"required"`
	ImportanceScore float64                `json:"importance_score"`
}

// ContextMemoryResponse represents context memory in API responses
type ContextMemoryResponse struct {
	MemoryID        string                 `json:"memory_id"`
	UserID          string                 `json:"user_id"`
	SessionID       string                 `json:"session_id"`
	MemoryType      string                 `json:"memory_type"`
	Key             string                 `json:"key"`
	Value           map[string]interface{} `json:"value"`
	ImportanceScore float64                `json:"importance_score"`
	CreatedAt       time.Time              `json:"created_at"`
	UpdatedAt       time.Time              `json:"updated_at"`
}
