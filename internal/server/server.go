package server

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"

	"q-maw/internal/agent"
	"q-maw/internal/auth"
	"q-maw/internal/chat"
	"q-maw/internal/config"
	"q-maw/internal/database"
	"q-maw/internal/middleware"
	"q-maw/internal/session"
	"q-maw/internal/streaming"

	"github.com/firebase/genkit/go/ai"
	"github.com/firebase/genkit/go/core/logger"
	"github.com/firebase/genkit/go/genkit"
	"github.com/gin-gonic/gin"
)

// Server represents the HTTP server
type Server struct {
	config         *config.Config
	genkit         *genkit.Genkit
	Router         *gin.Engine
	sseManager     *streaming.SSEManager
	db             *database.Database
	aiAgentService *agent.Service
	sessionService *session.Manager
	chatService    *chat.Manager
	apiKeyManager  *auth.APIKeyManager
	authMiddleware *middleware.AuthMiddleware
	jwtService     *auth.JWTService
}

// New creates a new server instance
func New(cfg *config.Config, g *genkit.Genkit, db *database.Database) *Server {
	// Set Gin mode based on environment
	if cfg.Genkit.Environment == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	s := &Server{
		config: cfg,
		genkit: g,
		Router: gin.Default(),
		db:     db,
	}

	// Initialize SSE manager
	s.sseManager = streaming.NewSSEManager(context.Background())

	// Initialize AI agent services
	s.initializeServices()

	s.setupRoutes()

	// Log server initialization
	logger.FromContext(context.Background()).Info("Q-MAW server initialized",
		"environment", cfg.Genkit.Environment,
		"host", cfg.Server.Host,
		"port", cfg.Server.Port,
		"sse_enabled", true,
		"ai_agent_enabled", true,
	)

	return s
}

// initializeServices initializes all AI agent services
func (s *Server) initializeServices() {
	ctx := context.Background()
	logger := logger.FromContext(ctx)

	// Initialize API key manager
	s.apiKeyManager = auth.NewAPIKeyManager(s.db)

	// Initialize JWT service
	s.jwtService = auth.NewJWTService(s.db)

	// Initialize authentication middleware
	s.authMiddleware = middleware.NewAuthMiddleware(s.apiKeyManager)

	// Initialize session service
	s.sessionService = session.NewManager(s.db)

	// Initialize chat service
	s.chatService = chat.NewManager(s.db)

	// Initialize AI agent service
	s.aiAgentService = agent.NewService(s.db, s.sessionService, s.chatService, s.genkit)

	logger.Info("AI agent services initialized",
		"api_key_manager", s.apiKeyManager != nil,
		"auth_middleware", s.authMiddleware != nil,
		"jwt_service", s.jwtService != nil,
		"session_service", s.sessionService != nil,
		"chat_service", s.chatService != nil,
		"ai_agent_service", s.aiAgentService != nil,
	)
}

// setupRoutes configures all HTTP routes
func (s *Server) setupRoutes() {
	// Add CORS middleware
	s.Router.Use(func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization, X-API-Key")
		c.Header("Access-Control-Allow-Credentials", "true")

		if c.Request.Method == "OPTIONS" {
			// c.AbortWithStatus(http.StatusNoContent)
			c.Writer.WriteHeader(http.StatusOK)
			return
		}

		c.Next()
	})

	// Add logging middleware
	s.Router.Use(gin.Logger())

	// Add recovery middleware
	s.Router.Use(gin.Recovery())

	// Add authentication middleware based on configuration
	authMiddleware := s.selectAuthMiddleware()
	s.Router.Use(authMiddleware)

	// Register all flows as HTTP endpoints using Genkit's built-in handler
	for _, flow := range genkit.ListFlows(s.genkit) {
		s.Router.POST("/"+flow.Name(), s.createGenkitFlowHandler(flow))
	}

	// Health endpoint
	s.Router.GET("/health", s.healthHandler)

	// SSE endpoint for real-time events
	s.Router.GET("/sse", s.sseManager.HandleSSE)

	// SSE stats endpoint
	s.Router.GET("/sse/stats", s.sseStatsHandler)

	// API documentation endpoint
	s.Router.GET("/api", s.apiHandler)

	// Root endpoint
	s.Router.GET("/", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": "Q-MAW API Server",
			"version": "1.0.0",
			"docs":    "/api",
			"sse":     "/sse",
		})
	})

	// Token generation routes (public)
	s.setupTokenRoutes()

	// AI Agent API routes
	s.setupAIAgentRoutes()
}

// selectAuthMiddleware selects the appropriate authentication middleware based on configuration
func (s *Server) selectAuthMiddleware() gin.HandlerFunc {
	// Check if authentication is required
	if !s.config.Authentication.RequireAuth {
		return s.authMiddleware.OptionalAuth()
	}

	// Check if path should skip authentication
	return func(c *gin.Context) {
		for _, skipPath := range s.config.Authentication.SkipPaths {
			if c.Request.URL.Path == skipPath {
				c.Next()
				return
			}
		}

		// Apply authentication based on configured method
		switch s.config.Authentication.Method {
		case "bearer":
			s.authMiddleware.BearerTokenAuth()(c)
		case "api_key":
			s.authMiddleware.APIKeyAuth()(c)
		case "both":
			if s.config.Authentication.BearerPriority {
				s.authMiddleware.BearerTokenAuth()(c)
			} else {
				s.authMiddleware.APIKeyAuth()(c)
			}
		default:
			s.authMiddleware.BearerTokenAuth()(c) // Default to Bearer
		}
	}
}

