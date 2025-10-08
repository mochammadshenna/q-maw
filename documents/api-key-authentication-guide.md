# API Key Authentication & Authorization Guide for Q-MAW

## 🎯 **Overview**

This document outlines the implementation of API key-based authentication and authorization for Q-MAW, transforming it into a secure, multi-tenant system where each user has their own API key for accessing the AI agent functionality.

## 🔐 **Authentication Architecture**

### **Current State vs Target State**

#### **Current (No Authentication)**
```
User → HTTP API → Database Query → AI Response
```

#### **Target (API Key Authentication)**
```
User → HTTP API → API Key Validation → User Context → Database Query → AI Response
```

## 🏗️ **API Key System Design**

### **1. API Key Structure**

#### **API Key Format**
```
qmw_<environment>_<user_id>_<random_string>
Examples:
- qmw_dev_usr_123_abc123def456
- qmw_prod_usr_456_xyz789uvw012
- qmw_staging_usr_789_mno345pqr678
```

#### **API Key Components**
- **Prefix**: `qmw_` (Q-MAW identifier)
- **Environment**: `dev`, `staging`, `prod`
- **User ID**: Encoded user identifier
- **Random String**: 12-character random string for security

### **2. Database Schema Enhancement**

#### **API Keys Table**
```sql
CREATE TABLE api_keys (
    key_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID REFERENCES users(user_id) ON DELETE CASCADE,
    api_key TEXT UNIQUE NOT NULL,
    key_name TEXT NOT NULL,
    environment TEXT NOT NULL DEFAULT 'dev',
    permissions JSONB DEFAULT '{}',
    rate_limit_per_hour INTEGER DEFAULT 1000,
    rate_limit_per_day INTEGER DEFAULT 10000,
    is_active BOOLEAN DEFAULT true,
    expires_at TIMESTAMP,
    last_used_at TIMESTAMP,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- Indexes for performance
CREATE INDEX idx_api_keys_key ON api_keys(api_key);
CREATE INDEX idx_api_keys_user_id ON api_keys(user_id);
CREATE INDEX idx_api_keys_active ON api_keys(is_active);
CREATE INDEX idx_api_keys_environment ON api_keys(environment);
```

#### **API Key Usage Logs Table**
```sql
CREATE TABLE api_key_usage_logs (
    log_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    api_key TEXT REFERENCES api_keys(api_key) ON DELETE CASCADE,
    user_id UUID REFERENCES users(user_id) ON DELETE CASCADE,
    endpoint TEXT NOT NULL,
    method TEXT NOT NULL,
    status_code INTEGER NOT NULL,
    response_time_ms INTEGER,
    ip_address INET,
    user_agent TEXT,
    created_at TIMESTAMP DEFAULT NOW()
);

-- Indexes for analytics
CREATE INDEX idx_usage_logs_api_key ON api_key_usage_logs(api_key);
CREATE INDEX idx_usage_logs_user_id ON api_key_usage_logs(user_id);
CREATE INDEX idx_usage_logs_created_at ON api_key_usage_logs(created_at);
CREATE INDEX idx_usage_logs_endpoint ON api_key_usage_logs(endpoint);
```

### **3. Go Models for API Key System**

#### **API Key Model**
```go
// internal/models/api_key.go
package models

import (
    "time"
    "github.com/lib/pq"
)

type APIKey struct {
    KeyID            string                 `db:"key_id" json:"key_id"`
    UserID           string                 `db:"user_id" json:"user_id"`
    APIKey           string                 `db:"api_key" json:"api_key"`
    KeyName          string                 `db:"key_name" json:"key_name"`
    Environment      string                 `db:"environment" json:"environment"`
    Permissions      map[string]interface{} `db:"permissions" json:"permissions"`
    RateLimitPerHour int                    `db:"rate_limit_per_hour" json:"rate_limit_per_hour"`
    RateLimitPerDay  int                    `db:"rate_limit_per_day" json:"rate_limit_per_day"`
    IsActive         bool                   `db:"is_active" json:"is_active"`
    ExpiresAt        *time.Time             `db:"expires_at" json:"expires_at"`
    LastUsedAt       *time.Time             `db:"last_used_at" json:"last_used_at"`
    CreatedAt        time.Time              `db:"created_at" json:"created_at"`
    UpdatedAt        time.Time              `db:"updated_at" json:"updated_at"`
}

type APIKeyPermissions struct {
    Flows            []string `json:"flows"`            // Allowed flows
    ChatSessions     bool     `json:"chat_sessions"`    // Can create chat sessions
    CodeReview       bool     `json:"code_review"`      // Can use code review
    MenuGeneration   bool     `json:"menu_generation"`  // Can generate menus
    HotelManagement  bool     `json:"hotel_management"` // Can manage hotel data
    AdminAccess      bool     `json:"admin_access"`     // Admin privileges
    ReadOnly         bool     `json:"read_only"`        // Read-only access
}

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
```

