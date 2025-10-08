# Phase 2 Implementation Guide for Q-MAW

## Overview

This comprehensive guide outlines the Phase 2 implementation roadmap for Q-MAW (AI-Powered Menu Management System), focusing on advanced features, scalability improvements, production readiness, and enhanced hospitality industry capabilities. All implementations will use `github.com/firebase/genkit/go/core/logger` for structured logging.

## Phase 2 Objectives

### 1. Core Objectives

- **Production Readiness:** Complete production deployment capabilities
- **Advanced AI Features:** Multi-model support and enhanced AI workflows
- **Scalability:** Horizontal scaling and performance optimization
- **Security Enhancement:** Comprehensive security and compliance features
- **Industry Integration:** Deep hospitality industry system integrations
- **Real-time Capabilities:** Live updates and streaming features

### 2. Success Metrics

- **Performance:** < 500ms response time for 95% of requests
- **Scalability:** Support for 10,000+ concurrent users
- **Reliability:** 99.9% uptime with automated failover
- **Security:** SOC 2 Type II compliance readiness
- **Integration:** 5+ major hospitality system integrations

## Phase 2 Feature Roadmap

### 1. Advanced AI Capabilities

#### Multi-Model AI Support

**Implementation Plan:**
```go
// internal/ai/manager.go - Multi-Model AI Manager
package ai

import (
    "context"
    "fmt"
    "sync"
    "time"

    "github.com/firebase/genkit/go/ai"
    "github.com/firebase/genkit/go/core/logger"
    "github.com/firebase/genkit/go/genkit"
)

type ModelProvider string

const (
    ProviderGoogleAI ModelProvider = "google-ai"
    ProviderOpenAI   ModelProvider = "openai"
    ProviderAnthropic ModelProvider = "anthropic"
    ProviderLocal    ModelProvider = "local"
)

type AIManager struct {
    providers map[ModelProvider]ai.Model
    config    *AIConfig
    metrics   *ModelMetrics
    mutex     sync.RWMutex
}

type ModelConfig struct {
    Provider     ModelProvider `json:"provider"`
    ModelName    string        `json:"model_name"`
    Priority     int           `json:"priority"`
    MaxTokens    int           `json:"max_tokens"`
    Temperature  float32       `json:"temperature"`
    Enabled      bool          `json:"enabled"`
    RateLimit    int           `json:"rate_limit"`
    CostPerToken float64       `json:"cost_per_token"`
}

func NewAIManager(ctx context.Context, config *AIConfig) *AIManager {
    logger.FromContext(ctx).Info("Initializing multi-model AI manager",
        "providers_count", len(config.Models),
    )

    manager := &AIManager{
        providers: make(map[ModelProvider]ai.Model),
        config:    config,
        metrics:   NewModelMetrics(),
    }

    // Initialize all configured models
    for _, modelConfig := range config.Models {
        if err := manager.initializeModel(ctx, modelConfig); err != nil {
            logger.FromContext(ctx).Error("Failed to initialize model",
                "provider", modelConfig.Provider,
                "model", modelConfig.ModelName,
                "error", err,
            )
        }
    }

    logger.FromContext(ctx).Info("AI manager initialized",
        "active_providers", len(manager.providers),
    )

    return manager
}

func (am *AIManager) Generate(ctx context.Context, request *GenerateRequest) (*GenerateResponse, error) {
    // Select optimal model based on request characteristics
    model, provider := am.selectOptimalModel(ctx, request)
    
    logger.FromContext(ctx).Info("Generating with selected model",
        "provider", provider,
        "request_type", request.Type,
        "estimated_tokens", request.EstimatedTokens,
    )

    start := time.Now()
    
    // Execute with fallback logic
    response, err := am.generateWithFallback(ctx, model, request)
    
    duration := time.Since(start)
    
    // Record metrics
    am.metrics.RecordGeneration(provider, duration, err == nil)
    
    if err != nil {
        logger.FromContext(ctx).Error("Generation failed",
            "provider", provider,
            "error", err,
            "duration_ms", duration.Milliseconds(),
        )
        return nil, fmt.Errorf("generation failed: %w", err)
    }

    logger.FromContext(ctx).Info("Generation completed",
        "provider", provider,
        "duration_ms", duration.Milliseconds(),
        "response_tokens", response.TokenCount,
    )

    return response, nil
}

func (am *AIManager) selectOptimalModel(ctx context.Context, request *GenerateRequest) (ai.Model, ModelProvider) {
    // Model selection logic based on:
    // 1. Request type and complexity
    // 2. Current model performance metrics
    // 3. Cost optimization
    // 4. Rate limiting status
    
    candidates := am.getAvailableModels(ctx, request)
    
    // Sort by priority and performance
    bestProvider := am.rankModels(ctx, candidates, request)
    
    logger.FromContext(ctx).Debug("Model selected",
        "selected_provider", bestProvider,
        "candidates_count", len(candidates),
        "selection_criteria", request.SelectionCriteria,
    )

    return am.providers[bestProvider], bestProvider
}
```