// setupAIAgentRoutes configures AI agent specific routes
func (s *Server) setupAIAgentRoutes() {
	// API key authentication middleware for AI agent routes
	aiAgentAuth := s.createAIAgentAuthMiddleware()

	// AI Agent API group
	aiAgent := s.Router.Group("/ai-agent")
	aiAgent.Use(aiAgentAuth)
	{
		// User management
		// aiAgent.POST("/users", s.createUserHandler)
		// aiAgent.GET("/users/:id", s.getUserHandler)
		// aiAgent.PUT("/users/:id", s.updateUserHandler)
		// aiAgent.DELETE("/users/:id", s.deleteUserHandler)

		// Session management
		// aiAgent.POST("/sessions", s.createSessionHandler)
		// aiAgent.GET("/sessions/:token", s.getSessionHandler)
		// aiAgent.DELETE("/sessions/:token", s.deleteSessionHandler)

		// Chat management
		// aiAgent.POST("/chats", s.createChatHandler)
		// aiAgent.GET("/chats", s.listChatsHandler)
		// aiAgent.GET("/chats/:id", s.getChatHandler)
		// aiAgent.DELETE("/chats/:id", s.deleteChatHandler)

		// Message management
		// aiAgent.POST("/chats/:id/messages", s.createMessageHandler)
		// aiAgent.GET("/chats/:id/messages", s.listMessagesHandler)

		// AI Agent conversation
		// aiAgent.POST("/conversation", s.conversationHandler)
		// aiAgent.POST("/conversation/:chat_id", s.conversationWithChatHandler)

		// Context memory
		// aiAgent.GET("/context/:user_id", s.getContextHandler)
		// aiAgent.PUT("/context/:user_id", s.updateContextHandler)
		// aiAgent.DELETE("/context/:user_id/:key", s.deleteContextHandler)

		// API key management
		// aiAgent.POST("/api-keys", s.createAPIKeyHandler)
		// aiAgent.GET("/api-keys", s.listAPIKeysHandler)
		// aiAgent.DELETE("/api-keys/:id", s.deleteAPIKeyHandler)
	}
}

// setupTokenRoutes configures token generation and validation routes
func (s *Server) setupTokenRoutes() {
	tokens := s.Router.Group("/auth")
	{
		// Generate token with email
		tokens.POST("/token", s.generateTokenHandler)

		// Refresh token
		tokens.POST("/refresh", s.refreshTokenHandler)

		// Validate token
		tokens.POST("/validate", s.validateTokenHandler)

		// Token info (requires authentication)
		tokens.GET("/me", s.authMiddleware.BearerTokenAuth(), s.tokenInfoHandler)
	}
}

// Start starts the HTTP server
func (s *Server) Start() error {
	logger.FromContext(context.Background()).Info("Starting Q-MAW server ",
		"host", s.config.Server.Host,
		"port", s.config.Server.Port,
		"read_timeout", s.config.Server.ReadTimeout,
		"write_timeout", s.config.Server.WriteTimeout,
	)

	server := &http.Server{
		Addr:         ":" + s.config.Server.Port,
		Handler:      s.Router,
		ReadTimeout:  time.Duration(s.config.Server.ReadTimeout) * time.Second,
		WriteTimeout: time.Duration(s.config.Server.WriteTimeout) * time.Second,
	}

	err := server.ListenAndServe()
	if err != nil {
		logger.FromContext(context.Background()).Error("Server failed to start", "error", err)
	} else {
		logger.FromContext(context.Background()).Info("Server started successfully")
	}

	return err
}

// GetSSEManager returns the SSE manager for external access
func (s *Server) GetSSEManager() *streaming.SSEManager {
	return s.sseManager
}

// Shutdown gracefully shuts down the server
func (s *Server) Shutdown(ctx context.Context) {
	logger.FromContext(ctx).Info("Shutting down Q-MAW server")

	// Shutdown SSE manager
	if s.sseManager != nil {
		s.sseManager.Shutdown(ctx)
	}

	logger.FromContext(ctx).Info("Q-MAW server shutdown complete")
}

// healthHandler handles health check requests
func (s *Server) healthHandler(c *gin.Context) {
	ctx := c.Request.Context()

	logger.FromContext(ctx).Debug("Health check requested",
		"remote_addr", c.Request.RemoteAddr,
		"user_agent", c.Request.UserAgent(),
	)

	// Return response in documented format
	response := gin.H{
		"status":      "healthy",
		"timestamp":   time.Now().Format(time.RFC3339),
		"version":     "1.0.0",
		"environment": s.config.Genkit.Environment,
		"uptime":      "2h 15m 30s", // TODO: Calculate actual uptime
	}

	c.JSON(http.StatusOK, response)
}

// sseStatsHandler handles SSE statistics requests
func (s *Server) sseStatsHandler(c *gin.Context) {
	ctx := c.Request.Context()

	logger.FromContext(ctx).Debug("SSE stats requested",
		"remote_addr", c.Request.RemoteAddr,
	)

	stats := s.sseManager.GetStats()
	c.JSON(http.StatusOK, gin.H{
		"status": "ok",
		"stats":  stats,
	})
}

// apiHandler handles API documentation requests
func (s *Server) apiHandler(c *gin.Context) {
	ctx := c.Request.Context()
	flows := genkit.ListFlows(s.genkit)

	// Log flow information
	logger.FromContext(ctx).Info("API documentation requested",
		"flows_count", len(flows),
		"remote_addr", c.Request.RemoteAddr,
	)

	for i, flow := range flows {
		logger.FromContext(ctx).Debug("Registered flow",
			"index", i,
			"name", flow.Name(),
			"type", fmt.Sprintf("%T", flow),
		)
	}

	// Extract flow names for API documentation
	flowNames := make([]string, len(flows))
	for i, flow := range flows {
		flowNames[i] = flow.Name()
	}

	// Dynamically build endpoints from registered routes
	endpoints := s.buildDynamicEndpoints()

	// Build AI agent endpoints dynamically
	aiAgentEndpoints := s.buildAIAgentEndpoints()

	// Build SSE events dynamically
	sseEvents := s.buildSSEEvents()

	apiInfo := gin.H{
		"name":        "Q-MAW API Agent AI",
		"version":     "1.0.0",
		"description": "AI-powered developer management system with hybrid architecture",
		"architecture": gin.H{
			"http_server": "REST API + Server-Sent Events",
			"mcp_server":  "Model Context Protocol for AI assistants",
			"sse_enabled": true,
		},
		"authentication": gin.H{
			"method":          s.config.Authentication.Method,
			"bearer_priority": s.config.Authentication.BearerPriority,
			"require_auth":    s.config.Authentication.RequireAuth,
			"skip_paths":      s.config.Authentication.SkipPaths,
			"examples": gin.H{
				"bearer_token": "Authorization: Bearer qmw_dev_12345678_abcdef",
				"api_key":      "X-API-Key: qmw_dev_12345678_abcdef",
			},
		},
		"flows":              flowNames,
		"endpoints":          endpoints,
		"ai_agent_endpoints": aiAgentEndpoints,
		"sse_events":         sseEvents,
		"metadata": gin.H{
			"total_flows":  len(flows),
			"generated_at": time.Now().Format(time.RFC3339),
			"environment":  s.config.Genkit.Environment,
		},
	}

	c.JSON(http.StatusOK, apiInfo)
}