### **4. API Key Service**

#### **API Key Manager**
```go
// internal/auth/api_key_manager.go
package auth

import (
    "context"
    "crypto/rand"
    "encoding/hex"
    "fmt"
    "strings"
    "time"
    "q-maw/internal/models"
    "q-maw/internal/database"
    "github.com/firebase/genkit/go/core/logger"
)

type APIKeyManager struct {
    db     database.AIAgentDatabase
    logger *logrus.Logger
}

func NewAPIKeyManager(db database.AIAgentDatabase, logger *logrus.Logger) *APIKeyManager {
    return &APIKeyManager{
        db:     db,
        logger: logger,
    }
}

// GenerateAPIKey creates a new API key for a user
func (m *APIKeyManager) GenerateAPIKey(ctx context.Context, userID, keyName, environment string, permissions *models.APIKeyPermissions) (*models.APIKey, error) {
    // Generate random string
    randomBytes := make([]byte, 6)
    if _, err := rand.Read(randomBytes); err != nil {
        return nil, err
    }
    randomString := hex.EncodeToString(randomBytes)
    
    // Create API key
    apiKey := fmt.Sprintf("qmw_%s_%s_%s", environment, userID[:8], randomString)
    
    // Create API key record
    key := &models.APIKey{
        UserID:           userID,
        APIKey:           apiKey,
        KeyName:          keyName,
        Environment:      environment,
        Permissions:      permissions,
        RateLimitPerHour: 1000,
        RateLimitPerDay:  10000,
        IsActive:         true,
        CreatedAt:        time.Now(),
        UpdatedAt:        time.Now(),
    }
    
    if err := m.db.CreateAPIKey(ctx, key); err != nil {
        return nil, err
    }
    
    logger.FromContext(ctx).Info("API key generated",
        "user_id", userID,
        "key_name", keyName,
        "environment", environment,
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
        return nil, nil, err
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
        return nil, nil, err
    }
    
    if user == nil {
        return nil, nil, fmt.Errorf("user not found")
    }
    
    // Update last used timestamp
    key.LastUsedAt = &time.Time{}
    *key.LastUsedAt = time.Now()
    if err := m.db.UpdateAPIKey(ctx, key); err != nil {
        logger.FromContext(ctx).Warnf("Failed to update API key last used: %v", err)
    }
    
    return key, user, nil
}

// CheckRateLimit checks if the API key has exceeded rate limits
func (m *APIKeyManager) CheckRateLimit(ctx context.Context, apiKey string) error {
    // Get current usage for the hour
    hourlyUsage, err := m.db.GetAPIKeyUsageCount(ctx, apiKey, time.Now().Add(-1*time.Hour))
    if err != nil {
        return err
    }
    
    // Get current usage for the day
    dailyUsage, err := m.db.GetAPIKeyUsageCount(ctx, apiKey, time.Now().Add(-24*time.Hour))
    if err != nil {
        return err
    }
    
    // Get API key details
    key, err := m.db.GetAPIKeyByKey(ctx, apiKey)
    if err != nil {
        return err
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
```

### **5. Authentication Middleware**