#### Enhanced RAG System

**Advanced Vector Search Implementation:**
```go
// internal/rag/enhanced.go - Enhanced RAG System
package rag

import (
    "context"
    "fmt"
    "time"

    "github.com/firebase/genkit/go/ai"
    "github.com/firebase/genkit/go/core/logger"
)

type EnhancedRAGSystem struct {
    vectorStore   VectorStore
    reranker      Reranker
    cacheManager  CacheManager
    config        *RAGConfig
}

type RAGConfig struct {
    MaxChunks        int     `json:"max_chunks"`
    SimilarityThreshold float64 `json:"similarity_threshold"`
    EnableReranking  bool    `json:"enable_reranking"`
    CacheTTL         time.Duration `json:"cache_ttl"`
    ChunkSize        int     `json:"chunk_size"`
    ChunkOverlap     int     `json:"chunk_overlap"`
}

func (rag *EnhancedRAGSystem) Retrieve(ctx context.Context, query string, options *RetrievalOptions) (*RetrievalResult, error) {
    logger.FromContext(ctx).Info("Starting enhanced RAG retrieval",
        "query_length", len(query),
        "max_chunks", options.MaxChunks,
        "enable_reranking", options.EnableReranking,
    )

    // Check cache first
    if cached := rag.cacheManager.Get(ctx, query); cached != nil {
        logger.FromContext(ctx).Info("RAG cache hit",
            "query_hash", hashQuery(query),
            "cached_chunks", len(cached.Chunks),
        )
        return cached, nil
    }

    // Generate query embedding
    embedding, err := rag.generateEmbedding(ctx, query)
    if err != nil {
        logger.FromContext(ctx).Error("Failed to generate query embedding",
            "error", err,
        )
        return nil, fmt.Errorf("embedding generation failed: %w", err)
    }

    // Perform vector search
    searchResults, err := rag.vectorStore.Search(ctx, embedding, &SearchOptions{
        Limit:     options.MaxChunks * 2, // Get more for reranking
        Threshold: rag.config.SimilarityThreshold,
    })
    if err != nil {
        logger.FromContext(ctx).Error("Vector search failed",
            "error", err,
        )
        return nil, fmt.Errorf("vector search failed: %w", err)
    }

    logger.FromContext(ctx).Debug("Vector search completed",
        "results_count", len(searchResults),
        "min_score", getMinScore(searchResults),
        "max_score", getMaxScore(searchResults),
    )

    // Apply reranking if enabled
    var finalChunks []*Chunk
    if options.EnableReranking && len(searchResults) > options.MaxChunks {
        rerankedResults, err := rag.reranker.Rerank(ctx, query, searchResults)
        if err != nil {
            logger.FromContext(ctx).Warn("Reranking failed, using original results",
                "error", err,
            )
            finalChunks = searchResults[:options.MaxChunks]
        } else {
            finalChunks = rerankedResults[:options.MaxChunks]
            logger.FromContext(ctx).Info("Reranking completed",
                "original_count", len(searchResults),
                "reranked_count", len(finalChunks),
            )
        }
    } else {
        if len(searchResults) > options.MaxChunks {
            finalChunks = searchResults[:options.MaxChunks]
        } else {
            finalChunks = searchResults
        }
    }

    result := &RetrievalResult{
        Query:     query,
        Chunks:    finalChunks,
        Timestamp: time.Now(),
        Metadata: map[string]interface{}{
            "total_searched": len(searchResults),
            "reranked":       options.EnableReranking,
            "cache_miss":     true,
        },
    }

    // Cache the result
    rag.cacheManager.Set(ctx, query, result, rag.config.CacheTTL)

    logger.FromContext(ctx).Info("RAG retrieval completed",
        "final_chunks", len(finalChunks),
        "total_tokens", calculateTokens(finalChunks),
    )

    return result, nil
}
```