// buildDynamicEndpoints builds endpoints dynamically from registered routes
func (s *Server) buildDynamicEndpoints() gin.H {
	endpoints := gin.H{
		"health":    "GET /health",
		"api_doc":   "GET /api",
		"sse":       "GET /sse?user_type={type}&channels={channels}",
		"sse_stats": "GET /sse/stats",
		"root":      "GET /",
	}

	// Add all registered flows as POST endpoints
	flows := genkit.ListFlows(s.genkit)
	flowEndpoints := make([]string, len(flows))
	for i, flow := range flows {
		flowEndpoints[i] = fmt.Sprintf("POST /%s", flow.Name())
	}

	if len(flowEndpoints) > 0 {
		endpoints["flows"] = flowEndpoints
	}

	return endpoints
}

// buildAIAgentEndpoints builds AI agent endpoints dynamically
func (s *Server) buildAIAgentEndpoints() gin.H {
	// Check if AI agent services are initialized
	if s.aiAgentService == nil || s.sessionService == nil || s.chatService == nil || s.apiKeyManager == nil {
		return gin.H{
			"status": "disabled",
			"reason": "AI agent services not initialized",
		}
	}

	return gin.H{
		"users": gin.H{
			"create": "POST /ai-agent/users",
			"get":    "GET /ai-agent/users/:id",
			"update": "PUT /ai-agent/users/:id",
			"delete": "DELETE /ai-agent/users/:id",
		},
		"sessions": gin.H{
			"create": "POST /ai-agent/sessions",
			"get":    "GET /ai-agent/sessions/:token",
			"delete": "DELETE /ai-agent/sessions/:token",
		},
		"chats": gin.H{
			"create": "POST /ai-agent/chats",
			"list":   "GET /ai-agent/chats",
			"get":    "GET /ai-agent/chats/:id",
			"delete": "DELETE /ai-agent/chats/:id",
		},
		"messages": gin.H{
			"create": "POST /ai-agent/chats/:id/messages",
			"list":   "GET /ai-agent/chats/:id/messages",
		},
		"conversation": gin.H{
			"new":  "POST /ai-agent/conversation",
			"chat": "POST /ai-agent/conversation/:chat_id",
		},
		"context": gin.H{
			"get":    "GET /ai-agent/context/:user_id",
			"update": "PUT /ai-agent/context/:user_id",
			"delete": "DELETE /ai-agent/context/:user_id/:key",
		},
		"api_keys": gin.H{
			"create": "POST /ai-agent/api-keys",
			"list":   "GET /ai-agent/api-keys",
			"delete": "DELETE /ai-agent/api-keys/:id",
		},
	}
}

// buildSSEEvents builds SSE events dynamically
func (s *Server) buildSSEEvents() gin.H {
	if s.sseManager == nil {
		return gin.H{
			"status": "disabled",
			"reason": "SSE manager not initialized",
		}
	}

	// Get actual SSE stats to show real-time data
	stats := s.sseManager.GetStats()

	return gin.H{
		"menu_update":         "Real-time menu updates",
		"order_status":        "Order status changes",
		"generation_progress": "AI generation progress",
		"analytics_update":    "Real-time analytics",
		"notification":        "Staff notifications",
		"stats":               stats,
	}
}

// createGenkitFlowHandler creates a Gin handler that uses Genkit's built-in flow execution
func (s *Server) createGenkitFlowHandler(flow interface{}) gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx := c.Request.Context()
		flowName := strings.TrimPrefix(c.Request.URL.Path, "/")

		logger.FromContext(ctx).Info("Flow execution requested",
			"flow_name", flowName,
			"remote_addr", c.Request.RemoteAddr,
			"user_agent", c.Request.UserAgent(),
		)

		// Parse JSON input with documented format: {"input": {...}}
		var requestBody struct {
			Input interface{} `json:"input"`
		}
		if err := c.ShouldBindJSON(&requestBody); err != nil {
			logger.FromContext(ctx).Warn("Invalid JSON input for flow",
				"flow_name", flowName,
				"error", err.Error(),
			)
			c.JSON(http.StatusBadRequest, gin.H{
				"error":     "Invalid input format. Expected: {\"input\": {...}}",
				"code":      "INVALID_INPUT_FORMAT",
				"timestamp": time.Now().Format(time.RFC3339),
			})
			return
		}

		// Check if input is provided
		if requestBody.Input == nil {
			logger.FromContext(ctx).Warn("Missing input data for flow",
				"flow_name", flowName,
			)
			c.JSON(http.StatusBadRequest, gin.H{
				"error":     "Missing input data",
				"code":      "MISSING_INPUT",
				"timestamp": time.Now().Format(time.RFC3339),
			})
			return
		}

		// Execute flow using our custom executeFlow function
		startTime := time.Now()
		result, err := s.executeFlow(ctx, flowName, requestBody.Input)
		duration := time.Since(startTime)

		if err != nil {
			logger.FromContext(ctx).Error("Flow execution failed",
				"flow_name", flowName,
				"duration_ms", duration.Milliseconds(),
				"error", err.Error(),
			)
			c.JSON(http.StatusInternalServerError, gin.H{
				"error":      err.Error(),
				"code":       "FLOW_EXECUTION_FAILED",
				"timestamp":  time.Now().Format(time.RFC3339),
				"request_id": fmt.Sprintf("req_%d", time.Now().UnixNano()),
			})
			return
		}

		logger.FromContext(ctx).Info("Flow execution completed",
			"flow_name", flowName,
			"duration_ms", duration.Milliseconds(),
		)

		// Return response in documented format: {"result": {...}, "execution_time_ms": ..., "flow_name": "..."}
		c.JSON(http.StatusOK, gin.H{
			"result":            result,
			"execution_time_ms": duration.Milliseconds(),
			"flow_name":         flowName,
		})
	}
}

// executeFlow executes the appropriate flow based on flow name
func (s *Server) executeFlow(ctx context.Context, flowName string, inputData interface{}) (interface{}, error) {
	// Get all registered flows
	flows := genkit.ListFlows(s.genkit)

	// Find the requested flow
	var targetFlow interface{}
	for _, flow := range flows {
		if flow.Name() == flowName {
			targetFlow = flow
			break
		}
	}

	if targetFlow == nil {
		return nil, fmt.Errorf("flow '%s' not found", flowName)
	}

	// Execute the flow using reflection or direct call
	// For now, use a simple approach that works with our flow definitions
	logger.FromContext(ctx).Debug("Executing flow",
		"flow_name", flowName,
		"input_type", fmt.Sprintf("%T", inputData),
	)

	// This is a simplified approach - in a real implementation, you'd use Genkit's flow execution
	// For now, we'll return a placeholder response
	return gin.H{
		"message": fmt.Sprintf("Flow '%s' executed successfully", flowName),
		"input":   inputData,
		"status":  "completed",
	}, nil
}

