# API Key Implementation Plan - Q-MAW

## 🎯 **Implementation Roadmap**

### **Phase 1: Database Schema & Models (Week 1)**

#### **1.1 Database Migration**
```sql
-- migrations/002_api_key_authentication.sql
-- Add API key authentication tables

-- API Keys table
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

-- API Key Usage Logs table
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

-- Indexes for performance
CREATE INDEX idx_api_keys_key ON api_keys(api_key);
CREATE INDEX idx_api_keys_user_id ON api_keys(user_id);
CREATE INDEX idx_api_keys_active ON api_keys(is_active);
CREATE INDEX idx_api_keys_environment ON api_keys(environment);
CREATE INDEX idx_usage_logs_api_key ON api_key_usage_logs(api_key);
CREATE INDEX idx_usage_logs_user_id ON api_key_usage_logs(user_id);
CREATE INDEX idx_usage_logs_created_at ON api_key_usage_logs(created_at);
CREATE INDEX idx_usage_logs_endpoint ON api_key_usage_logs(endpoint);
```

#### **1.2 Go Models**
```go
// internal/models/api_key.go
package models

import (
    "time"
)

type APIKey struct {
    KeyID            string                 `db:"key_id" json:"key_id"`
    UserID           string                 `db:"user_id" json:"user_id"`
    APIKey           string                 `db:"api_key" json:"api_key"`
    KeyName          string                 `db:"key_name" json:"key_name"`
    Environment      string                 `db:"environment" json:"environment"`
    Permissions      *APIKeyPermissions     `db:"permissions" json:"permissions"`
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

// Request/Response models
type CreateAPIKeyRequest struct {
    UserID      string              `json:"user_id" binding:"required"`
    KeyName     string              `json:"key_name" binding:"required"`
    Environment string              `json:"environment"`
    Permissions *APIKeyPermissions  `json:"permissions"`
}

type UpdateAPIKeyRequest struct {
    KeyName     string              `json:"key_name"`
    Permissions *APIKeyPermissions  `json:"permissions"`
    IsActive    *bool               `json:"is_active"`
    ExpiresAt   *time.Time          `json:"expires_at"`
}

type APIKeyResponse struct {
    KeyID      string    `json:"key_id"`
    APIKey     string    `json:"api_key"`
    KeyName    string    `json:"key_name"`
    UserID     string    `json:"user_id"`
    Environment string   `json:"environment"`
    CreatedAt  time.Time `json:"created_at"`
}
```

### **Phase 2: Database Layer Enhancement (Week 2)**