### 2. Real-time Features

#### WebSocket Integration

**Real-time Updates Implementation:**
```go
// internal/realtime/websocket.go - WebSocket Manager
package realtime

import (
    "context"
    "encoding/json"
    "net/http"
    "sync"
    "time"

    "github.com/firebase/genkit/go/core/logger"
    "github.com/gorilla/websocket"
)

type WebSocketManager struct {
    clients    map[string]*Client
    broadcast  chan []byte
    register   chan *Client
    unregister chan *Client
    mutex      sync.RWMutex
}

type Client struct {
    ID       string
    Conn     *websocket.Conn
    Send     chan []byte
    UserID   string
    Channels []string
}

type Message struct {
    Type      string      `json:"type"`
    Channel   string      `json:"channel"`
    Data      interface{} `json:"data"`
    Timestamp time.Time   `json:"timestamp"`
    ClientID  string      `json:"client_id,omitempty"`
}

func NewWebSocketManager(ctx context.Context) *WebSocketManager {
    logger.FromContext(ctx).Info("Initializing WebSocket manager")

    manager := &WebSocketManager{
        clients:    make(map[string]*Client),
        broadcast:  make(chan []byte),
        register:   make(chan *Client),
        unregister: make(chan *Client),
    }

    go manager.run(ctx)

    logger.FromContext(ctx).Info("WebSocket manager started")
    return manager
}

func (wm *WebSocketManager) run(ctx context.Context) {
    ticker := time.NewTicker(54 * time.Second) // Ping interval
    defer ticker.Stop()

    for {
        select {
        case client := <-wm.register:
            wm.registerClient(ctx, client)

        case client := <-wm.unregister:
            wm.unregisterClient(ctx, client)

        case message := <-wm.broadcast:
            wm.broadcastMessage(ctx, message)

        case <-ticker.C:
            wm.pingClients(ctx)

        case <-ctx.Done():
            logger.FromContext(ctx).Info("WebSocket manager shutting down")
            return
        }
    }
}

func (wm *WebSocketManager) HandleWebSocket(w http.ResponseWriter, r *http.Request) {
    ctx := r.Context()
    
    logger.FromContext(ctx).Info("WebSocket connection attempt",
        "remote_addr", r.RemoteAddr,
        "user_agent", r.UserAgent(),
    )

    upgrader := websocket.Upgrader{
        CheckOrigin: func(r *http.Request) bool {
            // Implement origin checking for security
            return true // TODO: Implement proper origin validation
        },
    }

    conn, err := upgrader.Upgrade(w, r, nil)
    if err != nil {
        logger.FromContext(ctx).Error("WebSocket upgrade failed",
            "error", err,
            "remote_addr", r.RemoteAddr,
        )
        return
    }

    client := &Client{
        ID:       generateClientID(),
        Conn:     conn,
        Send:     make(chan []byte, 256),
        UserID:   getUserIDFromRequest(r),
        Channels: []string{"general"},
    }

    wm.register <- client

    // Start client goroutines
    go wm.writePump(ctx, client)
    go wm.readPump(ctx, client)
}

// Real-time menu updates
func (wm *WebSocketManager) BroadcastMenuUpdate(ctx context.Context, menuUpdate *MenuUpdate) {
    logger.FromContext(ctx).Info("Broadcasting menu update",
        "menu_id", menuUpdate.MenuID,
        "update_type", menuUpdate.Type,
        "affected_items", len(menuUpdate.Items),
    )

    message := Message{
        Type:      "menu_update",
        Channel:   "menu",
        Data:      menuUpdate,
        Timestamp: time.Now(),
    }

    data, err := json.Marshal(message)
    if err != nil {
        logger.FromContext(ctx).Error("Failed to marshal menu update",
            "error", err,
        )
        return
    }

    wm.broadcast <- data
}

// Real-time order status updates
func (wm *WebSocketManager) BroadcastOrderStatus(ctx context.Context, orderUpdate *OrderStatusUpdate) {
    logger.FromContext(ctx).Info("Broadcasting order status update",
        "order_id", orderUpdate.OrderID,
        "status", orderUpdate.Status,
        "table_number", orderUpdate.TableNumber,
    )

    message := Message{
        Type:      "order_status",
        Channel:   "orders",
        Data:      orderUpdate,
        Timestamp: time.Now(),
    }

    data, err := json.Marshal(message)
    if err != nil {
        logger.FromContext(ctx).Error("Failed to marshal order update",
            "error", err,
        )
        return
    }

    // Send to specific channels based on order context
    wm.broadcastToChannel(ctx, data, []string{"kitchen", "service", "management"})
}
```

