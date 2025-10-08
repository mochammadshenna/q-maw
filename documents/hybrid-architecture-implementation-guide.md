# Q-MAW Hybrid Architecture Implementation Guide

## Overview

Q-MAW implements a **hybrid architecture** that simultaneously provides:

1. **MCP Tool Integration** - For AI assistants (Claude Desktop, VS Code, Cursor)
2. **HTTP REST API** - For traditional web integrations
3. **Server-Sent Events (SSE)** - For real-time hospitality dashboards

This hybrid approach maximizes Q-MAW's versatility in the hospitality industry by serving different client types with their optimal communication method.

## Architecture Diagram

```mermaid
graph TB
    subgraph "AI Assistant Clients"
        ClaudeDesktop[Claude Desktop]
        VSCode[VS Code]
        Cursor[Cursor IDE]
        MCPInspector[MCP Inspector]
    end
    
    subgraph "Web Clients"
        Dashboard[Hospitality Dashboard]
        Mobile[Mobile App]
        POS[POS System]
        Kitchen[Kitchen Display]
    end
    
    subgraph "Q-MAW Hybrid Server"
        subgraph "HTTP Server (Port 9005)"
            HTTPServer[HTTP Server]
            RESTAPI[REST API]
            SSE[Server-Sent Events]
        end
        
        subgraph "MCP Server (STDIO)"
            MCPServer[MCP Server]
            MCPTools[AI Tools]
            MCPPrompts[Prompt Tools]
        end
        
        subgraph "Shared Services"
            Genkit[Genkit Framework]
            Database[(Database)]
            AI[Google Gemini AI]
        end
    end
    
    %% MCP Connections (STDIO)
    ClaudeDesktop -->|STDIO| MCPServer
    VSCode -->|STDIO| MCPServer
    Cursor -->|STDIO| MCPServer
    MCPInspector -->|STDIO| MCPServer
    
    %% Web Connections (HTTP/SSE)
    Dashboard -->|HTTP/SSE| HTTPServer
    Mobile -->|HTTP/SSE| HTTPServer
    POS -->|HTTP/SSE| HTTPServer
    Kitchen -->|HTTP/SSE| HTTPServer
    
    %% Shared Services
    MCPServer --> Genkit
    HTTPServer --> Genkit
    Genkit --> Database
    Genkit --> AI
    
    style MCPServer fill:#e3f2fd
    style HTTPServer fill:#fff3e0
    style Genkit fill:#f3e5f5
```

## Current Implementation Status

### ✅ **Fully Implemented with AI Agent Pattern**

1. **MCP Server** (`cmd/mcp-server/main.go`)
   - 11 AI-powered tools available
   - MCP-compliant prompt tools (`prompts/list`, `prompts/get`)
   - Timeout handling for reliability
   - STDIO transport for AI assistant integration
   - Complete AI Agent Pattern with context memory

2. **HTTP Server** (`cmd/main.go`)
   - REST API endpoints for all flows
   - Dynamic flow registration (`POST /{flow-name}`)
   - Health checks and API documentation
   - CORS support for web clients
   - Complete AI Agent API endpoints (`/ai-agent/*`)
   - API key authentication system
   - Session management and chat history

3. **Shared Infrastructure**
   - Genkit framework for AI flows
   - Google Gemini AI integration
   - Database connectivity
   - Structured logging with `github.com/firebase/genkit/go/core/logger`

### 🚧 **Partially Implemented**

1. **Server-Sent Events**
   - Framework ready in HTTP server
   - Needs SSE manager implementation
   - Real-time event broadcasting system needed

## Implementation Guide

### 1. Starting the Hybrid Services

#### Option A: Run Both Services (Recommended)

**Terminal 1 - HTTP Server (REST API + SSE):**

```bash
cd /Users/msw/Desktop/q-maw

# Set environment variables
export GEMINI_API_KEY="your_gemini_api_key"

# Start HTTP server
go run cmd/main.go
```

**Terminal 2 - MCP Server (AI Tool Integration):**

