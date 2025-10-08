package auth

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"strings"
	"time"

	"q-maw/internal/database"
	"q-maw/internal/models"

	"github.com/firebase/genkit/go/core/logger"
	"github.com/google/uuid"
)

// APIKeyManager handles API key authentication and authorization
type APIKeyManager struct {
	db database.AIAgentDatabase
}

// NewAPIKeyManager creates a new API key manager
func NewAPIKeyManager(db database.AIAgentDatabase) *APIKeyManager {
	return &APIKeyManager{
		db: db,
	}
}

// GenerateAPIKey creates a new API key for a user
func (m *APIKeyManager) GenerateAPIKey(ctx context.Context, req *models.CreateAPIKeyRequest) (*models.APIKey, error) {
	// Generate random string
	randomBytes := make([]byte, 6)
	if _, err := rand.Read(randomBytes); err != nil {
		return nil, fmt.Errorf("failed to generate random bytes: %w", err)
	}
	randomString := hex.EncodeToString(randomBytes)

	// Create API key
	apiKey := fmt.Sprintf("qmw_%s_%s_%s", req.Environment, req.UserID[:8], randomString)

	// Set default permissions if not provided
	permissions := req.Permissions
	if permissions == nil {
		permissions = &models.APIKeyPermissions{
			ChatSessions:    true,
			CodeReview:      false,
			MenuGeneration:  false,
			HotelManagement: false,
			AdminAccess:     false,
			ReadOnly:        false,
		}
	}

	// Create API key record
	key := &models.APIKey{
		KeyID:            uuid.New().String(),
		UserID:           req.UserID,
		APIKey:           apiKey,
		KeyName:          req.KeyName,
		Environment:      req.Environment,
		Permissions:      permissions,
		RateLimitPerHour: 1000,
		RateLimitPerDay:  10000,
		IsActive:         true,
		CreatedAt:        time.Now(),
		UpdatedAt:        time.Now(),
	}

	if err := m.db.CreateAPIKey(ctx, key); err != nil {
		return nil, fmt.Errorf("failed to create API key: %w", err)
	}

	logger.FromContext(ctx).Info("API key generated",
		"user_id", req.UserID,
		"key_name", req.KeyName,
		"environment", req.Environment,
		"api_key", apiKey,
	)

	return key, nil
}

// ValidateAPIKey validates an API key and returns user context
func (m *APIKeyManager) ValidateAPIKey(ctx context.Context, apiKey string) (*models.APIKey, *models.User, error) {
	// Parse API key format
	if !strings.HasPrefix(apiKey, "qmw_") {
		return nil, nil, fmt.Errorf("invalid API key format")
	}

	// Get API key from database
	key, err := m.db.GetAPIKeyByKey(ctx, apiKey)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to get API key: %w", err)
	}

	if key == nil {
		return nil, nil, fmt.Errorf("API key not found")
	}

	// Check if key is active
	if !key.IsActive {
		return nil, nil, fmt.Errorf("API key is inactive")
	}

	// Check if key is expired
	if key.ExpiresAt != nil && key.ExpiresAt.Before(time.Now()) {
		return nil, nil, fmt.Errorf("API key has expired")
	}

	// Get user
	user, err := m.db.GetUserByID(ctx, key.UserID)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to get user: %w", err)
	}

	if user == nil {
		return nil, nil, fmt.Errorf("user not found")
	}

	// Update last used timestamp
	now := time.Now()
	key.LastUsedAt = &now
	if err := m.db.UpdateAPIKey(ctx, key); err != nil {
		logger.FromContext(ctx).Warn("Failed to update API key last used", "error", err)
	}

	return key, user, nil
}

// CheckRateLimit checks if the API key has exceeded rate limits
func (m *APIKeyManager) CheckRateLimit(ctx context.Context, apiKey string) error {
	// Get current usage for the hour
	hourlyUsage, err := m.db.GetAPIKeyUsageCount(ctx, apiKey, time.Now().Add(-1*time.Hour))
	if err != nil {
		return fmt.Errorf("failed to get hourly usage: %w", err)
	}

	// Get current usage for the day
	dailyUsage, err := m.db.GetAPIKeyUsageCount(ctx, apiKey, time.Now().Add(-24*time.Hour))
	if err != nil {
		return fmt.Errorf("failed to get daily usage: %w", err)
	}

	// Get API key details
	key, err := m.db.GetAPIKeyByKey(ctx, apiKey)
	if err != nil {
		return fmt.Errorf("failed to get API key details: %w", err)
	}

	// Check hourly limit
	if hourlyUsage >= key.RateLimitPerHour {
		return fmt.Errorf("hourly rate limit exceeded: %d/%d", hourlyUsage, key.RateLimitPerHour)
	}

	// Check daily limit
	if dailyUsage >= key.RateLimitPerDay {
		return fmt.Errorf("daily rate limit exceeded: %d/%d", dailyUsage, key.RateLimitPerDay)
	}

	return nil
}

// LogUsage logs API key usage for analytics
func (m *APIKeyManager) LogUsage(ctx context.Context, log *models.APIKeyUsageLog) error {
	return m.db.LogAPIKeyUsage(ctx, log)
}

