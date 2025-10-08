package models

import (
	"time"
)

// APIKey represents an API key for authentication
type APIKey struct {
	KeyID            string             `db:"key_id" json:"key_id"`
	UserID           string             `db:"user_id" json:"user_id"`
	APIKey           string             `db:"api_key" json:"api_key"`
	KeyName          string             `db:"key_name" json:"key_name"`
	Environment      string             `db:"environment" json:"environment"`
	Permissions      *APIKeyPermissions `db:"permissions" json:"permissions"`
	RateLimitPerHour int                `db:"rate_limit_per_hour" json:"rate_limit_per_hour"`
	RateLimitPerDay  int                `db:"rate_limit_per_day" json:"rate_limit_per_day"`
	IsActive         bool               `db:"is_active" json:"is_active"`
	ExpiresAt        *time.Time         `db:"expires_at" json:"expires_at"`
	LastUsedAt       *time.Time         `db:"last_used_at" json:"last_used_at"`
	CreatedAt        time.Time          `db:"created_at" json:"created_at"`
	UpdatedAt        time.Time          `db:"updated_at" json:"updated_at"`
}

// APIKeyPermissions represents the permissions for an API key
type APIKeyPermissions struct {
	Flows           []string `json:"flows"`            // Allowed flows
	ChatSessions    bool     `json:"chat_sessions"`    // Can create chat sessions
	CodeReview      bool     `json:"code_review"`      // Can use code review
	MenuGeneration  bool     `json:"menu_generation"`  // Can generate menus
	HotelManagement bool     `json:"hotel_management"` // Can manage hotel data
	AdminAccess     bool     `json:"admin_access"`     // Admin privileges
	ReadOnly        bool     `json:"read_only"`        // Read-only access
}

// APIKeyUsageLog represents usage logs for API keys
type APIKeyUsageLog struct {
	LogID        string    `db:"log_id" json:"log_id"`
	APIKey       string    `db:"api_key" json:"api_key"`
	UserID       string    `db:"user_id" json:"user_id"`
	Endpoint     string    `db:"endpoint" json:"endpoint"`
	Method       string    `db:"method" json:"method"`
	StatusCode   int       `db:"status_code" json:"status_code"`
	ResponseTime int       `db:"response_time_ms" json:"response_time_ms"`
	IPAddress    string    `db:"ip_address" json:"ip_address"`
	UserAgent    string    `db:"user_agent" json:"user_agent"`
	CreatedAt    time.Time `db:"created_at" json:"created_at"`
}

// CreateAPIKeyRequest represents a request to create an API key
type CreateAPIKeyRequest struct {
	UserID      string             `json:"user_id" binding:"required"`
	KeyName     string             `json:"key_name" binding:"required"`
	Environment string             `json:"environment"`
	Permissions *APIKeyPermissions `json:"permissions"`
}

// UpdateAPIKeyRequest represents a request to update an API key
type UpdateAPIKeyRequest struct {
	KeyName     string             `json:"key_name"`
	Permissions *APIKeyPermissions `json:"permissions"`
	IsActive    *bool              `json:"is_active"`
	ExpiresAt   *time.Time         `json:"expires_at"`
}

// APIKeyResponse represents an API key in API responses
type APIKeyResponse struct {
	KeyID       string    `json:"key_id"`
	APIKey      string    `json:"api_key"`
	KeyName     string    `json:"key_name"`
	UserID      string    `json:"user_id"`
	Environment string    `json:"environment"`
	CreatedAt   time.Time `json:"created_at"`
}

// APIKeyUsageStats represents usage statistics for an API key
type APIKeyUsageStats struct {
	APIKey         string          `json:"api_key"`
	UserID         string          `json:"user_id"`
	TotalRequests  int             `json:"total_requests"`
	HourlyRequests int             `json:"hourly_requests"`
	DailyRequests  int             `json:"daily_requests"`
	LastUsed       *time.Time      `json:"last_used"`
	TopEndpoints   []EndpointStats `json:"top_endpoints"`
}

// EndpointStats represents statistics for a specific endpoint
type EndpointStats struct {
	Endpoint        string `json:"endpoint"`
	RequestCount    int    `json:"request_count"`
	AvgResponseTime int    `json:"avg_response_time_ms"`
}