```bash
cd /Users/msw/Desktop/q-maw

# Set environment variables  
export GEMINI_API_KEY="your_gemini_api_key"

# Start MCP server
go run cmd/mcp-server/main.go
```

#### Option B: Single Service (HTTP Only)

```bash
cd /Users/msw/Desktop/q-maw
export GEMINI_API_KEY="your_gemini_api_key"

# Start only HTTP server (MCP tools not available)
go run cmd/main.go
```

### 2. MCP Tool Integration

#### Claude Desktop Configuration

Create `~/.claude_desktop_config.json`:

```json
{
  "mcpServers": {
    "q-maw": {
      "command": "go",
      "args": ["run", "./cmd/mcp-server/main.go"],
      "cwd": "/Users/msw/Desktop/q-maw",
      "env": {
        "GEMINI_API_KEY": "your_gemini_api_key"
      }
    }
  }
}
```

#### VS Code MCP Extension

```json
{
  "mcp.servers": {
    "q-maw": {
      "command": "go",
      "args": ["run", "./cmd/mcp-server/main.go"],
      "cwd": "/Users/msw/Desktop/q-maw"
    }
  }
}
```

#### Available MCP Tools

1. **menu-generate** - Create themed restaurant menu items
2. **menu-query** - AI-powered menu question answering
3. **code-review** - Comprehensive code analysis
4. **text-encode** - Text encoding/decoding utilities
5. **hash-generate** - Hash generation for text
6. **project-structure** - Project scaffolding
7. **dev-workflow** - Development guidance
8. **database-query** - RAG-powered database queries
9. **prompts/list** - List available prompts
10. **prompts/get** - Execute prompts with arguments

#### MCP Usage Examples

**Claude Desktop:**

```
User: "Please generate a pirate-themed dessert menu item using the menu-generate tool"

Claude: I'll use the Q-MAW menu-generate tool to create a pirate-themed dessert for you.

[Uses menu-generate tool]
{
  "theme": "pirate",
  "category": "dessert"
}

Result: "Captain's Treasure Cheesecake - A rich, creamy cheesecake topped with golden caramel sauce, chocolate coins, and edible gold dust. Served with a miniature treasure chest filled with chocolate gems and a pirate flag garnish. $8.99"
```

**VS Code/Cursor:**

```
User: "Review this Go code for security issues using code-review"

Claude: I'll analyze your Go code for security vulnerabilities using Q-MAW's code-review tool.

[Uses code-review tool]
{
  "code": "package main\n\nfunc main() {\n    // Your code here\n}",
  "language": "go",
  "framework": "gin",
  "standards": "security best practices"
}
```

### 3. HTTP REST API Integration

#### Available Endpoints

**Base URL:** `http://localhost:9005`

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/health` | Health check |
| GET | `/api` | API documentation |
| POST | `/vanilla` | Simple AI chat |
| POST | `/generate` | Text generation |
| POST | `/chat` | Conversational AI |
| POST | `/generate-structured` | Structured output |
| POST | `/generate-streaming` | Streaming generation |
| POST | `/generate-multimodal` | Image analysis |
| POST | `/rag-menu` | Menu search with RAG |
| POST | `/vision-menu` | Visual menu analysis |
| POST | `/static-menu` | Static menu queries |

#### Postman/HTTP Client Examples

**Health Check:**

```bash
curl http://localhost:9005/health
```

**Menu Generation:**

```bash
curl -X POST http://localhost:9005/generate-structured \
  -H "Content-Type: application/json" \
  -d '{
    "theme": "space",
    "course": "appetizer", 
    "dietary": "vegetarian"
  }'
```

**AI Chat:**

```bash
curl -X POST http://localhost:9005/chat \
  -H "Content-Type: application/json" \
  -d '{
    "message": "What vegetarian options do you have?",
    "session_id": "customer_123"
  }'
```

**Menu Search:**

```bash
curl -X POST http://localhost:9005/rag-menu \
  -H "Content-Type: application/json" \
  -d '{
    "query": "spicy chicken dishes",
    "max_results": 5
  }'