// ListAPIKeys lists API keys for a user or environment
func (m *APIKeyManager) ListAPIKeys(ctx context.Context, userID, environment string) ([]*models.APIKey, error) {
	keys, err := m.db.ListAPIKeys(ctx, userID, environment)
	if err != nil {
		return nil, fmt.Errorf("failed to list API keys: %w", err)
	}

	return keys, nil
}

// GetAPIKeyByID gets an API key by its ID
func (m *APIKeyManager) GetAPIKeyByID(ctx context.Context, keyID string) (*models.APIKey, error) {
	key, err := m.db.GetAPIKeyByID(ctx, keyID)
	if err != nil {
		return nil, fmt.Errorf("failed to get API key: %w", err)
	}

	return key, nil
}

// UpdateAPIKey updates an API key
func (m *APIKeyManager) UpdateAPIKey(ctx context.Context, keyID string, req *models.UpdateAPIKeyRequest) (*models.APIKey, error) {
	key, err := m.db.GetAPIKeyByID(ctx, keyID)
	if err != nil {
		return nil, fmt.Errorf("failed to get API key: %w", err)
	}

	if key == nil {
		return nil, fmt.Errorf("API key not found")
	}

	// Update fields if provided
	if req.KeyName != "" {
		key.KeyName = req.KeyName
	}

	if req.Permissions != nil {
		key.Permissions = req.Permissions
	}

	if req.IsActive != nil {
		key.IsActive = *req.IsActive
	}

	if req.ExpiresAt != nil {
		key.ExpiresAt = req.ExpiresAt
	}

	key.UpdatedAt = time.Now()

	if err := m.db.UpdateAPIKey(ctx, key); err != nil {
		return nil, fmt.Errorf("failed to update API key: %w", err)
	}

	logger.FromContext(ctx).Info("API key updated",
		"key_id", keyID,
		"user_id", key.UserID,
	)

	return key, nil
}

// DeleteAPIKey deletes an API key
func (m *APIKeyManager) DeleteAPIKey(ctx context.Context, keyID string) error {
	key, err := m.db.GetAPIKeyByID(ctx, keyID)
	if err != nil {
		return fmt.Errorf("failed to get API key: %w", err)
	}

	if key == nil {
		return fmt.Errorf("API key not found")
	}

	if err := m.db.DeleteAPIKey(ctx, keyID); err != nil {
		return fmt.Errorf("failed to delete API key: %w", err)
	}

	logger.FromContext(ctx).Info("API key deleted",
		"key_id", keyID,
		"user_id", key.UserID,
	)

	return nil
}

// GetUsageStats gets usage statistics for an API key
func (m *APIKeyManager) GetUsageStats(ctx context.Context, apiKey string, days int) (*models.APIKeyUsageStats, error) {
	stats, err := m.db.GetAPIKeyUsageStats(ctx, apiKey, days)
	if err != nil {
		return nil, fmt.Errorf("failed to get usage stats: %w", err)
	}

	return stats, nil
}

// CheckPermission checks if an API key has a specific permission
func (m *APIKeyManager) CheckPermission(key *models.APIKey, permission string) bool {
	if key.Permissions == nil {
		return false
	}

	switch permission {
	case "admin_access":
		return key.Permissions.AdminAccess
	case "chat_sessions":
		return key.Permissions.ChatSessions
	case "code_review":
		return key.Permissions.CodeReview
	case "menu_generation":
		return key.Permissions.MenuGeneration
	case "hotel_management":
		return key.Permissions.HotelManagement
	case "read_only":
		return key.Permissions.ReadOnly
	default:
		return false
	}
}

// GetRemainingRateLimit gets the remaining rate limit for an API key
func (m *APIKeyManager) GetRemainingRateLimit(ctx context.Context, apiKey string) (*RateLimitInfo, error) {
	key, err := m.db.GetAPIKeyByKey(ctx, apiKey)
	if err != nil {
		return nil, fmt.Errorf("failed to get API key: %w", err)
	}

	if key == nil {
		return nil, fmt.Errorf("API key not found")
	}

	// Get current usage
	hourlyUsage, err := m.db.GetAPIKeyUsageCount(ctx, apiKey, time.Now().Add(-1*time.Hour))
	if err != nil {
		return nil, fmt.Errorf("failed to get hourly usage: %w", err)
	}

	dailyUsage, err := m.db.GetAPIKeyUsageCount(ctx, apiKey, time.Now().Add(-24*time.Hour))
	if err != nil {
		return nil, fmt.Errorf("failed to get daily usage: %w", err)
	}

	return &RateLimitInfo{
		HourlyLimit:     key.RateLimitPerHour,
		DailyLimit:      key.RateLimitPerDay,
		HourlyUsed:      hourlyUsage,
		DailyUsed:       dailyUsage,
		HourlyRemaining: key.RateLimitPerHour - hourlyUsage,
		DailyRemaining:  key.RateLimitPerDay - dailyUsage,
	}, nil
}

// RateLimitInfo represents rate limit information
type RateLimitInfo struct {
	HourlyLimit     int `json:"hourly_limit"`
	DailyLimit      int `json:"daily_limit"`
	HourlyUsed      int `json:"hourly_used"`
	DailyUsed       int `json:"daily_used"`
	HourlyRemaining int `json:"hourly_remaining"`
	DailyRemaining  int `json:"daily_remaining"`
}