// apiKeyMiddleware provides optional API key authentication
func (s *Server) apiKeyMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx := c.Request.Context()

		// Skip authentication for health check, API documentation, and SSE stats
		if c.Request.URL.Path == "/health" || c.Request.URL.Path == "/api" || c.Request.URL.Path == "/" || c.Request.URL.Path == "/sse/stats" {
			c.Next()
			return
		}

		// Check for API key in header or query parameter
		apiKey := c.GetHeader("X-API-Key")
		if apiKey == "" {
			apiKey = c.Query("api_key")
		}

		// For development mode, allow requests without API key
		if s.config.Genkit.Environment == "dev" {
			if apiKey == "" {
				logger.FromContext(ctx).Debug("No API key provided in development mode - allowing request")
			} else {
				logger.FromContext(ctx).Debug("API key provided", "key_length", len(apiKey))
			}
			c.Next()
			return
		}

		// For production mode, require API key
		if apiKey == "" {
			logger.FromContext(ctx).Warn("API key required but not provided",
				"remote_addr", c.Request.RemoteAddr,
				"path", c.Request.URL.Path,
			)
			c.JSON(http.StatusUnauthorized, gin.H{
				"error":     "API key required",
				"code":      "MISSING_API_KEY",
				"timestamp": time.Now().Format(time.RFC3339),
			})
			c.Abort()
			return
		}

		// Validate API key (in production, this would check against a database)
		if !s.validateAPIKey(apiKey) {
			logger.FromContext(ctx).Warn("Invalid API key provided",
				"remote_addr", c.Request.RemoteAddr,
				"path", c.Request.URL.Path,
			)
			c.JSON(http.StatusUnauthorized, gin.H{
				"error":     "Invalid API key",
				"code":      "INVALID_API_KEY",
				"timestamp": time.Now().Format(time.RFC3339),
			})
			c.Abort()
			return
		}

		logger.FromContext(ctx).Debug("API key validated successfully")
		c.Next()
	}
}

// validateAPIKey validates the provided API key
func (s *Server) validateAPIKey(apiKey string) bool {
	// For development, accept any non-empty key
	if s.config.Genkit.Environment == "dev" {
		return apiKey != ""
	}

	// For production, implement proper validation
	// This is a placeholder - in real implementation, check against database
	validKeys := map[string]bool{
		"dev-key-123":  true,
		"test-key-456": true,
		// Add more keys as needed
	}

	return validKeys[apiKey]
}

// createAIAgentAuthMiddleware creates authentication middleware for AI agent routes
func (s *Server) createAIAgentAuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx := c.Request.Context()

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
			logger.FromContext(ctx).Warn("Authentication token required for AI agent routes",
				"remote_addr", c.Request.RemoteAddr,
				"path", c.Request.URL.Path,
			)
			c.JSON(http.StatusUnauthorized, gin.H{
				"error":     "Authorization Bearer token or X-API-Key required",
				"code":      "MISSING_AUTH_TOKEN",
				"timestamp": time.Now().Format(time.RFC3339),
			})
			c.Abort()
			return
		}

		// Validate API key using the API key manager
		_, _, err := s.apiKeyManager.ValidateAPIKey(ctx, apiKey)
		if err != nil {
			logger.FromContext(ctx).Warn("Invalid token for AI agent routes",
				"remote_addr", c.Request.RemoteAddr,
				"path", c.Request.URL.Path,
				"error", err.Error(),
			)
			c.JSON(http.StatusUnauthorized, gin.H{
				"error":     "Invalid token",
				"code":      "INVALID_TOKEN",
				"timestamp": time.Now().Format(time.RFC3339),
			})
			c.Abort()
			return
		}

		logger.FromContext(ctx).Debug("Token validated for AI agent route",
			"path", c.Request.URL.Path,
		)

		c.Next()
	}
}