#### Event Streaming

**Server-Sent Events Implementation:**
```go
// internal/streaming/sse.go - Server-Sent Events
package streaming

import (
    "context"
    "fmt"
    "net/http"
    "time"

    "github.com/firebase/genkit/go/core/logger"
    "github.com/gin-gonic/gin"
)

type SSEManager struct {
    clients   map[string]*SSEClient
    events    chan *SSEEvent
    newClient chan *SSEClient
    closeClient chan *SSEClient
}

type SSEClient struct {
    ID       string
    Channel  chan *SSEEvent
    Request  *http.Request
    Writer   gin.ResponseWriter
    Context  context.Context
    Cancel   context.CancelFunc
}

type SSEEvent struct {
    ID    string      `json:"id,omitempty"`
    Event string      `json:"event,omitempty"`
    Data  interface{} `json:"data"`
    Retry int         `json:"retry,omitempty"`
}

func NewSSEManager(ctx context.Context) *SSEManager {
    logger.FromContext(ctx).Info("Initializing SSE manager")

    manager := &SSEManager{
        clients:     make(map[string]*SSEClient),
        events:      make(chan *SSEEvent, 1000),
        newClient:   make(chan *SSEClient),
        closeClient: make(chan *SSEClient),
    }

    go manager.run(ctx)

    logger.FromContext(ctx).Info("SSE manager started")
    return manager
}

func (sm *SSEManager) HandleSSE(c *gin.Context) {
    ctx := c.Request.Context()
    
    logger.FromContext(ctx).Info("SSE connection request",
        "remote_addr", c.Request.RemoteAddr,
        "user_agent", c.Request.UserAgent(),
    )

    // Set SSE headers
    c.Header("Content-Type", "text/event-stream")
    c.Header("Cache-Control", "no-cache")
    c.Header("Connection", "keep-alive")
    c.Header("Access-Control-Allow-Origin", "*")

    clientCtx, cancel := context.WithCancel(ctx)
    
    client := &SSEClient{
        ID:      generateClientID(),
        Channel: make(chan *SSEEvent, 10),
        Request: c.Request,
        Writer:  c.Writer,
        Context: clientCtx,
        Cancel:  cancel,
    }

    sm.newClient <- client

    defer func() {
        sm.closeClient <- client
        cancel()
        logger.FromContext(ctx).Info("SSE client disconnected",
            "client_id", client.ID,
        )
    }()

    // Keep connection alive and send events
    for {
        select {
        case event := <-client.Channel:
            if err := sm.writeEvent(client, event); err != nil {
                logger.FromContext(ctx).Error("Failed to write SSE event",
                    "client_id", client.ID,
                    "error", err,
                )
                return
            }

        case <-clientCtx.Done():
            logger.FromContext(ctx).Info("SSE client context cancelled",
                "client_id", client.ID,
            )
            return

        case <-time.After(30 * time.Second):
            // Send keep-alive ping
            if err := sm.writeKeepAlive(client); err != nil {
                logger.FromContext(ctx).Error("Failed to send keep-alive",
                    "client_id", client.ID,
                    "error", err,
                )
                return
            }
        }
    }
}

// Stream AI generation progress
func (sm *SSEManager) StreamGenerationProgress(ctx context.Context, clientID string, progress *GenerationProgress) {
    logger.FromContext(ctx).Debug("Streaming generation progress",
        "client_id", clientID,
        "progress_percent", progress.Percent,
        "current_step", progress.CurrentStep,
    )

    event := &SSEEvent{
        ID:    fmt.Sprintf("gen_%d", time.Now().UnixNano()),
        Event: "generation_progress",
        Data:  progress,
    }

    sm.sendToClient(ctx, clientID, event)
}

// Stream menu analysis results
func (sm *SSEManager) StreamMenuAnalysis(ctx context.Context, clientID string, analysis *MenuAnalysisResult) {
    logger.FromContext(ctx).Info("Streaming menu analysis result",
        "client_id", clientID,
        "analysis_type", analysis.Type,
        "items_analyzed", len(analysis.Items),
    )

    event := &SSEEvent{
        ID:    fmt.Sprintf("analysis_%d", time.Now().UnixNano()),
        Event: "menu_analysis",
        Data:  analysis,
    }

    sm.sendToClient(ctx, clientID, event)
}
```