#### **2.1 Update Database Interface**
```go
// internal/database/api_key.go
package database

import (
    "context"
    "time"
    "q-maw/internal/models"
)

type APIKeyDatabase interface {
    // API Key CRUD
    CreateAPIKey(ctx context.Context, key *models.APIKey) error
    GetAPIKeyByID(ctx context.Context, keyID string) (*models.APIKey, error)
    GetAPIKeyByKey(ctx context.Context, apiKey string) (*models.APIKey, error)
    ListAPIKeys(ctx context.Context, userID, environment string) ([]*models.APIKey, error)
    UpdateAPIKey(ctx context.Context, key *models.APIKey) error
    DeleteAPIKey(ctx context.Context, keyID string) error
    
    // Usage tracking
    LogAPIKeyUsage(ctx context.Context, log *models.APIKeyUsageLog) error
    GetAPIKeyUsageCount(ctx context.Context, apiKey string, since time.Time) (int, error)
    GetAPIKeyUsageStats(ctx context.Context, apiKey string, days int) (*models.APIKeyUsageStats, error)
}

// Add to existing Database struct
func (d *Database) CreateAPIKey(ctx context.Context, key *models.APIKey) error {
    query := `
        INSERT INTO api_keys (user_id, api_key, key_name, environment, permissions, 
                             rate_limit_per_hour, rate_limit_per_day, is_active, expires_at)
        VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
        RETURNING key_id, created_at, updated_at
    `
    
    permissionsJSON, err := json.Marshal(key.Permissions)
    if err != nil {
        return err
    }
    
    return d.db.QueryRowContext(ctx, query,
        key.UserID, key.APIKey, key.KeyName, key.Environment, permissionsJSON,
        key.RateLimitPerHour, key.RateLimitPerDay, key.IsActive, key.ExpiresAt,
    ).Scan(&key.KeyID, &key.CreatedAt, &key.UpdatedAt)
}

func (d *Database) GetAPIKeyByKey(ctx context.Context, apiKey string) (*models.APIKey, error) {
    query := `
        SELECT key_id, user_id, api_key, key_name, environment, permissions,
               rate_limit_per_hour, rate_limit_per_day, is_active, expires_at,
               last_used_at, created_at, updated_at
        FROM api_keys
        WHERE api_key = $1
    `
    
    var key models.APIKey
    var permissionsJSON []byte
    
    err := d.db.QueryRowContext(ctx, query, apiKey).Scan(
        &key.KeyID, &key.UserID, &key.APIKey, &key.KeyName, &key.Environment,
        &permissionsJSON, &key.RateLimitPerHour, &key.RateLimitPerDay,
        &key.IsActive, &key.ExpiresAt, &key.LastUsedAt, &key.CreatedAt, &key.UpdatedAt,
    )
    
    if err != nil {
        return nil, err
    }
    
    // Unmarshal permissions
    if err := json.Unmarshal(permissionsJSON, &key.Permissions); err != nil {
        return nil, err
    }
    
    return &key, nil
}

func (d *Database) LogAPIKeyUsage(ctx context.Context, log *models.APIKeyUsageLog) error {
    query := `
        INSERT INTO api_key_usage_logs (api_key, user_id, endpoint, method, status_code,
                                       response_time_ms, ip_address, user_agent)
        VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
        RETURNING log_id, created_at
    `
    
    return d.db.QueryRowContext(ctx, query,
        log.APIKey, log.UserID, log.Endpoint, log.Method, log.StatusCode,
        log.ResponseTime, log.IPAddress, log.UserAgent,
    ).Scan(&log.LogID, &log.CreatedAt)
}

func (d *Database) GetAPIKeyUsageCount(ctx context.Context, apiKey string, since time.Time) (int, error) {
    query := `
        SELECT COUNT(*)
        FROM api_key_usage_logs
        WHERE api_key = $1 AND created_at >= $2
    `
    
    var count int
    err := d.db.QueryRowContext(ctx, query, apiKey, since).Scan(&count)
    return count, err
}
```

### **Phase 3: Authentication Service (Week 3)**

#### **3.1 API Key Manager**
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
    db     database.APIKeyDatabase
    logger *logrus.Logger
}

func NewAPIKeyManager(db database.APIKeyDatabase, logger *logrus.Logger) *APIKeyManager {
    return &APIKeyManager{
        db:     db,
        logger: logger,
    }
}

func (m *APIKeyManager) GenerateAPIKey(ctx context.Context, req *models.CreateAPIKeyRequest) (*models.APIKey, error) {
    // Generate random string
    randomBytes := make([]byte, 6)
    if _, err := rand.Read(randomBytes); err != nil {
        return nil, err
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
        return nil, err
    }
    
    logger.FromContext(ctx).Info("API key generated",
        "user_id", req.UserID,
        "key_name", req.KeyName,
        "environment", req.Environment,
        "api_key", apiKey,
    )
    
    return key, nil
}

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
    now := time.Now()
    key.LastUsedAt = &now
    if err := m.db.UpdateAPIKey(ctx, key); err != nil {
        logger.FromContext(ctx).Warnf("Failed to update API key last used: %v", err)
    }
    
    return key, user, nil
}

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
```

#### **3.2 Authentication Middleware**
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
        
        // Log usage after response
        c.Next()
        
        // Log usage
        responseTime := int(time.Since(startTime).Milliseconds())
        go func() {
            log := &models.APIKeyUsageLog{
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

### **Phase 4: Server Integration (Week 4)**

#### **4.1 Updated Server Configuration**
```go
// internal/server/server.go - Enhanced with authentication
type Server struct {
    config        *config.Config
    genkit        *genkit.Genkit
    Router        *gin.Engine
    sseManager    *streaming.SSEManager
    apiKeyManager *auth.APIKeyManager
    authMiddleware *middleware.AuthMiddleware
}