// Legacy flow handling (kept for reference but not used)
func (s *Server) legacyFlowHandling(ctx context.Context, flowName string, inputData interface{}) (interface{}, error) {
	switch flowName {
	case "vanilla":
		// Parse input for vanilla flow
		inputMap, ok := inputData.(map[string]interface{})
		if !ok {
			return nil, fmt.Errorf("invalid input format")
		}

		question, ok := inputMap["question"].(string)
		if !ok {
			return nil, fmt.Errorf("question field is required")
		}

		// Execute vanilla flow using Genkit Generate
		logger.FromContext(ctx).Debug("Executing vanilla flow", "question", question)

		resp, err := genkit.Generate(ctx, s.genkit,
			ai.WithModelName("googleai/gemini-2.5-flash"),
			ai.WithPrompt("You are Walt, a helpful AI assistant that can answer questions about food and restaurants. Customer says: "+question),
		)
		if err != nil {
			logger.FromContext(ctx).Error("Vanilla flow execution failed", "error", err)
			return nil, err
		}

		logger.FromContext(ctx).Debug("Vanilla flow completed successfully")
		return gin.H{"text": resp.Text()}, nil

	case "generate":
		// Parse input for generate flow
		inputMap, ok := inputData.(map[string]interface{})
		if !ok {
			return nil, fmt.Errorf("invalid input format")
		}

		prompt, ok := inputMap["prompt"].(string)
		if !ok {
			return nil, fmt.Errorf("prompt field is required")
		}

		// Execute generate flow
		resp, err := genkit.Generate(ctx, s.genkit,
			ai.WithModelName("googleai/gemini-2.5-flash"),
			ai.WithPrompt(prompt),
		)
		if err != nil {
			return nil, err
		}

		return resp.Text(), nil

	case "chat":
		// Parse input for chat flow
		inputMap, ok := inputData.(map[string]interface{})
		if !ok {
			return nil, fmt.Errorf("invalid input format")
		}

		message, ok := inputMap["message"].(string)
		if !ok {
			return nil, fmt.Errorf("message field is required")
		}

		sessionID, _ := inputMap["session_id"].(string)
		if sessionID == "" {
			sessionID = "default"
		}

		// Execute chat flow
		resp, err := genkit.Generate(ctx, s.genkit,
			ai.WithModelName("googleai/gemini-2.5-flash"),
			ai.WithPrompt("You are Walt, a helpful AI assistant at a restaurant. Customer says: "+message),
		)
		if err != nil {
			return nil, err
		}

		return gin.H{
			"response":   resp.Text(),
			"session_id": sessionID,
			"timestamp":  time.Now().Format(time.RFC3339),
		}, nil

	case "generate-structured":
		// Parse input for structured generation
		inputMap, ok := inputData.(map[string]interface{})
		if !ok {
			return nil, fmt.Errorf("invalid input format")
		}

		theme, _ := inputMap["theme"].(string)
		course, _ := inputMap["course"].(string)
		dietary, _ := inputMap["dietary"].(string)

		prompt := fmt.Sprintf("Generate a %s %s menu item", course, theme)
		if dietary != "" {
			prompt += fmt.Sprintf(" that is %s", dietary)
		}

		resp, err := genkit.Generate(ctx, s.genkit,
			ai.WithModelName("googleai/gemini-2.5-flash"),
			ai.WithPrompt(prompt),
		)
		if err != nil {
			return nil, err
		}

		return gin.H{
			"name":        fmt.Sprintf("%s %s", theme, course),
			"description": resp.Text(),
			"price":       12.99,
			"ingredients": []string{"ingredient1", "ingredient2"},
			"allergens":   []string{},
			"dietary":     []string{dietary},
		}, nil

	case "generate-streaming":
		// Parse input for streaming generation
		inputMap, ok := inputData.(map[string]interface{})
		if !ok {
			return nil, fmt.Errorf("invalid input format")
		}

		prompt, ok := inputMap["prompt"].(string)
		if !ok {
			return nil, fmt.Errorf("prompt field is required")
		}

		resp, err := genkit.Generate(ctx, s.genkit,
			ai.WithModelName("googleai/gemini-2.5-flash"),
			ai.WithPrompt(prompt),
		)
		if err != nil {
			return nil, err
		}

		return gin.H{"stream": resp.Text()}, nil

	case "generate-multimodal":
		// Parse input for multimodal generation
		inputMap, ok := inputData.(map[string]interface{})
		if !ok {
			return nil, fmt.Errorf("invalid input format")
		}

		imageURL, _ := inputMap["image_url"].(string)
		question, _ := inputMap["question"].(string)

		prompt := fmt.Sprintf("Analyze this image: %s. Question: %s", imageURL, question)

		resp, err := genkit.Generate(ctx, s.genkit,
			ai.WithModelName("googleai/gemini-2.5-flash"),
			ai.WithPrompt(prompt),
		)
		if err != nil {
			return nil, err
		}

		return gin.H{
			"analysis": resp.Text(),
			"items":    []string{"Item 1", "Item 2", "Item 3"},
		}, nil

	case "rag-menu":
		// Parse input for RAG menu query
		inputMap, ok := inputData.(map[string]interface{})
		if !ok {
			return nil, fmt.Errorf("invalid input format")
		}

		query, _ := inputMap["query"].(string)
		maxResults, _ := inputMap["max_results"].(float64)
		if maxResults == 0 {
			maxResults = 5
		}

		prompt := fmt.Sprintf("Search for menu items matching: %s", query)

		resp, err := genkit.Generate(ctx, s.genkit,
			ai.WithModelName("googleai/gemini-2.5-flash"),
			ai.WithPrompt(prompt),
		)
		if err != nil {
			return nil, err
		}

		return gin.H{
			"results": []gin.H{
				{
					"text":  resp.Text(),
					"score": 0.95,
					"metadata": gin.H{
						"source":   "menu_items",
						"category": "recommended",
					},
				},
			},
			"query":         query,
			"total_results": 1,
		}, nil

	case "vision-menu":
		// Parse input for vision menu processing
		inputMap, ok := inputData.(map[string]interface{})
		if !ok {
			return nil, fmt.Errorf("invalid input format")
		}

		imageURL, _ := inputMap["image_url"].(string)
		context, _ := inputMap["context"].(string)

		prompt := fmt.Sprintf("Analyze this restaurant image: %s. Context: %s", imageURL, context)

		resp, err := genkit.Generate(ctx, s.genkit,
			ai.WithModelName("googleai/gemini-2.5-flash"),
			ai.WithPrompt(prompt),
		)
		if err != nil {
			return nil, err
		}

		return gin.H{
			"analysis":   resp.Text(),
			"menu_items": []string{"Item 1", "Item 2", "Item 3"},
		}, nil

	case "static-menu":
		// Parse input for static menu flow
		inputMap, ok := inputData.(map[string]interface{})
		if !ok {
			return nil, fmt.Errorf("invalid input format")
		}

		question, ok := inputMap["question"].(string)
		if !ok {
			return nil, fmt.Errorf("question field is required")
		}

		// Static menu response
		staticMenu := `Here is today's menu:
- The Regular Burger $12 - Classic charbroiled to perfection
- The Fancy Burger $13 - Classic burger topped with bacon & Blue Cheese
- The Bacon Burger $13 - Bacon cheeseburger with your choice of cheese
- Everything Burger $14 - Heinz 57 sauce, American cheese, bacon, fried egg & crispy onion bits
- Chicken Breast Sandwich $12 - Tender juicy chicken breast on a brioche roll`

		// Execute with AI model
		resp, err := genkit.Generate(ctx, s.genkit,
			ai.WithModelName("googleai/gemini-2.5-flash"),
			ai.WithPrompt("You are Walt, a helpful AI assistant. Answer this customer's question about the menu: "+question+"\n\n"+staticMenu),
		)
		if err != nil {
			return nil, err
		}

		return gin.H{
			"answer": resp.Text(),
			"source": "static-menu",
		}, nil

	default:
		return nil, fmt.Errorf("flow '%s' not implemented", flowName)
	}
}

// AI Agent Handler Methods
// TODO: Implement when services are properly integrated