#### **Gin Middleware for API Key Authentication**
```go
// internal/middleware/auth.go
package middleware

import (
    "net/http"
    "strings"
    "time"
    "q-maw/internal/auth"
    "q-maw/internal/models"
    "github.com/firebase/genkit/go/core/logger"
    "github.com/gin-gonic/gin"
)

type AuthMiddleware struct {
    apiKeyManager *auth.APIKeyManager
    logger        *logrus.Logger
}

func NewAuthMiddleware(apiKeyManager *auth.APIKeyManager, logger *logrus.Logger) *AuthMiddleware {
    return &AuthMiddleware{
        apiKeyManager: apiKeyManager,
        logger:        logger,
    }
}

// APIKeyAuth middleware for API key authentication
func (m *AuthMiddleware) APIKeyAuth() gin.HandlerFunc {
    return func(c *gin.Context) {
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
            m.logger.Warnf(c.Request.Context(), "API key validation failed: %v", err)
            c.JSON(http.StatusUnauthorized, gin.H{
                "error": "Invalid API key",
                "code":  "INVALID_API_KEY",
            })
            c.Abort()
            return
        }
        
        // Check rate limits
        if err := m.apiKeyManager.CheckRateLimit(c.Request.Context(), apiKey); err != nil {
            m.logger.Warnf(c.Request.Context(), "Rate limit exceeded: %v", err)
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
        
        // Log usage
        go func() {
            log := &models.APIKeyUsageLog{
                APIKey:       apiKey,
                UserID:       user.UserID,
                Endpoint:     c.Request.URL.Path,
                Method:       c.Request.Method,
                StatusCode:   200, // Will be updated after response
                ResponseTime: 0,   // Will be updated after response
                IPAddress:    c.ClientIP(),
                UserAgent:    c.Request.UserAgent(),
                CreatedAt:    time.Now(),
            }
            m.apiKeyManager.LogUsage(c.Request.Context(), log)
        }()
        
        c.Next()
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
        switch permission {
        case "admin_access":
            if !perms.AdminAccess {
                c.JSON(http.StatusForbidden, gin.H{
                    "error": "Admin access required",
                    "code":  "ADMIN_ACCESS_REQUIRED",
                })
                c.Abort()
                return
            }
        case "chat_sessions":
            if !perms.ChatSessions {
                c.JSON(http.StatusForbidden, gin.H{
                    "error": "Chat session access required",
                    "code":  "CHAT_SESSION_ACCESS_REQUIRED",
                })
                c.Abort()
                return
            }
        case "code_review":
            if !perms.CodeReview {
                c.JSON(http.StatusForbidden, gin.H{
                    "error": "Code review access required",
                    "code":  "CODE_REVIEW_ACCESS_REQUIRED",
                })
                c.Abort()
                return
            }
        case "menu_generation":
            if !perms.MenuGeneration {
                c.JSON(http.StatusForbidden, gin.H{
                    "error": "Menu generation access required",
                    "code":  "MENU_GENERATION_ACCESS_REQUIRED",
                })
                c.Abort()
                return
            }
        case "hotel_management":
            if !perms.HotelManagement {
                c.JSON(http.StatusForbidden, gin.H{
                    "error": "Hotel management access required",
                    "code":  "HOTEL_MANAGEMENT_ACCESS_REQUIRED",
                })
                c.Abort()
                return
            }
        }
        
        c.Next()
    }
}
```

### **6. Enhanced Server Routes with Authentication**