### 3. Advanced Security Features

#### Authentication and Authorization

**JWT-Based Authentication System:**
```go
// internal/auth/jwt.go - JWT Authentication
package auth

import (
    "context"
    "fmt"
    "time"

    "github.com/firebase/genkit/go/core/logger"
    "github.com/golang-jwt/jwt/v5"
)

type AuthManager struct {
    secretKey     []byte
    tokenExpiry   time.Duration
    refreshExpiry time.Duration
    userStore     UserStore
}

type Claims struct {
    UserID      string   `json:"user_id"`
    Email       string   `json:"email"`
    Roles       []string `json:"roles"`
    Permissions []string `json:"permissions"`
    jwt.RegisteredClaims
}

type User struct {
    ID          string    `json:"id"`
    Email       string    `json:"email"`
    FullName    string    `json:"full_name"`
    Roles       []string  `json:"roles"`
    Permissions []string  `json:"permissions"`
    CreatedAt   time.Time `json:"created_at"`
    LastLogin   time.Time `json:"last_login"`
    Active      bool      `json:"active"`
}

func NewAuthManager(ctx context.Context, config *AuthConfig) *AuthManager {
    logger.FromContext(ctx).Info("Initializing authentication manager",
        "token_expiry", config.TokenExpiry,
        "refresh_expiry", config.RefreshExpiry,
    )

    return &AuthManager{
        secretKey:     []byte(config.SecretKey),
        tokenExpiry:   config.TokenExpiry,
        refreshExpiry: config.RefreshExpiry,
        userStore:     NewUserStore(config.Database),
    }
}

func (am *AuthManager) GenerateToken(ctx context.Context, user *User) (*TokenPair, error) {
    logger.FromContext(ctx).Info("Generating JWT token",
        "user_id", user.ID,
        "email", user.Email,
        "roles", user.Roles,
    )

    now := time.Now()
    
    // Access token claims
    claims := &Claims{
        UserID:      user.ID,
        Email:       user.Email,
        Roles:       user.Roles,
        Permissions: user.Permissions,
        RegisteredClaims: jwt.RegisteredClaims{
            ExpiresAt: jwt.NewNumericDate(now.Add(am.tokenExpiry)),
            IssuedAt:  jwt.NewNumericDate(now),
            NotBefore: jwt.NewNumericDate(now),
            Issuer:    "q-maw",
            Subject:   user.ID,
        },
    }

    // Generate access token
    token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
    accessToken, err := token.SignedString(am.secretKey)
    if err != nil {
        logger.FromContext(ctx).Error("Failed to sign access token",
            "user_id", user.ID,
            "error", err,
        )
        return nil, fmt.Errorf("failed to sign access token: %w", err)
    }

    // Generate refresh token
    refreshClaims := &Claims{
        UserID: user.ID,
        RegisteredClaims: jwt.RegisteredClaims{
            ExpiresAt: jwt.NewNumericDate(now.Add(am.refreshExpiry)),
            IssuedAt:  jwt.NewNumericDate(now),
            Issuer:    "q-maw",
            Subject:   user.ID,
        },
    }

    refreshTokenJWT := jwt.NewWithClaims(jwt.SigningMethodHS256, refreshClaims)
    refreshToken, err := refreshTokenJWT.SignedString(am.secretKey)
    if err != nil {
        logger.FromContext(ctx).Error("Failed to sign refresh token",
            "user_id", user.ID,
            "error", err,
        )
        return nil, fmt.Errorf("failed to sign refresh token: %w", err)
    }

    logger.FromContext(ctx).Info("JWT tokens generated successfully",
        "user_id", user.ID,
        "access_token_expires", claims.ExpiresAt,
        "refresh_token_expires", refreshClaims.ExpiresAt,
    )

    return &TokenPair{
        AccessToken:  accessToken,
        RefreshToken: refreshToken,
        ExpiresIn:    int64(am.tokenExpiry.Seconds()),
        TokenType:    "Bearer",
    }, nil
}

func (am *AuthManager) ValidateToken(ctx context.Context, tokenString string) (*Claims, error) {
    logger.FromContext(ctx).Debug("Validating JWT token")

    token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
        if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
            return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
        }
        return am.secretKey, nil
    })

    if err != nil {
        logger.FromContext(ctx).Warn("Token validation failed",
            "error", err,
        )
        return nil, fmt.Errorf("invalid token: %w", err)
    }

    if claims, ok := token.Claims.(*Claims); ok && token.Valid {
        logger.FromContext(ctx).Debug("Token validated successfully",
            "user_id", claims.UserID,
            "expires_at", claims.ExpiresAt,
        )
        return claims, nil
    }

    logger.FromContext(ctx).Warn("Token claims validation failed")
    return nil, fmt.Errorf("invalid token claims")
}
```