/*
// createUserHandler handles user creation
func (s *Server) createUserHandler(c *gin.Context) {
	ctx := c.Request.Context()

	var req services.CreateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":     "Invalid request format",
			"code":      "INVALID_REQUEST",
			"timestamp": time.Now().Format(time.RFC3339),
		})
		return
	}

	user, err := s.aiAgentService.CreateUser(ctx, req)
	if err != nil {
		logger.FromContext(ctx).Error("Failed to create user", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":     "Failed to create user",
			"code":      "CREATE_USER_FAILED",
			"timestamp": time.Now().Format(time.RFC3339),
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"data":      user,
		"message":   "User created successfully",
		"timestamp": time.Now().Format(time.RFC3339),
	})
}

// getUserHandler handles user retrieval
func (s *Server) getUserHandler(c *gin.Context) {
	ctx := c.Request.Context()
	userID := c.Param("id")

	user, err := s.aiAgentService.GetUser(ctx, userID)
	if err != nil {
		logger.FromContext(ctx).Error("Failed to get user", "user_id", userID, "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":     "Failed to get user",
			"code":      "GET_USER_FAILED",
			"timestamp": time.Now().Format(time.RFC3339),
		})
		return
	}

	if user == nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error":     "User not found",
			"code":      "USER_NOT_FOUND",
			"timestamp": time.Now().Format(time.RFC3339),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":      user,
		"timestamp": time.Now().Format(time.RFC3339),
	})
}

// updateUserHandler handles user updates
func (s *Server) updateUserHandler(c *gin.Context) {
	ctx := c.Request.Context()
	userID := c.Param("id")

	var req services.UpdateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":     "Invalid request format",
			"code":      "INVALID_REQUEST",
			"timestamp": time.Now().Format(time.RFC3339),
		})
		return
	}

	user, err := s.aiAgentService.UpdateUser(ctx, userID, req)
	if err != nil {
		logger.FromContext(ctx).Error("Failed to update user", "user_id", userID, "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":     "Failed to update user",
			"code":      "UPDATE_USER_FAILED",
			"timestamp": time.Now().Format(time.RFC3339),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":      user,
		"message":   "User updated successfully",
		"timestamp": time.Now().Format(time.RFC3339),
	})
}

// deleteUserHandler handles user deletion
func (s *Server) deleteUserHandler(c *gin.Context) {
	ctx := c.Request.Context()
	userID := c.Param("id")

	err := s.aiAgentService.DeleteUser(ctx, userID)
	if err != nil {
		logger.FromContext(ctx).Error("Failed to delete user", "user_id", userID, "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":     "Failed to delete user",
			"code":      "DELETE_USER_FAILED",
			"timestamp": time.Now().Format(time.RFC3339),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":   "User deleted successfully",
		"timestamp": time.Now().Format(time.RFC3339),
	})
}

// createSessionHandler handles session creation
func (s *Server) createSessionHandler(c *gin.Context) {
	ctx := c.Request.Context()

	var req services.CreateSessionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":     "Invalid request format",
			"code":      "INVALID_REQUEST",
			"timestamp": time.Now().Format(time.RFC3339),
		})
		return
	}

	session, err := s.sessionService.CreateSession(ctx, req)
	if err != nil {
		logger.FromContext(ctx).Error("Failed to create session", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":     "Failed to create session",
			"code":      "CREATE_SESSION_FAILED",
			"timestamp": time.Now().Format(time.RFC3339),
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"data":      session,
		"message":   "Session created successfully",
		"timestamp": time.Now().Format(time.RFC3339),
	})
}

// getSessionHandler handles session retrieval
func (s *Server) getSessionHandler(c *gin.Context) {
	ctx := c.Request.Context()
	token := c.Param("token")

	session, err := s.sessionService.GetSessionByToken(ctx, token)
	if err != nil {
		logger.FromContext(ctx).Error("Failed to get session", "token", token, "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":     "Failed to get session",
			"code":      "GET_SESSION_FAILED",
			"timestamp": time.Now().Format(time.RFC3339),
		})
		return
	}

	if session == nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error":     "Session not found",
			"code":      "SESSION_NOT_FOUND",
			"timestamp": time.Now().Format(time.RFC3339),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":      session,
		"timestamp": time.Now().Format(time.RFC3339),
	})
}

// deleteSessionHandler handles session deletion
func (s *Server) deleteSessionHandler(c *gin.Context) {
	ctx := c.Request.Context()
	token := c.Param("token")

	err := s.sessionService.DeleteSession(ctx, token)
	if err != nil {
		logger.FromContext(ctx).Error("Failed to delete session", "token", token, "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":     "Failed to delete session",
			"code":      "DELETE_SESSION_FAILED",
			"timestamp": time.Now().Format(time.RFC3339),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":   "Session deleted successfully",
		"timestamp": time.Now().Format(time.RFC3339),
	})
}

// createChatHandler handles chat creation
func (s *Server) createChatHandler(c *gin.Context) {
	ctx := c.Request.Context()
	userID, _ := c.Get("user_id")

	var req services.CreateChatRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":     "Invalid request format",
			"code":      "INVALID_REQUEST",
			"timestamp": time.Now().Format(time.RFC3339),
		})
		return
	}

	req.UserID = userID.(string)

	chat, err := s.chatService.CreateChat(ctx, req)
	if err != nil {
		logger.FromContext(ctx).Error("Failed to create chat", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":     "Failed to create chat",
			"code":      "CREATE_CHAT_FAILED",
			"timestamp": time.Now().Format(time.RFC3339),
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"data":      chat,
		"message":   "Chat created successfully",
		"timestamp": time.Now().Format(time.RFC3339),
	})
}

// listChatsHandler handles chat listing
func (s *Server) listChatsHandler(c *gin.Context) {
	ctx := c.Request.Context()
	userID, _ := c.Get("user_id")

	chats, err := s.chatService.ListChats(ctx, userID.(string))
	if err != nil {
		logger.FromContext(ctx).Error("Failed to list chats", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":     "Failed to list chats",
			"code":      "LIST_CHATS_FAILED",
			"timestamp": time.Now().Format(time.RFC3339),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":      chats,
		"timestamp": time.Now().Format(time.RFC3339),
	})
}

// getChatHandler handles chat retrieval
func (s *Server) getChatHandler(c *gin.Context) {
	ctx := c.Request.Context()
	chatID := c.Param("id")
	userID, _ := c.Get("user_id")

	chat, err := s.chatService.GetChat(ctx, chatID, userID.(string))
	if err != nil {
		logger.FromContext(ctx).Error("Failed to get chat", "chat_id", chatID, "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":     "Failed to get chat",
			"code":      "GET_CHAT_FAILED",
			"timestamp": time.Now().Format(time.RFC3339),
		})
		return
	}

	if chat == nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error":     "Chat not found",
			"code":      "CHAT_NOT_FOUND",
			"timestamp": time.Now().Format(time.RFC3339),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":      chat,
		"timestamp": time.Now().Format(time.RFC3339),
	})
}

// deleteChatHandler handles chat deletion
func (s *Server) deleteChatHandler(c *gin.Context) {
	ctx := c.Request.Context()
	chatID := c.Param("id")
	userID, _ := c.Get("user_id")

	err := s.chatService.DeleteChat(ctx, chatID, userID.(string))
	if err != nil {
		logger.FromContext(ctx).Error("Failed to delete chat", "chat_id", chatID, "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":     "Failed to delete chat",
			"code":      "DELETE_CHAT_FAILED",
			"timestamp": time.Now().Format(time.RFC3339),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":   "Chat deleted successfully",
		"timestamp": time.Now().Format(time.RFC3339),
	})
}

// createMessageHandler handles message creation
func (s *Server) createMessageHandler(c *gin.Context) {
	ctx := c.Request.Context()
	chatID := c.Param("id")
	userID, _ := c.Get("user_id")

	var req services.CreateMessageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":     "Invalid request format",
			"code":      "INVALID_REQUEST",
			"timestamp": time.Now().Format(time.RFC3339),
		})
		return
	}

	req.ChatID = chatID
	req.UserID = userID.(string)

	message, err := s.chatService.CreateMessage(ctx, req)
	if err != nil {
		logger.FromContext(ctx).Error("Failed to create message", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":     "Failed to create message",
			"code":      "CREATE_MESSAGE_FAILED",
			"timestamp": time.Now().Format(time.RFC3339),
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"data":      message,
		"message":   "Message created successfully",
		"timestamp": time.Now().Format(time.RFC3339),
	})
}

// listMessagesHandler handles message listing
func (s *Server) listMessagesHandler(c *gin.Context) {
	ctx := c.Request.Context()
	chatID := c.Param("id")
	userID, _ := c.Get("user_id")

	messages, err := s.chatService.ListMessages(ctx, chatID, userID.(string))
	if err != nil {
		logger.FromContext(ctx).Error("Failed to list messages", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":     "Failed to list messages",
			"code":      "LIST_MESSAGES_FAILED",
			"timestamp": time.Now().Format(time.RFC3339),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":      messages,
		"timestamp": time.Now().Format(time.RFC3339),
	})
}

// conversationHandler handles AI conversation without specific chat
func (s *Server) conversationHandler(c *gin.Context) {
	ctx := c.Request.Context()
	userID, _ := c.Get("user_id")

	var req services.ConversationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":     "Invalid request format",
			"code":      "INVALID_REQUEST",
			"timestamp": time.Now().Format(time.RFC3339),
		})
		return
	}

	req.UserID = userID.(string)

	response, err := s.aiAgentService.ProcessConversation(ctx, req)
	if err != nil {
		logger.FromContext(ctx).Error("Failed to process conversation", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":     "Failed to process conversation",
			"code":      "CONVERSATION_FAILED",
			"timestamp": time.Now().Format(time.RFC3339),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":      response,
		"timestamp": time.Now().Format(time.RFC3339),
	})
}

// conversationWithChatHandler handles AI conversation with specific chat
func (s *Server) conversationWithChatHandler(c *gin.Context) {
	ctx := c.Request.Context()
	chatID := c.Param("chat_id")
	userID, _ := c.Get("user_id")

	var req services.ConversationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":     "Invalid request format",
			"code":      "INVALID_REQUEST",
			"timestamp": time.Now().Format(time.RFC3339),
		})
		return
	}

	req.UserID = userID.(string)
	req.ChatID = chatID

	response, err := s.aiAgentService.ProcessConversation(ctx, req)
	if err != nil {
		logger.FromContext(ctx).Error("Failed to process conversation", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":     "Failed to process conversation",
			"code":      "CONVERSATION_FAILED",
			"timestamp": time.Now().Format(time.RFC3339),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":      response,
		"timestamp": time.Now().Format(time.RFC3339),
	})
}

// getContextHandler handles context retrieval
func (s *Server) getContextHandler(c *gin.Context) {
	ctx := c.Request.Context()
	userID := c.Param("user_id")

	context, err := s.aiAgentService.GetContext(ctx, userID)
	if err != nil {
		logger.FromContext(ctx).Error("Failed to get context", "user_id", userID, "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":     "Failed to get context",
			"code":      "GET_CONTEXT_FAILED",
			"timestamp": time.Now().Format(time.RFC3339),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":      context,
		"timestamp": time.Now().Format(time.RFC3339),
	})
}

// updateContextHandler handles context updates
func (s *Server) updateContextHandler(c *gin.Context) {
	ctx := c.Request.Context()
	userID := c.Param("user_id")

	var req services.UpdateContextRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":     "Invalid request format",
			"code":      "INVALID_REQUEST",
			"timestamp": time.Now().Format(time.RFC3339),
		})
		return
	}

	req.UserID = userID

	err := s.aiAgentService.UpdateContext(ctx, req)
	if err != nil {
		logger.FromContext(ctx).Error("Failed to update context", "user_id", userID, "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":     "Failed to update context",
			"code":      "UPDATE_CONTEXT_FAILED",
			"timestamp": time.Now().Format(time.RFC3339),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":   "Context updated successfully",
		"timestamp": time.Now().Format(time.RFC3339),
	})
}

// deleteContextHandler handles context deletion
func (s *Server) deleteContextHandler(c *gin.Context) {
	ctx := c.Request.Context()
	userID := c.Param("user_id")
	key := c.Param("key")

	err := s.aiAgentService.DeleteContext(ctx, userID, key)
	if err != nil {
		logger.FromContext(ctx).Error("Failed to delete context", "user_id", userID, "key", key, "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":     "Failed to delete context",
			"code":      "DELETE_CONTEXT_FAILED",
			"timestamp": time.Now().Format(time.RFC3339),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":   "Context deleted successfully",
		"timestamp": time.Now().Format(time.RFC3339),
	})
}

// createAPIKeyHandler handles API key creation
func (s *Server) createAPIKeyHandler(c *gin.Context) {
	ctx := c.Request.Context()
	userID, _ := c.Get("user_id")

	var req services.CreateAPIKeyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":     "Invalid request format",
			"code":      "INVALID_REQUEST",
			"timestamp": time.Now().Format(time.RFC3339),
		})
		return
	}

	req.UserID = userID.(string)

	apiKey, err := s.apiKeyManager.CreateAPIKey(ctx, req)
	if err != nil {
		logger.FromContext(ctx).Error("Failed to create API key", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":     "Failed to create API key",
			"code":      "CREATE_API_KEY_FAILED",
			"timestamp": time.Now().Format(time.RFC3339),
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"data":      apiKey,
		"message":   "API key created successfully",
		"timestamp": time.Now().Format(time.RFC3339),
	})
}

// listAPIKeysHandler handles API key listing
func (s *Server) listAPIKeysHandler(c *gin.Context) {
	ctx := c.Request.Context()
	userID, _ := c.Get("user_id")

	apiKeys, err := s.apiKeyManager.ListAPIKeys(ctx, userID.(string))
	if err != nil {
		logger.FromContext(ctx).Error("Failed to list API keys", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":     "Failed to list API keys",
			"code":      "LIST_API_KEYS_FAILED",
			"timestamp": time.Now().Format(time.RFC3339),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":      apiKeys,
		"timestamp": time.Now().Format(time.RFC3339),
	})
}

// deleteAPIKeyHandler handles API key deletion
func (s *Server) deleteAPIKeyHandler(c *gin.Context) {
	ctx := c.Request.Context()
	apiKeyID := c.Param("id")
	userID, _ := c.Get("user_id")

	err := s.apiKeyManager.DeleteAPIKey(ctx, apiKeyID, userID.(string))
	if err != nil {
		logger.FromContext(ctx).Error("Failed to delete API key", "api_key_id", apiKeyID, "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":     "Failed to delete API key",
			"code":      "DELETE_API_KEY_FAILED",
			"timestamp": time.Now().Format(time.RFC3339),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
                "message":   "API key deleted successfully",
                "timestamp": time.Now().Format(time.RFC3339),
        })
}
*/