#### **Updated Server Configuration**
```go
// internal/server/server.go - Enhanced with authentication
func (s *Server) setupRoutes() {
    // Add CORS middleware
    s.Router.Use(func(c *gin.Context) {
        c.Header("Access-Control-Allow-Origin", "*")
        c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
        c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization, X-API-Key")
        
        if c.Request.Method == "OPTIONS" {
            c.AbortWithStatus(204)
            return
        }
        
        c.Next()
    })
    
    // Public routes (no authentication required)
    s.Router.GET("/health", s.healthHandler)
    s.Router.GET("/", s.rootHandler)
    
    // API key management routes (admin only)
    admin := s.Router.Group("/api/v1/admin")
    admin.Use(s.authMiddleware.APIKeyAuth())
    admin.Use(s.authMiddleware.RequirePermission("admin_access"))
    {
        admin.POST("/api-keys", s.createAPIKeyHandler)
        admin.GET("/api-keys", s.listAPIKeysHandler)
        admin.GET("/api-keys/:key_id", s.getAPIKeyHandler)
        admin.PUT("/api-keys/:key_id", s.updateAPIKeyHandler)
        admin.DELETE("/api-keys/:key_id", s.deleteAPIKeyHandler)
        admin.GET("/usage-stats", s.getUsageStatsHandler)
    }
    
    // User management routes (authenticated users)
    users := s.Router.Group("/api/v1/users")
    users.Use(s.authMiddleware.APIKeyAuth())
    {
        users.GET("/me", s.getCurrentUserHandler)
        users.PUT("/me", s.updateCurrentUserHandler)
        users.PUT("/preferences", s.updatePreferencesHandler)
        users.GET("/api-keys", s.getUserAPIKeysHandler)
    }
    
    // AI Agent routes (authenticated users with appropriate permissions)
    agent := s.Router.Group("/api/v1/agent")
    agent.Use(s.authMiddleware.APIKeyAuth())
    {
        // Chat management
        agent.POST("/chat/start", s.authMiddleware.RequirePermission("chat_sessions"), s.startChatHandler)
        agent.POST("/chat/send", s.authMiddleware.RequirePermission("chat_sessions"), s.sendMessageHandler)
        agent.GET("/chat/history/:chat_id", s.authMiddleware.RequirePermission("chat_sessions"), s.getChatHistoryHandler)
        
        // Code review
        agent.POST("/code-review", s.authMiddleware.RequirePermission("code_review"), s.codeReviewHandler)
        
        // Menu generation
        agent.POST("/menu/generate", s.authMiddleware.RequirePermission("menu_generation"), s.menuGenerateHandler)
        
        // Hotel management
        agent.POST("/hotel/query", s.authMiddleware.RequirePermission("hotel_management"), s.hotelQueryHandler)
    }
    
    // Existing flow routes (authenticated users)
    flows := s.Router.Group("/api/v1/flows")
    flows.Use(s.authMiddleware.APIKeyAuth())
    {
        flows.POST("/:flow_name", s.flowHandler)
    }
    
    // SSE endpoint (authenticated users)
    s.Router.GET("/sse", s.authMiddleware.APIKeyAuth(), s.sseManager.HandleSSE)
    s.Router.GET("/sse/stats", s.authMiddleware.APIKeyAuth(), s.sseStatsHandler)
}
```

### **7. API Key Management Handlers**

#### **API Key CRUD Operations**
```go
// internal/server/api_key_handlers.go
func (s *Server) createAPIKeyHandler(c *gin.Context) {
    var req CreateAPIKeyRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }
    
    // Create API key
    key, err := s.apiKeyManager.GenerateAPIKey(c.Request.Context(), req.UserID, req.KeyName, req.Environment, req.Permissions)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    
    c.JSON(http.StatusCreated, gin.H{
        "key_id":    key.KeyID,
        "api_key":   key.APIKey,
        "key_name":  key.KeyName,
        "user_id":   key.UserID,
        "created_at": key.CreatedAt,
    })
}

func (s *Server) listAPIKeysHandler(c *gin.Context) {
    userID := c.Query("user_id")
    environment := c.Query("environment")
    
    keys, err := s.apiKeyManager.ListAPIKeys(c.Request.Context(), userID, environment)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    
    c.JSON(http.StatusOK, gin.H{
        "api_keys": keys,
        "count":    len(keys),
    })
}

func (s *Server) getAPIKeyHandler(c *gin.Context) {
    keyID := c.Param("key_id")
    
    key, err := s.apiKeyManager.GetAPIKeyByID(c.Request.Context(), keyID)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    
    if key == nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "API key not found"})
        return
    }
    
    c.JSON(http.StatusOK, key)
}

func (s *Server) updateAPIKeyHandler(c *gin.Context) {
    keyID := c.Param("key_id")
    
    var req UpdateAPIKeyRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }
    
    key, err := s.apiKeyManager.UpdateAPIKey(c.Request.Context(), keyID, &req)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    
    c.JSON(http.StatusOK, key)
}

func (s *Server) deleteAPIKeyHandler(c *gin.Context) {
    keyID := c.Param("key_id")
    
    if err := s.apiKeyManager.DeleteAPIKey(c.Request.Context(), keyID); err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    
    c.JSON(http.StatusOK, gin.H{"message": "API key deleted successfully"})
}
```