#### Role-Based Access Control (RBAC)

**RBAC Implementation:**
```go
// internal/auth/rbac.go - Role-Based Access Control
package auth

import (
    "context"
    "fmt"

    "github.com/firebase/genkit/go/core/logger"
)

type RBACManager struct {
    roles       map[string]*Role
    permissions map[string]*Permission
}

type Role struct {
    Name        string   `json:"name"`
    Description string   `json:"description"`
    Permissions []string `json:"permissions"`
    Inherits    []string `json:"inherits"`
}

type Permission struct {
    Name        string `json:"name"`
    Description string `json:"description"`
    Resource    string `json:"resource"`
    Action      string `json:"action"`
}

// Predefined roles for hospitality industry
var HospitalityRoles = map[string]*Role{
    "guest": {
        Name:        "guest",
        Description: "Hotel guest with limited access",
        Permissions: []string{"menu:read", "order:create", "order:read_own"},
    },
    "staff": {
        Name:        "staff",
        Description: "Hotel staff member",
        Permissions: []string{"menu:read", "order:read", "order:update", "inventory:read"},
        Inherits:    []string{"guest"},
    },
    "chef": {
        Name:        "chef",
        Description: "Kitchen chef",
        Permissions: []string{"menu:write", "recipe:write", "inventory:write", "order:update_status"},
        Inherits:    []string{"staff"},
    },
    "manager": {
        Name:        "manager",
        Description: "Restaurant/hotel manager",
        Permissions: []string{"menu:admin", "staff:manage", "reports:read", "analytics:read"},
        Inherits:    []string{"chef"},
    },
    "admin": {
        Name:        "admin",
        Description: "System administrator",
        Permissions: []string{"*:*"},
        Inherits:    []string{"manager"},
    },
}

func NewRBACManager(ctx context.Context) *RBACManager {
    logger.FromContext(ctx).Info("Initializing RBAC manager",
        "predefined_roles", len(HospitalityRoles),
    )

    rbac := &RBACManager{
        roles:       make(map[string]*Role),
        permissions: make(map[string]*Permission),
    }

    // Load predefined roles
    for name, role := range HospitalityRoles {
        rbac.roles[name] = role
    }

    logger.FromContext(ctx).Info("RBAC manager initialized",
        "total_roles", len(rbac.roles),
    )

    return rbac
}

func (rbac *RBACManager) CheckPermission(ctx context.Context, userRoles []string, resource, action string) bool {
    logger.FromContext(ctx).Debug("Checking permission",
        "user_roles", userRoles,
        "resource", resource,
        "action", action,
    )

    permission := fmt.Sprintf("%s:%s", resource, action)

    for _, roleName := range userRoles {
        if rbac.roleHasPermission(ctx, roleName, permission) {
            logger.FromContext(ctx).Debug("Permission granted",
                "role", roleName,
                "permission", permission,
            )
            return true
        }
    }

    logger.FromContext(ctx).Warn("Permission denied",
        "user_roles", userRoles,
        "requested_permission", permission,
    )

    return false
}

func (rbac *RBACManager) roleHasPermission(ctx context.Context, roleName, permission string) bool {
    role, exists := rbac.roles[roleName]
    if !exists {
        logger.FromContext(ctx).Warn("Role not found",
            "role", roleName,
        )
        return false
    }

    // Check direct permissions
    for _, perm := range role.Permissions {
        if perm == "*:*" || perm == permission {
            return true
        }
        // Check wildcard permissions
        if matchesWildcard(perm, permission) {
            return true
        }
    }

    // Check inherited permissions
    for _, inheritedRole := range role.Inherits {
        if rbac.roleHasPermission(ctx, inheritedRole, permission) {
            return true
        }
    }

    return false
}
```