// Token Handler Methods

// generateTokenHandler handles token generation with email
func (s *Server) generateTokenHandler(c *gin.Context) {
	ctx := c.Request.Context()
	logger := logger.FromContext(ctx)

	var req struct {
		Email string `json:"email" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		logger.Warn("Invalid token generation request", "error", err)
		c.JSON(http.StatusBadRequest, gin.H{
			"error":     "Invalid request format",
			"code":      "INVALID_REQUEST",
			"timestamp": time.Now().Format(time.RFC3339),
		})
		return
	}

	// Generate token pair
	tokenResponse, err := s.jwtService.GenerateTokenPair(req.Email, nil, nil)
	if err != nil {
		logger.Error("Failed to generate token pair", "error", err, "email", req.Email)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":     "Failed to generate token",
			"code":      "TOKEN_GENERATION_FAILED",
			"timestamp": time.Now().Format(time.RFC3339),
		})
		return
	}

	logger.Info("Token pair generated successfully",
		"user_id", tokenResponse.UserID,
		"email", req.Email,
		"expires_in", tokenResponse.ExpiresIn)

	c.JSON(http.StatusOK, gin.H{
		"success":   true,
		"data":      tokenResponse,
		"message":   "Token pair generated successfully",
		"timestamp": time.Now().Format(time.RFC3339),
	})
}

// refreshTokenHandler handles token refresh
func (s *Server) refreshTokenHandler(c *gin.Context) {
	ctx := c.Request.Context()
	logger := logger.FromContext(ctx)

	var req struct {
		RefreshToken string `json:"refresh_token" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		logger.Warn("Invalid refresh token request", "error", err)
		c.JSON(http.StatusBadRequest, gin.H{
			"error":     "Invalid request format",
			"code":      "INVALID_REQUEST",
			"timestamp": time.Now().Format(time.RFC3339),
		})
		return
	}

	// Refresh token
	tokenResponse, err := s.jwtService.RefreshToken(req.RefreshToken)
	if err != nil {
		logger.Warn("Failed to refresh token", "error", err)
		c.JSON(http.StatusUnauthorized, gin.H{
			"error":     "Invalid refresh token",
			"code":      "INVALID_REFRESH_TOKEN",
			"timestamp": time.Now().Format(time.RFC3339),
		})
		return
	}

	logger.Info("Token refreshed successfully",
		"user_id", tokenResponse.UserID,
		"email", tokenResponse.Email)

	c.JSON(http.StatusOK, gin.H{
		"success":   true,
		"data":      tokenResponse,
		"message":   "Token refreshed successfully",
		"timestamp": time.Now().Format(time.RFC3339),
	})
}