```

### 4. Server-Sent Events Implementation

#### SSE Manager Setup

Create `internal/streaming/sse.go`:

```go
package streaming

import (
    "context"
    "encoding/json"
    "fmt"
    "net/http"
    "sync"
    "time"

    "github.com/firebase/genkit/go/core/logger"
    "github.com/gin-gonic/gin"
)

type SSEManager struct {
    clients     map[string]*SSEClient
    events      chan *SSEEvent
    newClient   chan *SSEClient
    closeClient chan *SSEClient
    mutex       sync.RWMutex
}

type SSEClient struct {
    ID       string
    Channel  chan *SSEEvent
    Writer   gin.ResponseWriter
    Context  context.Context
    Cancel   context.CancelFunc
    UserType string
    Channels []string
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
        ID:       generateClientID(),
        Channel:  make(chan *SSEEvent, 10),
        Writer:   c.Writer,
        Context:  clientCtx,
        Cancel:   cancel,
        UserType: c.Query("user_type"),
        Channels: parseChannels(c.Query("channels")),
    }

    sm.newClient <- client

    defer func() {
        sm.closeClient <- client
        cancel()
        logger.FromContext(ctx).Info("SSE client disconnected",
            "client_id", client.ID,
            "user_type", client.UserType,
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

func (sm *SSEManager) writeEvent(client *SSEClient, event *SSEEvent) error {
    // Write SSE format
    fmt.Fprintf(client.Writer, "id: %s\n", event.ID)
    fmt.Fprintf(client.Writer, "event: %s\n", event.Event)
    
    data, err := json.Marshal(event.Data)
    if err != nil {
        return err
    }
    
    fmt.Fprintf(client.Writer, "data: %s\n\n", data)
    client.Writer.Flush()
    
    return nil
}

func (sm *SSEManager) writeKeepAlive(client *SSEClient) error {
    fmt.Fprintf(client.Writer, ": keep-alive\n\n")
    client.Writer.Flush()
    return nil
}

func (sm *SSEManager) run(ctx context.Context) {
    for {
        select {
        case client := <-sm.newClient:
            sm.mutex.Lock()
            sm.clients[client.ID] = client
            sm.mutex.Unlock()
            
            logger.FromContext(ctx).Info("SSE client registered",
                "client_id", client.ID,
                "total_clients", len(sm.clients),
            )

        case client := <-sm.closeClient:
            sm.mutex.Lock()
            delete(sm.clients, client.ID)
            close(client.Channel)
            sm.mutex.Unlock()
            
            logger.FromContext(ctx).Info("SSE client unregistered",
                "client_id", client.ID,
                "total_clients", len(sm.clients),
            )

        case event := <-sm.events:
            sm.broadcastEvent(ctx, event)

        case <-ctx.Done():
            return
        }
    }
}

func (sm *SSEManager) broadcastEvent(ctx context.Context, event *SSEEvent) {
    sm.mutex.RLock()
    defer sm.mutex.RUnlock()

    logger.FromContext(ctx).Debug("Broadcasting SSE event",
        "event_type", event.Event,
        "clients_count", len(sm.clients),
    )

    for _, client := range sm.clients {
        select {
        case client.Channel <- event:
        default:
            // Client channel is full, skip
            logger.FromContext(ctx).Warn("SSE client channel full, skipping",
                "client_id", client.ID,
            )
        }
    }
}

// Public methods for broadcasting events
func (sm *SSEManager) BroadcastMenuUpdate(ctx context.Context, menuUpdate *MenuUpdate) {
    event := &SSEEvent{
        ID:    fmt.Sprintf("menu_%d", time.Now().UnixNano()),
        Event: "menu_update",
        Data:  menuUpdate,
    }
    
    sm.events <- event
}

func (sm *SSEManager) BroadcastOrderStatus(ctx context.Context, orderUpdate *OrderStatusUpdate) {
    event := &SSEEvent{
        ID:    fmt.Sprintf("order_%d", time.Now().UnixNano()),
        Event: "order_status",
        Data:  orderUpdate,
    }
    
    sm.events <- event
}

func (sm *SSEManager) StreamGenerationProgress(ctx context.Context, progress *GenerationProgress) {
    event := &SSEEvent{
        ID:    fmt.Sprintf("gen_%d", time.Now().UnixNano()),
        Event: "generation_progress",
        Data:  progress,
    }
    
    sm.events <- event
}

// Helper functions
func generateClientID() string {
    return fmt.Sprintf("client_%d", time.Now().UnixNano())
}

func parseChannels(channelsStr string) []string {
    if channelsStr == "" {
        return []string{"general"}
    }
    
    channels := strings.Split(channelsStr, ",")
    result := make([]string, 0, len(channels))
    for _, ch := range channels {
        if ch = strings.TrimSpace(ch); ch != "" {
            result = append(result, ch)
        }
    }
    
    if len(result) == 0 {
        return []string{"general"}
    }
    
    return result
}
```

#### Integration with HTTP Server

Update `internal/server/server.go`:

```go
// Add SSE manager to server struct
type Server struct {
    config     *config.Config
    genkit     *genkit.Genkit
    Router     *gin.Engine
    sseManager *streaming.SSEManager  // Add this
}

// Update New function
func New(cfg *config.Config, g *genkit.Genkit) *Server {
    // ... existing code ...
    
    s := &Server{
        config: cfg,
        genkit: g,
        Router: gin.Default(),
    }
    
    // Initialize SSE manager
    s.sseManager = streaming.NewSSEManager(context.Background())
    
    s.setupRoutes()
    return s
}

// Update setupRoutes function
func (s *Server) setupRoutes() {
    // ... existing routes ...
    
    // Add SSE endpoint
    s.Router.GET("/sse", s.sseManager.HandleSSE)
    
    // ... rest of routes ...
}
```

### 5. Real-time Hospitality Use Cases

#### Kitchen Display System

**JavaScript Client:**

```javascript
// Kitchen display connecting to Q-MAW SSE
class KitchenDisplay {
    constructor() {
        this.eventSource = new EventSource('/sse?user_type=kitchen&channels=orders,menu');
        this.setupEventHandlers();
    }
    
    setupEventHandlers() {
        // New orders
        this.eventSource.addEventListener('order_status', (event) => {
            const order = JSON.parse(event.data);
            if (order.status === 'new') {
                this.addOrderToQueue(order);
                this.playNotificationSound();
            }
        });
        
        // Menu updates
        this.eventSource.addEventListener('menu_update', (event) => {
            const menuUpdate = JSON.parse(event.data);
            this.updateMenuDisplay(menuUpdate);
        });
    }
    
    addOrderToQueue(order) {
        const queue = document.getElementById('order-queue');
        const orderElement = document.createElement('div');
        orderElement.className = 'order-item';
        orderElement.innerHTML = `
            <h3>Order #${order.order_id}</h3>
            <p>Table ${order.table_number}</p>
            <p>Status: ${order.status}</p>
            <p>Items: ${order.items.join(', ')}</p>
        `;
        queue.appendChild(orderElement);
    }
    
    playNotificationSound() {
        const audio = new Audio('/sounds/new-order.mp3');
        audio.play().catch(e => console.log('Could not play sound:', e));
    }
}

// Initialize kitchen display
const kitchenDisplay = new KitchenDisplay();
```

#### Hotel Management Dashboard

**JavaScript Client:**

```javascript
class HotelDashboard {
    constructor() {
        this.eventSource = new EventSource('/sse?user_type=manager&channels=analytics,revenue,occupancy');
        this.setupEventHandlers();
    }
    
    setupEventHandlers() {
        // Real-time analytics
        this.eventSource.addEventListener('analytics_update', (event) => {
            const analytics = JSON.parse(event.data);
            this.updateAnalyticsDashboard(analytics);
        });
        
        // Revenue updates
        this.eventSource.addEventListener('revenue_update', (event) => {
            const revenue = JSON.parse(event.data);
            this.updateRevenueMetrics(revenue);
        });
        
        // Occupancy updates
        this.eventSource.addEventListener('occupancy_update', (event) => {
            const occupancy = JSON.parse(event.data);
            this.updateOccupancyChart(occupancy);
        });
    }
    
    updateAnalyticsDashboard(data) {
        // Update dashboard metrics in real-time
        document.getElementById('daily-revenue').textContent = 
            `$${data.daily_revenue.toLocaleString()}`;
        document.getElementById('occupancy-rate').textContent = 
            `${data.occupancy_rate}%`;
        document.getElementById('guest-satisfaction').textContent = 
            `${data.satisfaction_score}/10`;
    }
    
    updateRevenueMetrics(revenue) {
        // Update revenue charts
        const chart = this.charts.revenue;
        chart.data.datasets[0].data = revenue.hourly_data;
        chart.update('none');
    }
    
    updateOccupancyChart(occupancy) {
        // Update occupancy visualization
        const chart = this.charts.occupancy;
        chart.data.datasets[0].data = occupancy.room_status;
        chart.update('none');
    }
}

// Initialize dashboard
const dashboard = new HotelDashboard();
```

#### Staff Mobile Notifications

**JavaScript Client:**

```javascript
class StaffNotifications {
    constructor(staffId, role) {
        this.staffId = staffId;
        this.role = role;
        this.eventSource = new EventSource(`/sse?user_type=${role}&staff_id=${staffId}&channels=notifications`);
        this.setupEventHandlers();
    }
    
    setupEventHandlers() {
        // Room cleaning requests
        this.eventSource.addEventListener('cleaning_request', (event) => {
            const request = JSON.parse(event.data);
            this.showNotification(`Room ${request.room_number} needs cleaning`, {
                priority: request.priority,
                action: 'cleaning'
            });
        });
        
        // Maintenance requests
        this.eventSource.addEventListener('maintenance_request', (event) => {
            const request = JSON.parse(event.data);
            this.showNotification(`Maintenance needed in ${request.location}`, {
                priority: request.priority,
                action: 'maintenance'
            });
        });
        
        // Guest requests
        this.eventSource.addEventListener('guest_request', (event) => {
            const request = JSON.parse(event.data);
            this.showNotification(`Guest request: ${request.description}`, {
                room: request.room_number,
                action: 'guest_service'
            });
        });
    }
    
    showNotification(message, options = {}) {
        // Show browser notification
        if ('Notification' in window && Notification.permission === 'granted') {
            const notification = new Notification(message, {
                icon: '/icons/hotel-icon.png',
                tag: options.action,
                requireInteraction: options.priority === 'high'
            });
            
            notification.onclick = () => {
                this.handleNotificationClick(options);
            };
        }
        
        // Also show in-app notification
        this.showInAppNotification(message, options);
    }
    
    showInAppNotification(message, options) {
        const notification = document.createElement('div');
        notification.className = `notification ${options.priority || 'info'}`;
        notification.innerHTML = `
            <div class="notification-content">
                <p>${message}</p>
                <button onclick="this.parentElement.parentElement.remove()">Dismiss</button>
            </div>
        `;
        
        document.getElementById('notifications').appendChild(notification);
        
        // Auto-remove after 10 seconds
        setTimeout(() => {
            if (notification.parentElement) {
                notification.remove();
            }
        }, 10000);
    }
}

// Initialize based on staff role
const staffRole = document.body.dataset.staffRole || 'staff';
const staffId = document.body.dataset.staffId || 'default';
const notifications = new StaffNotifications(staffId, staffRole);
```

## Benefits of Hybrid Architecture

### 1. **Maximum Client Compatibility**

- **AI Assistants** → MCP tools via STDIO
- **Web Applications** → REST API via HTTP
- **Real-time Dashboards** → SSE via HTTP
- **Mobile Apps** → REST API + SSE
- **Desktop Tools** → MCP tools via STDIO

### 2. **Optimal Performance**

- **MCP**: Low latency for AI tool execution
- **HTTP REST**: Standard web integration patterns
- **SSE**: Real-time updates without polling overhead

### 3. **Development Flexibility**

- Use MCP tools in Claude Desktop for AI-powered development
- Build web dashboards with HTTP REST + SSE
- Integrate with existing POS systems via REST API
- Create mobile apps with SSE for real-time notifications

### 4. **Scalability**

- **MCP**: Process isolation for stability
- **HTTP**: Horizontal scaling with load balancers
- **SSE**: Efficient connection management

## Deployment Strategies

### Development Environment

```bash
# Terminal 1: HTTP Server
cd /Users/msw/Desktop/q-maw
export GEMINI_API_KEY="your_key"
go run cmd/main.go

# Terminal 2: MCP Server  
cd /Users/msw/Desktop/q-maw
export GEMINI_API_KEY="your_key"
go run cmd/mcp-server/main.go

# Terminal 3: MCP Inspector (testing)
npx @modelcontextprotocol/inspector go run ./cmd/mcp-server/main.go
```

### Production Environment

```bash
# Build executables
go build -o q-maw-http cmd/main.go
go build -o q-maw-mcp cmd/mcp-server/main.go

# Start services
./q-maw-http &
./q-maw-mcp &

# Or use systemd/PM2 for process management
```

### Docker Deployment

```dockerfile
# Multi-stage build for both services
FROM golang:1.21-alpine AS builder

WORKDIR /app
COPY . .
RUN go mod download
RUN go build -o q-maw-http cmd/main.go
RUN go build -o q-maw-mcp cmd/mcp-server/main.go

FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /root/

COPY --from=builder /app/q-maw-http .
COPY --from=builder /app/q-maw-mcp .
COPY --from=builder /app/configs ./configs
COPY --from=builder /app/prompts ./prompts

# HTTP Server
EXPOSE 9005
CMD ["./q-maw-http"]

# MCP Server (separate container)
# CMD ["./q-maw-mcp"]
```

## Monitoring and Logging

### Structured Logging

All services use `github.com/firebase/genkit/go/core/logger`:

```go
// MCP Server logging
logger.FromContext(ctx).Info("MCP tool executed",
    "tool_name", "menu-generate",
    "duration_ms", duration.Milliseconds(),
    "input_theme", input.Theme,
)

// HTTP Server logging
logger.FromContext(ctx).Info("HTTP request processed",
    "method", c.Request.Method,
    "path", c.Request.URL.Path,
    "status", statusCode,
    "duration_ms", duration.Milliseconds(),
)

// SSE logging
logger.FromContext(ctx).Info("SSE event broadcasted",
    "event_type", event.Event,
    "client_count", len(sm.clients),
)
```

### Health Monitoring

```bash
# HTTP Server health
curl http://localhost:9005/health

# MCP Server health (via MCP Inspector)
# Check tool availability and response times
```

### Performance Metrics

```go
// Track MCP tool performance
func trackMCPToolPerformance(ctx context.Context, toolName string, duration time.Duration) {
    logger.FromContext(ctx).Info("MCP tool performance",
        "tool_name", toolName,
        "duration_ms", duration.Milliseconds(),
        "timestamp", time.Now().Unix(),
    )
}

// Track SSE connection metrics
func trackSSEMetrics(ctx context.Context, activeConnections int, eventsPerSecond float64) {
    logger.FromContext(ctx).Info("SSE metrics",
        "active_connections", activeConnections,
        "events_per_second", eventsPerSecond,
        "memory_usage_mb", getMemoryUsage(),
    )
}
```

## Conclusion

Q-MAW's hybrid architecture provides the best of both worlds:

- **MCP Integration** for AI-powered development tools
- **HTTP REST API** for standard web integrations  
- **Server-Sent Events** for real-time hospitality dashboards

This approach ensures Q-MAW can serve diverse client needs in the hospitality industry, from AI-assisted menu optimization to real-time kitchen management systems, all while maintaining optimal performance and developer experience.

The hybrid architecture is production-ready and provides a solid foundation for building comprehensive hospitality technology solutions.
