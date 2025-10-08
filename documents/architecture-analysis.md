# Architecture Analysis for Q-MAW

## Overview

Q-MAW (AI-Powered Menu Management System) follows a clean, layered architecture designed for the hospitality industry with developer optimization focus. This document provides comprehensive analysis of the system architecture, design patterns, and implementation details.

## Current Implementation Status

**✅ FULLY FUNCTIONAL WITH AI AGENT PATTERN** - All core components are implemented and working correctly, including complete AI Agent Pattern with session management, chat history, and context memory.

## System Architecture

### High-Level Architecture

```
┌─────────────────────────────────────────────────────────────────┐
│                          Client Layer                           │
├─────────────────────────────────────────────────────────────────┤
│  Web Clients  │  Mobile Apps  │  MCP Clients  │  API Clients   │
└─────────────────────────────────────────────────────────────────┘
                                   │
┌─────────────────────────────────────────────────────────────────┐
│                      API Gateway Layer                         │
├─────────────────────────────────────────────────────────────────┤
│           HTTP Server (Gin) │ MCP Server │ Health Checks       │
└─────────────────────────────────────────────────────────────────┘
                                   │
┌─────────────────────────────────────────────────────────────────┐
│                      Business Logic Layer                      │
├─────────────────────────────────────────────────────────────────┤
│  AI Flows  │  Prompt Management  │  Tool Execution  │  Workflows │
└─────────────────────────────────────────────────────────────────┘
                                   │
┌─────────────────────────────────────────────────────────────────┐
│                      Integration Layer                         │
├─────────────────────────────────────────────────────────────────┤
│   Genkit Framework  │  Google AI  │  Vector Stores  │  MCP SDK  │
└─────────────────────────────────────────────────────────────────┘
                                   │
┌─────────────────────────────────────────────────────────────────┐
│                       Data Layer                               │
├─────────────────────────────────────────────────────────────────┤
│  PostgreSQL  │  Vector DB  │  File System  │  Cache  │  Logs   │
└─────────────────────────────────────────────────────────────────┘
```

### Core Components

#### 1. Entry Points (`cmd/`)

**Main Application (`cmd/main.go`)**
- Primary application entry point
- Initializes all system components
- Manages application lifecycle
- Implements graceful shutdown

```go
// Key initialization pattern
func main() {
    ctx := context.Background()
    cfg := config.Load()
    
    // Initialize Genkit with plugins
    g := genkit.Init(ctx,
        genkit.WithPlugins(&googlegenai.GoogleAI{}),
        genkit.WithPromptDir(cfg.Genkit.PromptDir),
    )
    
    // Setup flows and start server
    setupFlows(g)
    server.Start()
}
```

**MCP Server (`cmd/mcp-server/main.go`)**
- Dedicated MCP server implementation
- Exposes AI tools via Model Context Protocol
- Supports stdio transport for client communication
- Implements timeout handling and error recovery

**MCP Self-Host (`cmd/mcp-self-host/main.go`)**
- Advanced MCP self-hosting pattern
- Acts as both MCP server and client
- Demonstrates resource and tool exposure
- Enables complex AI workflow orchestration

#### 2. Configuration System (`internal/config/`)

**Design Principles:**
- Environment-based configuration
- Type-safe configuration structs
- Default value management
- Validation and error handling

**Configuration Structure:**
```go
type Config struct {
    Server   ServerConfig   `json:"server"`
    AI       AIConfig       `json:"ai"`
    Genkit   GenkitConfig   `json:"genkit"`
    Database DatabaseConfig `json:"database"`
    MCP      MCPConfig      `json:"mcp"`
}
```

**Logging Integration:**
```go
func Load() *Config {
    cfg := &Config{}
    // Load configuration logic
    logger.FromContext(context.Background()).Info("Configuration loaded successfully",
        "environment", cfg.Genkit.Environment,
        "server_port", cfg.Server.Port,
    )
    return cfg
}
```

#### 3. Server Layer (`internal/server/`)