func New(cfg *config.Config, g *genkit.Genkit) *Server {
    // Initialize API key manager
    apiKeyManager := auth.NewAPIKeyManager(database, logger)
    authMiddleware := middleware.NewAuthMiddleware(apiKeyManager, logger)
    
    s := &Server{
        config:        cfg,
        genkit:        g,
        Router:        gin.Default(),
        sseManager:    streaming.NewSSEManager(context.Background()),
        apiKeyManager: apiKeyManager,
        authMiddleware: authMiddleware,
    }
    
    s.setupRoutes()
    return s
}

func (s *Server) setupRoutes() {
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

#### **4.2 API Key Management Handlers**
```go
// internal/server/api_key_handlers.go
func (s *Server) createAPIKeyHandler(c *gin.Context) {
    var req models.CreateAPIKeyRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }
    
    // Create API key
    key, err := s.apiKeyManager.GenerateAPIKey(c.Request.Context(), &req)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    
    c.JSON(http.StatusCreated, models.APIKeyResponse{
        KeyID:      key.KeyID,
        APIKey:     key.APIKey,
        KeyName:    key.KeyName,
        UserID:     key.UserID,
        Environment: key.Environment,
        CreatedAt:  key.CreatedAt,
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

func (s *Server) getCurrentUserHandler(c *gin.Context) {
    user, exists := c.Get("user")
    if !exists {
        c.JSON(http.StatusUnauthorized, gin.H{"error": "User not found"})
        return
    }
    
    c.JSON(http.StatusOK, user)
}
```

### **Phase 5: Testing & Deployment (Week 5)**

#### **5.1 Unit Tests**
```go
// tests/auth_test.go
func TestAPIKeyManager_GenerateAPIKey(t *testing.T) {
    // Test API key generation
}

func TestAPIKeyManager_ValidateAPIKey(t *testing.T) {
    // Test API key validation
}

func TestAuthMiddleware_APIKeyAuth(t *testing.T) {
    // Test authentication middleware
}

func TestAuthMiddleware_RequirePermission(t *testing.T) {
    // Test permission checking
}
```

#### **5.2 Integration Tests**
```go
// tests/integration/api_key_test.go
func TestAPIKeyFlow(t *testing.T) {
    // Test complete API key flow
    // 1. Create user
    // 2. Generate API key
    // 3. Use API key for authentication
    // 4. Test rate limiting
    // 5. Test permissions
}
```

#### **5.3 Environment Configuration**
```bash
# .env
QMAW_API_KEY_SECRET=your-secret-key-here
QMAW_TOKEN_EXPIRY=24h
QMAW_RATE_LIMIT_ENABLED=true
QMAW_DEFAULT_RATE_LIMIT_PER_HOUR=1000
QMAW_DEFAULT_RATE_LIMIT_PER_DAY=10000
```

## 🚀 **Usage Examples**

### **1. Create Admin User and API Key**
```bash
# First, create a user
curl -X POST http://localhost:9005/api/v1/users \
  -H "Content-Type: application/json" \
  -d '{
    "email": "admin@example.com",
    "name": "Admin User",
    "preferences": {}
  }'

# Then create admin API key (this would need to be done via database or special endpoint)
# For now, we'll assume we have an admin key: qmw_admin_123_abc123def456
```

### **2. Create User API Key**
```bash
curl -X POST http://localhost:9005/api/v1/admin/api-keys \
  -H "X-API-Key: qmw_admin_123_abc123def456" \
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

### **3. Use API Key for Chat**
```bash
curl -X POST http://localhost:9005/api/v1/agent/chat/send \
  -H "X-API-Key: qmw_dev_usr_123_abc123def456" \
  -H "Content-Type: application/json" \
  -d '{
    "message": "What vegetarian options do you have?",
    "chat_id": "chat_456"
  }'
```

### **4. Use API Key for Code Review**
```bash
curl -X POST http://localhost:9005/api/v1/agent/code-review \
  -H "X-API-Key: qmw_dev_usr_123_abc123def456" \
  -H "Content-Type: application/json" \
  -d '{
    "code": "function test() { return 'hello'; }",
    "language": "javascript"
  }'
```

## 📊 **Benefits of This Implementation**

### **1. Security**
- **Unique API Keys** - Each user has their own secure key
- **Rate Limiting** - Prevents abuse and ensures fair usage
- **Permission Control** - Granular access control per feature
- **Audit Trail** - Complete usage logging for security

### **2. Multi-Tenancy**
- **User Isolation** - Each user's data is completely isolated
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

This API key authentication system will make Q-MAW secure, scalable, and production-ready! 🚀