### 4. Production Infrastructure

#### Kubernetes Deployment

**Kubernetes Manifests:**
```yaml
# k8s/deployment.yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: q-maw-api
  labels:
    app: q-maw
    component: api
spec:
  replicas: 3
  selector:
    matchLabels:
      app: q-maw
      component: api
  template:
    metadata:
      labels:
        app: q-maw
        component: api
    spec:
      containers:
      - name: q-maw-api
        image: q-maw:latest
        ports:
        - containerPort: 9005
        env:
        - name: GENKIT_ENV
          value: "production"
        - name: GEMINI_API_KEY
          valueFrom:
            secretKeyRef:
              name: q-maw-secrets
              key: gemini-api-key
        - name: DATABASE_CONNECTION_STRING
          valueFrom:
            secretKeyRef:
              name: q-maw-secrets
              key: database-url
        resources:
          requests:
            memory: "256Mi"
            cpu: "250m"
          limits:
            memory: "512Mi"
            cpu: "500m"
        livenessProbe:
          httpGet:
            path: /health
            port: 9005
          initialDelaySeconds: 30
          periodSeconds: 10
        readinessProbe:
          httpGet:
            path: /health
            port: 9005
          initialDelaySeconds: 5
          periodSeconds: 5

---
apiVersion: v1
kind: Service
metadata:
  name: q-maw-api-service
spec:
  selector:
    app: q-maw
    component: api
  ports:
  - protocol: TCP
    port: 80
    targetPort: 9005
  type: LoadBalancer

---
apiVersion: apps/v1
kind: Deployment
metadata:
  name: q-maw-mcp-server
  labels:
    app: q-maw
    component: mcp-server
spec:
  replicas: 2
  selector:
    matchLabels:
      app: q-maw
      component: mcp-server
  template:
    metadata:
      labels:
        app: q-maw
        component: mcp-server
    spec:
      containers:
      - name: q-maw-mcp-server
        image: q-maw:latest
        command: ["./q-maw-mcp-server"]
        env:
        - name: GENKIT_ENV
          value: "production"
        - name: GEMINI_API_KEY
          valueFrom:
            secretKeyRef:
              name: q-maw-secrets
              key: gemini-api-key
        resources:
          requests:
            memory: "128Mi"
            cpu: "100m"
          limits:
            memory: "256Mi"
            cpu: "200m"
```

#### Monitoring and Observability