**HTTP Server Implementation:**
- Built on Gin framework for performance
- RESTful API design
- Structured logging with context
- Health checks and monitoring endpoints

**Key Features:**
- Flow execution endpoints
- Vanilla generation endpoint
- API documentation endpoint
- Error handling middleware
- Request/response logging

**Server Architecture:**
```go
type Server struct {
    config *config.Config
    genkit *genkit.Genkit
    router *gin.Engine
}

func (s *Server) setupRoutes() {
    s.router.GET("/health", s.healthHandler)
    s.router.GET("/api/flows", s.apiDocsHandler)
    s.router.POST("/flow/:flowName", s.executeFlowHandler)
    s.router.POST("/vanilla", s.vanillaHandler)
}
```

#### 4. AI Flow Management (`internal/flows/`)

**Flow Types and Patterns:**

**Prompt-Based Flows (`flows/dotprompt.go`)**
- Uses `.prompt` files for template management
- Supports YAML frontmatter for metadata
- Dynamic argument injection
- Context-aware processing

**Workflow Flows (`flows/tools.go`)**
- Development workflow assistance
- Code review and analysis
- Testing standards generation
- Project management guidance

**TTS Flows (`flows/basic.go`)**
- Text-to-speech generation
- Audio file management
- Voice interaction support
- Multi-language support

**Advanced Flows (`flows/advanced.go`)**
- Multi-modal processing
- Streaming generation
- Structured output
- Complex data transformation

**Flow Manager Pattern:**
```go
type PromptBasedFlowManager struct {
    genkit *genkit.Genkit
}

func (m *PromptBasedFlowManager) SetupPromptBasedFlows() {
    // Register flows with proper error handling
    genkit.DefineFlow(m.genkit, "menu-assistant", m.menuAssistantFlow)
    genkit.DefineFlow(m.genkit, "vision-menu-reader", m.visionMenuReaderFlow)
    
    logger.FromContext(context.Background()).Info("Prompt-based flows registered successfully")
}
```

#### 5. Data Management (`internal/database/`)

**Database Layer:**
- PostgreSQL with pgvector for vector operations
- Automatic schema management
- Connection pooling and retry logic
- Structured logging for all operations

**Vector Store Integration:**
- Local vector store fallback
- Embedding generation and storage
- Similarity search capabilities
- Auto-indexing for existing data

**Database Operations:**
```go
func (db *Database) SetupDatabase(ctx context.Context) error {
    if err := db.createTables(ctx); err != nil {
        logger.FromContext(ctx).Error("Failed to create tables", "error", err)
        return fmt.Errorf("table creation failed: %w", err)
    }
    
    logger.FromContext(ctx).Info("Database setup completed successfully")
    return nil
}
```

#### 6. MCP Integration (`internal/mcp/`)

**MCP Client (`mcp/client.go`)**
- Single MCP server connection management
- Tool discovery and execution
- Error handling and retry logic
- Timeout management

**MCP Manager (`mcp/manager.go`)**
- Multiple MCP server orchestration
- Server lifecycle management
- Tool aggregation and routing
- Load balancing and failover

**MCP Architecture Pattern:**
```go
type MCPClient struct {
    config     MCPServerConfig
    connection *mcp.Connection
    tools      map[string]*ToolInfo
}

func (c *MCPClient) Connect(ctx context.Context) error {
    // Connection logic with proper error handling
    logger.FromContext(ctx).Info("Connected to MCP server", "name", c.config.Name)
    return nil
}
```

#### 7. Type System (`internal/types/`)

**Centralized Type Definitions:**
- Request/response structures
- Flow input/output types
- Configuration types
- Error types

**Type Safety Features:**
- JSON serialization tags
- Validation rules
- Documentation strings
- Default value handling

## Design Patterns

### 1. Dependency Injection

**Constructor Pattern:**
```go
func NewServer(cfg *config.Config, g *genkit.Genkit) *Server {
    return &Server{
        config: cfg,
        genkit: g,
        router: gin.New(),
    }
}
```

