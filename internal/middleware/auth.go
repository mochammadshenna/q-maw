package middleware

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"q-maw/internal/auth"
	"q-maw/internal/models"

	"github.com/firebase/genkit/go/core/logger"
	"github.com/gin-gonic/gin"
)

// AuthMiddleware handles authentication and authorization
type AuthMiddleware struct {
	apiKeyManager *auth.APIKeyManager
}

// NewAuthMiddleware creates a new authentication middleware
func NewAuthMiddleware(apiKeyManager *auth.APIKeyManager) *AuthMiddleware {
	return &AuthMiddleware{
		apiKeyManager: apiKeyManager,
	}
}

// BearerTokenAuth middleware for Bearer token authentication (default)
func (m *AuthMiddleware) BearerTokenAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		startTime := time.Now()

		// Extract token from Authorization Bearer header first
		authHeader := c.GetHeader("Authorization")
		var apiKey string
		
		if strings.HasPrefix(authHeader, "Bearer ") {
			apiKey = strings.TrimPrefix(authHeader, "Bearer ")
		} else {
			// Fallback to X-API-Key header
			apiKey = c.GetHeader("X-API-Key")
		}

		if apiKey == "" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "Authorization Bearer token or X-API-Key required",
				"code":  "MISSING_AUTH_TOKEN",
			})
			c.Abort()
			return
		}

		// Validate API key
		key, user, err := m.apiKeyManager.ValidateAPIKey(c.Request.Context(), apiKey)
		if err != nil {
			logger.FromContext(c.Request.Context()).Warn("Token validation failed", "error", err)
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "Invalid token",
				"code":  "INVALID_TOKEN",
			})
			c.Abort()
			return
		}

		// Check rate limits
		if err := m.apiKeyManager.CheckRateLimit(c.Request.Context(), apiKey); err != nil {
			logger.FromContext(c.Request.Context()).Warn("Rate limit exceeded", "error", err)
			c.JSON(http.StatusTooManyRequests, gin.H{
				"error": "Rate limit exceeded",
				"code":  "RATE_LIMIT_EXCEEDED",
			})
			c.Abort()
			return
		}

		// Store user context in Gin context
		c.Set("user_id", user.UserID)
		c.Set("api_key", key)
		c.Set("user", user)
		c.Set("permissions", key.Permissions)

		// Log usage after response
		c.Next()

		// Log usage
		responseTime := int(time.Since(startTime).Milliseconds())
		go func() {
			log := &models.APIKeyUsageLog{
				LogID:        generateLogID(),
				APIKey:       apiKey,
				UserID:       user.UserID,
				Endpoint:     c.Request.URL.Path,
				Method:       c.Request.Method,
				StatusCode:   c.Writer.Status(),
				ResponseTime: responseTime,
				IPAddress:    c.ClientIP(),
				UserAgent:    c.Request.UserAgent(),
				CreatedAt:    time.Now(),
			}
			m.apiKeyManager.LogUsage(c.Request.Context(), log)
		}()
	}
}

// APIKeyAuth middleware for API key authentication (legacy)
func (m *AuthMiddleware) APIKeyAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		startTime := time.Now()

		// Extract API key from header
		apiKey := c.GetHeader("X-API-Key")
		if apiKey == "" {
			// Try Authorization header as fallback
			authHeader := c.GetHeader("Authorization")
			if strings.HasPrefix(authHeader, "Bearer ") {
				apiKey = strings.TrimPrefix(authHeader, "Bearer ")
			}
		}

		if apiKey == "" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "API key required",
				"code":  "MISSING_API_KEY",
			})
			c.Abort()
			return
		}

		// Validate API key
		key, user, err := m.apiKeyManager.ValidateAPIKey(c.Request.Context(), apiKey)
		if err != nil {
			logger.FromContext(c.Request.Context()).Warn("API key validation failed", "error", err)
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "Invalid API key",
				"code":  "INVALID_API_KEY",
			})
			c.Abort()
			return
		}

		// Check rate limits
		if err := m.apiKeyManager.CheckRateLimit(c.Request.Context(), apiKey); err != nil {
			logger.FromContext(c.Request.Context()).Warn("Rate limit exceeded", "error", err)
			c.JSON(http.StatusTooManyRequests, gin.H{
				"error": "Rate limit exceeded",
				"code":  "RATE_LIMIT_EXCEEDED",
			})
			c.Abort()
			return
		}

		// Store user context in Gin context
		c.Set("user_id", user.UserID)
		c.Set("api_key", key)
		c.Set("user", user)
		c.Set("permissions", key.Permissions)

		// Log usage after response
		c.Next()

		// Log usage
		responseTime := int(time.Since(startTime).Milliseconds())
		go func() {
			log := &models.APIKeyUsageLog{
				LogID:        generateLogID(),
				APIKey:       apiKey,
				UserID:       user.UserID,
				Endpoint:     c.Request.URL.Path,
				Method:       c.Request.Method,
				StatusCode:   c.Writer.Status(),
				ResponseTime: responseTime,
				IPAddress:    c.ClientIP(),
				UserAgent:    c.Request.UserAgent(),
				CreatedAt:    time.Now(),
			}
			m.apiKeyManager.LogUsage(c.Request.Context(), log)
		}()
	}
}