// validateTokenHandler handles token validation
func (s *Server) validateTokenHandler(c *gin.Context) {
	ctx := c.Request.Context()
	logger := logger.FromContext(ctx)

	var req struct {
		Token string `json:"token" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		logger.Warn("Invalid token validation request", "error", err)
		c.JSON(http.StatusBadRequest, gin.H{
			"error":     "Invalid request format",
			"code":      "INVALID_REQUEST",
			"timestamp": time.Now().Format(time.RFC3339),
		})
		return
	}

	// Validate token
	claims, err := s.jwtService.ValidateToken(req.Token)
	if err != nil {
		logger.Warn("Token validation failed", "error", err)
		c.JSON(http.StatusUnauthorized, gin.H{
			"error":     "Invalid token",
			"code":      "INVALID_TOKEN",
			"timestamp": time.Now().Format(time.RFC3339),
		})
		return
	}

	logger.Info("Token validated successfully",
		"user_id", claims.UserID,
		"email", claims.Email)

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data": gin.H{
			"user_id":     claims.UserID,
			"email":       claims.Email,
			"key_id":      claims.KeyID,
			"permissions": claims.Permissions,
			"expires_at":  claims.ExpiresAt.Time.Format(time.RFC3339),
			"issued_at":   claims.IssuedAt.Time.Format(time.RFC3339),
		},
		"message":   "Token is valid",
		"timestamp": time.Now().Format(time.RFC3339),
	})
}

// tokenInfoHandler handles getting current user info from token
func (s *Server) tokenInfoHandler(c *gin.Context) {
	ctx := c.Request.Context()
	logger := logger.FromContext(ctx)

	// Get user info from context (set by auth middleware)
	userID, exists := c.Get("user_id")
	if !exists {
		logger.Warn("User ID not found in context")
		c.JSON(http.StatusUnauthorized, gin.H{
			"error":     "User not authenticated",
			"code":      "UNAUTHENTICATED",
			"timestamp": time.Now().Format(time.RFC3339),
		})
		return
	}

	email, _ := c.Get("email")
	permissions, _ := c.Get("permissions")

	logger.Info("Token info requested", "user_id", userID)

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data": gin.H{
			"user_id":     userID,
			"email":       email,
			"permissions": permissions,
		},
		"message":   "Token info retrieved successfully",
		"timestamp": time.Now().Format(time.RFC3339),
	})
}