**Benefits:**
- Testability through mock injection
- Loose coupling between components
- Configuration flexibility
- Clear dependency relationships

### 2. Factory Pattern

**Flow Manager Factories:**
```go
func NewPromptBasedFlowManager(g *genkit.Genkit) *PromptBasedFlowManager {
    return &PromptBasedFlowManager{genkit: g}
}
```

**Usage:**
- Consistent object creation
- Encapsulated initialization logic
- Type safety guarantees
- Resource management

### 3. Strategy Pattern

**Flow Execution Strategies:**
- Prompt-based execution
- Tool-based execution
- Streaming execution
- Batch execution

**Implementation:**
```go
type FlowExecutor interface {
    Execute(ctx context.Context, input interface{}) (interface{}, error)
}

type PromptFlowExecutor struct {
    prompt *ai.Prompt
}

func (e *PromptFlowExecutor) Execute(ctx context.Context, input interface{}) (interface{}, error) {
    // Prompt-specific execution logic
    return e.prompt.Execute(ctx, ai.WithInput(input))
}
```

### 4. Observer Pattern

**Logging and Monitoring:**
- Structured logging throughout execution
- Performance metrics collection
- Error tracking and reporting
- Health status monitoring

### 5. Adapter Pattern

**MCP Integration:**
- Adapts different MCP server interfaces
- Unifies tool execution patterns
- Handles protocol differences
- Provides consistent error handling

## Error Handling Strategy

### 1. Structured Error Types

```go
type FlowError struct {
    FlowName string
    Input    interface{}
    Cause    error
    Context  map[string]interface{}
}

func (e *FlowError) Error() string {
    return fmt.Sprintf("flow %s failed: %v", e.FlowName, e.Cause)
}
```

### 2. Context-Aware Error Logging

```go
func executeFlow(ctx context.Context, flowName string, input interface{}) (interface{}, error) {
    start := time.Now()
    defer func() {
        duration := time.Since(start)
        logger.FromContext(ctx).Info("Flow execution completed",
            "flow_name", flowName,
            "duration_ms", duration.Milliseconds(),
        )
    }()
    
    result, err := flow.Execute(ctx, input)
    if err != nil {
        logger.FromContext(ctx).Error("Flow execution failed",
            "flow_name", flowName,
            "error", err,
            "input", input,
        )
        return nil, &FlowError{
            FlowName: flowName,
            Input:    input,
            Cause:    err,
        }
    }
    
    return result, nil
}
```

### 3. Timeout Handling

```go
func executeWithTimeout(ctx context.Context, operation func(context.Context) error) error {
    ctxTimeout, cancel := context.WithTimeout(ctx, 5*time.Minute)
    defer cancel()
    
    done := make(chan error, 1)
    go func() {
        done <- operation(ctxTimeout)
    }()
    
    select {
    case err := <-done:
        return err
    case <-ctxTimeout.Done():
        logger.FromContext(ctx).Warn("Operation timed out")
        return context.DeadlineExceeded
    }
}
```

## Performance Considerations

### 1. Concurrent Processing

**Goroutine Management:**
- Bounded concurrency for AI operations
- Worker pool patterns for batch processing
- Context cancellation for cleanup
- Resource pooling for efficiency

### 2. Caching Strategy

**Multi-Level Caching:**
- In-memory caching for frequently accessed data
- Redis caching for distributed scenarios
- File system caching for large assets
- AI response caching for repeated queries

### 3. Connection Pooling

**Database Connections:**
- PostgreSQL connection pooling
- Connection lifecycle management
- Health check integration
- Automatic reconnection

**HTTP Connections:**
- Keep-alive connections for external APIs
- Connection timeout configuration
- Retry logic with exponential backoff
- Circuit breaker pattern

### 4. Memory Management

**Resource Cleanup:**
- Proper context cancellation
- Database connection cleanup
- File handle management
- Goroutine lifecycle management

## Security Architecture

### 1. Input Validation