**Prometheus Metrics:**
```go
// internal/metrics/prometheus.go - Prometheus Metrics
package metrics

import (
    "context"
    "time"

    "github.com/firebase/genkit/go/core/logger"
    "github.com/prometheus/client_golang/prometheus"
    "github.com/prometheus/client_golang/prometheus/promauto"
)

var (
    // HTTP Metrics
    httpRequestsTotal = promauto.NewCounterVec(
        prometheus.CounterOpts{
            Name: "qmaw_http_requests_total",
            Help: "Total number of HTTP requests",
        },
        []string{"method", "endpoint", "status"},
    )

    httpRequestDuration = promauto.NewHistogramVec(
        prometheus.HistogramOpts{
            Name:    "qmaw_http_request_duration_seconds",
            Help:    "HTTP request duration in seconds",
            Buckets: prometheus.DefBuckets,
        },
        []string{"method", "endpoint"},
    )

    // AI Metrics
    aiGenerationsTotal = promauto.NewCounterVec(
        prometheus.CounterOpts{
            Name: "qmaw_ai_generations_total",
            Help: "Total number of AI generations",
        },
        []string{"provider", "model", "status"},
    )

    aiGenerationDuration = promauto.NewHistogramVec(
        prometheus.HistogramOpts{
            Name:    "qmaw_ai_generation_duration_seconds",
            Help:    "AI generation duration in seconds",
            Buckets: []float64{0.1, 0.5, 1.0, 2.0, 5.0, 10.0, 30.0, 60.0},
        },
        []string{"provider", "model"},
    )

    // MCP Metrics
    mcpToolExecutions = promauto.NewCounterVec(
        prometheus.CounterOpts{
            Name: "qmaw_mcp_tool_executions_total",
            Help: "Total number of MCP tool executions",
        },
        []string{"tool_name", "status"},
    )

    // Database Metrics
    databaseConnections = promauto.NewGauge(
        prometheus.GaugeOpts{
            Name: "qmaw_database_connections_active",
            Help: "Number of active database connections",
        },
    )
)

type MetricsManager struct {
    registry prometheus.Registerer
}

func NewMetricsManager(ctx context.Context) *MetricsManager {
    logger.FromContext(ctx).Info("Initializing metrics manager")

    return &MetricsManager{
        registry: prometheus.DefaultRegisterer,
    }
}

func (mm *MetricsManager) RecordHTTPRequest(method, endpoint string, status int, duration time.Duration) {
    httpRequestsTotal.WithLabelValues(method, endpoint, fmt.Sprintf("%d", status)).Inc()
    httpRequestDuration.WithLabelValues(method, endpoint).Observe(duration.Seconds())
}

func (mm *MetricsManager) RecordAIGeneration(provider, model, status string, duration time.Duration) {
    aiGenerationsTotal.WithLabelValues(provider, model, status).Inc()
    aiGenerationDuration.WithLabelValues(provider, model).Observe(duration.Seconds())
}

func (mm *MetricsManager) RecordMCPToolExecution(toolName, status string) {
    mcpToolExecutions.WithLabelValues(toolName, status).Inc()
}

func (mm *MetricsManager) UpdateDatabaseConnections(count float64) {
    databaseConnections.Set(count)
}
```

## Implementation Timeline

### Phase 2.1 (Months 1-2): Foundation
- Multi-model AI support
- Enhanced RAG system
- Real-time WebSocket infrastructure
- Basic authentication system

### Phase 2.2 (Months 3-4): Security & Scale
- Complete RBAC implementation
- Kubernetes deployment
- Monitoring and metrics
- Performance optimization

### Phase 2.3 (Months 5-6): Integration & Polish
- Hospitality system integrations
- Advanced analytics
- Mobile API optimization
- Production hardening

## Success Criteria

### Technical Metrics
- **Response Time:** 95th percentile < 500ms
- **Throughput:** 10,000+ requests/minute
- **Uptime:** 99.9% availability
- **Error Rate:** < 0.1% for critical operations

### Business Metrics
- **User Adoption:** 1000+ active hospitality businesses
- **Feature Usage:** 80%+ of features used regularly
- **Customer Satisfaction:** NPS > 50
- **Revenue Impact:** 25%+ improvement in restaurant efficiency

### Security Metrics
- **Compliance:** SOC 2 Type II ready
- **Vulnerability:** Zero critical security issues
- **Authentication:** 100% authenticated API access
- **Audit:** Complete audit trail for all operations

This Phase 2 implementation guide provides a comprehensive roadmap for scaling Q-MAW into a production-ready, enterprise-grade hospitality AI platform with advanced features, robust security, and industry-leading performance.