// RequirePermission middleware for permission-based access control
func (m *AuthMiddleware) RequirePermission(permission string) gin.HandlerFunc {
	return func(c *gin.Context) {
		permissions, exists := c.Get("permissions")
		if !exists {
			c.JSON(http.StatusForbidden, gin.H{
				"error": "Permission check failed",
				"code":  "PERMISSION_CHECK_FAILED",
			})
			c.Abort()
			return
		}

		perms, ok := permissions.(*models.APIKeyPermissions)
		if !ok {
			c.JSON(http.StatusForbidden, gin.H{
				"error": "Invalid permissions",
				"code":  "INVALID_PERMISSIONS",
			})
			c.Abort()
			return
		}

		// Check specific permission
		hasPermission := false
		switch permission {
		case "admin_access":
			hasPermission = perms.AdminAccess
		case "chat_sessions":
			hasPermission = perms.ChatSessions
		case "code_review":
			hasPermission = perms.CodeReview
		case "menu_generation":
			hasPermission = perms.MenuGeneration
		case "hotel_management":
			hasPermission = perms.HotelManagement
		case "read_only":
			hasPermission = perms.ReadOnly
		}

		if !hasPermission {
			c.JSON(http.StatusForbidden, gin.H{
				"error": fmt.Sprintf("%s access required", permission),
				"code":  strings.ToUpper(permission) + "_ACCESS_REQUIRED",
			})
			c.Abort()
			return
		}

		c.Next()
	}
}

// RequireAnyPermission middleware for requiring any of multiple permissions
func (m *AuthMiddleware) RequireAnyPermission(permissions ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		userPermissions, exists := c.Get("permissions")
		if !exists {
			c.JSON(http.StatusForbidden, gin.H{
				"error": "Permission check failed",
				"code":  "PERMISSION_CHECK_FAILED",
			})
			c.Abort()
			return
		}

		perms, ok := userPermissions.(*models.APIKeyPermissions)
		if !ok {
			c.JSON(http.StatusForbidden, gin.H{
				"error": "Invalid permissions",
				"code":  "INVALID_PERMISSIONS",
			})
			c.Abort()
			return
		}

		// Check if user has any of the required permissions
		hasAnyPermission := false
		for _, permission := range permissions {
			switch permission {
			case "admin_access":
				if perms.AdminAccess {
					hasAnyPermission = true
					break
				}
			case "chat_sessions":
				if perms.ChatSessions {
					hasAnyPermission = true
					break
				}
			case "code_review":
				if perms.CodeReview {
					hasAnyPermission = true
					break
				}
			case "menu_generation":
				if perms.MenuGeneration {
					hasAnyPermission = true
					break
				}
			case "hotel_management":
				if perms.HotelManagement {
					hasAnyPermission = true
					break
				}
			case "read_only":
				if perms.ReadOnly {
					hasAnyPermission = true
					break
				}
			}
		}

		if !hasAnyPermission {
			c.JSON(http.StatusForbidden, gin.H{
				"error": fmt.Sprintf("One of the following permissions required: %s", strings.Join(permissions, ", ")),
				"code":  "PERMISSION_REQUIRED",
			})
			c.Abort()
			return
		}

		c.Next()
	}
}

// OptionalAuth middleware for optional authentication
func (m *AuthMiddleware) OptionalAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Extract token from Authorization Bearer header first
		authHeader := c.GetHeader("Authorization")
		var apiKey string
		
		if strings.HasPrefix(authHeader, "Bearer ") {
			apiKey = strings.TrimPrefix(authHeader, "Bearer ")
		} else {
			// Fallback to X-API-Key header
			apiKey = c.GetHeader("X-API-Key")
		}

		if apiKey != "" {
			// Validate API key if provided
			key, user, err := m.apiKeyManager.ValidateAPIKey(c.Request.Context(), apiKey)
			if err == nil && key != nil && user != nil {
				// Store user context if valid
				c.Set("user_id", user.UserID)
				c.Set("api_key", key)
				c.Set("user", user)
				c.Set("permissions", key.Permissions)
			}
		}

		c.Next()
	}
}

// GetUserFromContext gets the user from the Gin context
func GetUserFromContext(c *gin.Context) (*models.User, bool) {
	user, exists := c.Get("user")
	if !exists {
		return nil, false
	}

	userModel, ok := user.(*models.User)
	return userModel, ok
}

// GetAPIKeyFromContext gets the API key from the Gin context
func GetAPIKeyFromContext(c *gin.Context) (*models.APIKey, bool) {
	apiKey, exists := c.Get("api_key")
	if !exists {
		return nil, false
	}

	keyModel, ok := apiKey.(*models.APIKey)
	return keyModel, ok
}

// GetUserIDFromContext gets the user ID from the Gin context
func GetUserIDFromContext(c *gin.Context) (string, bool) {
	userID, exists := c.Get("user_id")
	if !exists {
		return "", false
	}

	userIDStr, ok := userID.(string)
	return userIDStr, ok
}

// generateLogID generates a unique log ID
func generateLogID() string {
	return "log_" + time.Now().Format("20060102150405") + "_" + randomString(8)
}

// randomString generates a random string of specified length
func randomString(length int) string {
	const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	b := make([]byte, length)
	for i := range b {
		b[i] = charset[time.Now().UnixNano()%int64(len(charset))]
	}
	return string(b)
}