**Request Validation:**
- JSON schema validation
- Parameter sanitization
- SQL injection prevention
- XSS protection

### 2. Authentication & Authorization

**Current State:**
- Development mode without authentication
- Preparation for production authentication
- Role-based access control design
- API key management structure

**Future Implementation:**
```go
type AuthMiddleware struct {
    jwtSecret []byte
    roles     map[string][]string
}

func (m *AuthMiddleware) ValidateToken(ctx *gin.Context) {
    token := ctx.GetHeader("Authorization")
    // JWT validation logic
    logger.FromContext(ctx.Request.Context()).Info("Token validated",
        "user_id", userID,
        "roles", userRoles,
    )
}
```

### 3. Data Protection

**Sensitive Data Handling:**
- Environment variable management
- Secret rotation capabilities
- Encrypted storage for sensitive data
- Audit logging for data access

## Monitoring and Observability

### 1. Structured Logging

**Logging Standards:**
- Consistent log format across all components
- Context propagation through request lifecycle
- Performance metrics logging
- Error tracking with stack traces

**Log Levels:**
- **Debug**: Detailed execution information
- **Info**: Successful operations and milestones
- **Warn**: Non-critical issues and fallbacks
- **Error**: Failed operations requiring attention

### 2. Health Monitoring

**Health Check Implementation:**
```go
func (s *Server) healthHandler(c *gin.Context) {
    ctx := c.Request.Context()
    
    health := gin.H{
        "status":      "healthy",
        "timestamp":   time.Now().UTC(),
        "version":     "1.0.0",
        "environment": s.config.Genkit.Environment,
    }
    
    // Add component health checks
    if s.database != nil {
        if err := s.database.Ping(ctx); err != nil {
            health["database"] = "unhealthy"
            health["status"] = "degraded"
            logger.FromContext(ctx).Warn("Database health check failed", "error", err)
        } else {
            health["database"] = "healthy"
        }
    }
    
    logger.FromContext(ctx).Debug("Health check requested",
        "remote_addr", c.Request.RemoteAddr,
        "status", health["status"],
    )
    
    c.JSON(http.StatusOK, health)
}
```

### 3. Performance Metrics

**Key Metrics:**
- Request/response times
- Flow execution duration
- AI service latency
- Database query performance
- Memory and CPU usage
- Error rates and patterns

## Scalability Design

### 1. Horizontal Scaling

**Stateless Design:**
- No server-side session storage
- Database-backed state management
- Load balancer friendly architecture
- Container orchestration ready

### 2. Vertical Scaling

**Resource Optimization:**
- Efficient memory usage patterns
- CPU-bound operation optimization
- I/O operation batching
- Connection pooling

### 3. AI Service Scaling

**Model Management:**
- Multiple model support
- Load balancing across AI services
- Quota management and throttling
- Fallback model configuration

## Development Workflow

### 1. Code Organization

**Clean Architecture Principles:**
- Clear separation of concerns
- Dependency inversion
- Interface-based design
- Testable components

### 2. Testing Strategy

**Test Pyramid:**
- Unit tests for business logic
- Integration tests for API endpoints
- End-to-end tests for user workflows
- Performance tests for scalability

### 3. Deployment Pipeline

**CI/CD Integration:**
- Automated testing on commits
- Code quality checks
- Security scanning
- Automated deployment to staging
- Production deployment with approval

## Future Architecture Considerations

### 1. Microservices Evolution

**Service Decomposition:**
- Menu management service
- AI processing service
- User management service
- Notification service

### 2. Event-Driven Architecture

**Event Streaming:**
- Async processing for heavy operations
- Event sourcing for audit trails
- Real-time updates for client applications
- Decoupled service communication

### 3. Advanced AI Integration

**Multi-Model Support:**
- Model routing based on request type
- A/B testing for model performance
- Custom model fine-tuning
- Edge AI deployment options

This architecture provides a solid foundation for a scalable, maintainable hospitality industry application with comprehensive AI capabilities and robust operational characteristics.