### **8. Environment Configuration**

#### **Updated Config Structure**
```go
// internal/config/config.go
type Config struct {
    // Existing config...
    Auth AuthConfig `json:"auth"`
}

type AuthConfig struct {
    APIKeySecret     string        `json:"api_key_secret"`
    TokenExpiry      time.Duration `json:"token_expiry"`
    RateLimitEnabled bool          `json:"rate_limit_enabled"`
    DefaultRateLimit RateLimit     `json:"default_rate_limit"`
}

type RateLimit struct {
    PerHour int `json:"per_hour"`
    PerDay  int `json:"per_day"`
}
```

#### **Environment Variables**
```bash
# .env
QMAW_API_KEY_SECRET=your-secret-key-here
QMAW_TOKEN_EXPIRY=24h
QMAW_RATE_LIMIT_ENABLED=true
QMAW_DEFAULT_RATE_LIMIT_PER_HOUR=1000
QMAW_DEFAULT_RATE_LIMIT_PER_DAY=10000
```

## 🚀 **Usage Examples**

### **1. Creating an API Key**
```bash
curl -X POST http://localhost:9005/api/v1/admin/api-keys \
  -H "X-API-Key: qmw_admin_key_here" \
  -H "Content-Type: application/json" \
  -d '{
    "user_id": "user_123",
    "key_name": "My App Key",
    "environment": "dev",
    "permissions": {
      "chat_sessions": true,
      "code_review": true,
      "menu_generation": false,
      "hotel_management": false,
      "admin_access": false,
      "read_only": false
    }
  }'
```

### **2. Using API Key for Chat**
```bash
curl -X POST http://localhost:9005/api/v1/agent/chat/send \
  -H "X-API-Key: qmw_dev_usr_123_abc123def456" \
  -H "Content-Type: application/json" \
  -d '{
    "message": "What vegetarian options do you have?",
    "chat_id": "chat_456"
  }'
```

### **3. Using API Key for Code Review**
```bash
curl -X POST http://localhost:9005/api/v1/agent/code-review \
  -H "X-API-Key: qmw_dev_usr_123_abc123def456" \
  -H "Content-Type: application/json" \
  -d '{
    "code": "function test() { return 'hello'; }",
    "language": "javascript"
  }'
```

## 📊 **Benefits of API Key Authentication**

### **1. Security**
- **Unique Keys** - Each user has their own API key
- **Rate Limiting** - Prevents abuse and ensures fair usage
- **Permission Control** - Granular access control
- **Audit Trail** - Complete usage logging

### **2. Multi-Tenancy**
- **User Isolation** - Each user's data is isolated
- **Environment Separation** - Dev, staging, prod environments
- **Usage Tracking** - Per-user analytics and monitoring

### **3. Production Ready**
- **Scalability** - Can handle multiple users concurrently
- **Monitoring** - Usage statistics and performance metrics
- **Compliance** - Audit logs for security compliance

### **4. Developer Experience**
- **Simple Integration** - Just add X-API-Key header
- **Clear Permissions** - Know what each key can do
- **Easy Management** - Create, update, delete keys via API

## 🔧 **Implementation Steps**

### **Phase 1: Database Schema**
1. Create API keys and usage logs tables
2. Add indexes for performance
3. Create migration scripts

### **Phase 2: Core Services**
1. Implement APIKeyManager
2. Create authentication middleware
3. Add permission checking

### **Phase 3: API Integration**
1. Update server routes with authentication
2. Add API key management endpoints
3. Implement usage logging

### **Phase 4: Testing & Deployment**
1. Unit tests for authentication
2. Integration tests for API flows
3. Load testing with rate limits
4. Deploy with environment variables

This API key authentication system will make Q-MAW secure, scalable, and production-ready! 🚀
