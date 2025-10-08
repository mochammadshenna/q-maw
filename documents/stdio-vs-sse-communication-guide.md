# STDIO vs SSE Communication Guide for Q-MAW

## Overview

This document provides a comprehensive comparison of STDIO (Standard Input/Output) and SSE (Server-Sent Events) communication methods used in Q-MAW (AI-Powered Menu Management System). Both approaches serve different purposes and use cases in the hospitality industry application architecture.

## Table of Contents

1. [STDIO Communication](#stdio-communication)
2. [SSE Communication](#sse-communication)
3. [Detailed Comparison](#detailed-comparison)
4. [Implementation Examples](#implementation-examples)
5. [Use Case Scenarios](#use-case-scenarios)
6. [Performance Considerations](#performance-considerations)
7. [Best Practices](#best-practices)

## STDIO Communication

### What is STDIO?

STDIO (Standard Input/Output) is a communication method where applications communicate through standard input (stdin) and standard output (stdout) streams. In Q-MAW, this is primarily used for MCP (Model Context Protocol) communication between AI assistants and the Q-MAW server.

### STDIO Architecture in Q-MAW

```mermaid
graph TB
    subgraph "MCP Client (Claude Desktop)"
        Client[Claude Desktop]
        MCPClient[MCP Client Library]
    end
    
    subgraph "Q-MAW MCP Server"
        MCPServer[MCP Server Process]
        Tools[AI Tools]
        Prompts[Prompt Tools]
    end
    
    subgraph "AI Services"
        Gemini[Google Gemini API]
        Embeddings[Text Embeddings]
    end
    
    Client --> MCPClient
    MCPClient -->|STDIO Pipes| MCPServer
    MCPServer --> Tools
    MCPServer --> Prompts
    Tools --> Gemini
    Prompts --> Gemini
    
    style MCPServer fill:#e3f2fd
    style Tools fill:#fff3e0
    style Prompts fill:#f3e5f5
```

### STDIO Implementation

**MCP Server Entry Point (`cmd/mcp-server/main.go`):**

```go
package main

import (
    "context"
    "os"
    "os/signal"
    "syscall"
    
    "github.com/firebase/genkit/go/core/logger"
    "github.com/firebase/genkit/go/plugins/mcp"
    "q-maw/internal/config"
)

func main() {
    ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
    defer cancel()

    logger.FromContext(ctx).Info("Starting Q-MAW MCP Server",
        "version", "1.0.0",
        "transport", "stdio",
    )

    // Load configuration
    cfg := config.Load()

    // Initialize Genkit with Google AI plugin
    g := genkit.Init(ctx,
        genkit.WithPlugins(&googlegenai.GoogleAI{}),
        genkit.WithPromptDir(cfg.Genkit.PromptDir),
    )

    // Setup MCP tools
    setupMCPTools(g, db)
    setupMCPPromptTools(g, cfg)

    // Create MCP server
    server := mcp.NewMCPServer(g, mcp.MCPServerOptions{
        Name:    "q-maw",
        Version: "1.0.0",
    })

    logger.FromContext(ctx).Info("MCP server ready",
        "registered_tools", len(server.ListRegisteredTools()),
    )

    // Start MCP server with stdio transport
    if err := server.ServeStdio(); err != nil && err != context.Canceled {
        logger.FromContext(ctx).Error("MCP server error", "error", err)
        os.Exit(1)
    }
}
```

**STDIO Transport Implementation:**

```go
// STDIO Transport Layer
type StdioTransport struct {
    cmd    *exec.Cmd
    stdin  io.WriteCloser
    stdout io.ReadCloser
    stderr io.ReadCloser
    logger *logger.Logger
}

func NewStdioTransport(command string, args []string) *StdioTransport {
    return &StdioTransport{
        cmd: exec.Command(command, args...),
    }
}

func (st *StdioTransport) Start(ctx context.Context) error {
    logger.FromContext(ctx).Info("Starting stdio transport",
        "command", st.cmd.Path,
        "args", st.cmd.Args,
    )

    var err error
    
    // Setup bidirectional pipes
    st.stdin, err = st.cmd.StdinPipe()
    if err != nil {
        logger.FromContext(ctx).Error("Failed to create stdin pipe", "error", err)
        return fmt.Errorf("failed to create stdin pipe: %w", err)
    }

    st.stdout, err = st.cmd.StdoutPipe()
    if err != nil {
        logger.FromContext(ctx).Error("Failed to create stdout pipe", "error", err)
        return fmt.Errorf("failed to create stdout pipe: %w", err)
    }

    st.stderr, err = st.cmd.StderrPipe()
    if err != nil {
        logger.FromContext(ctx).Error("Failed to create stderr pipe", "error", err)
        return fmt.Errorf("failed to create stderr pipe: %w", err)
    }

    // Start the process
    if err := st.cmd.Start(); err != nil {
        logger.FromContext(ctx).Error("Failed to start MCP process", "error", err)
        return fmt.Errorf("failed to start process: %w", err)
    }

    logger.FromContext(ctx).Info("Stdio transport started successfully",
        "pid", st.cmd.Process.Pid,
    )

    // Monitor stderr for debugging
    go st.monitorStderr(ctx)

    return nil
}

func (st *StdioTransport) monitorStderr(ctx context.Context) {
    scanner := bufio.NewScanner(st.stderr)
    for scanner.Scan() {
        line := scanner.Text()
        if line != "" {
            logger.FromContext(ctx).Debug("MCP process stderr", "message", line)
        }
    }
}
```

### STDIO Pros

1. **✅ Simple Protocol Implementation**
   - Easy to implement and debug
   - Minimal setup requirements
   - Standard Unix/Linux communication method

2. **✅ Language Agnostic**
   - Works with any programming language
   - No special libraries or frameworks required
   - Universal compatibility across platforms

3. **✅ Process Isolation**
   - Each MCP server runs in its own process
   - Crash isolation - one process failure doesn't affect others
   - Memory and resource isolation

4. **✅ No Network Configuration**
   - No ports or network setup required
   - No firewall configuration needed
   - Works in restricted network environments

5. **✅ Secure by Default**
   - Communication stays within the local machine
   - No network exposure
   - Process-level security boundaries

6. **✅ MCP Standard Compliance**
   - Official transport method for MCP protocol
   - Compatible with all MCP clients (Claude Desktop, VS Code)
   - Future-proof with MCP specification updates

7. **✅ Reliable Communication**
   - Built on proven Unix pipe mechanisms
   - Automatic cleanup on process termination
   - OS-level buffering and flow control

### STDIO Cons

1. **❌ Local Machine Only**
   - Cannot communicate across network boundaries
   - No remote access capabilities
   - Limited to single-machine deployments

2. **❌ Process Overhead**
   - Each connection requires a separate process
   - Higher memory footprint for multiple connections
   - Process creation and management overhead

3. **❌ Limited Scalability**
   - Not suitable for high-concurrency scenarios
   - Process limits can become bottlenecks
   - Resource consumption grows linearly with connections

4. **❌ Debugging Complexity**
   - Harder to inspect traffic compared to HTTP
   - No standard debugging tools like browser dev tools
   - Requires specialized MCP debugging tools

5. **❌ No Browser Support**
   - Cannot be used directly from web applications
   - Requires proxy or gateway for web integration
   - Not suitable for client-side JavaScript

6. **❌ Binary Communication Overhead**
   - Requires JSON-RPC framing
   - Message parsing overhead
   - No native streaming support

## SSE Communication

### What is SSE?

SSE (Server-Sent Events) is a web standard that allows a server to push real-time updates to web clients over HTTP. It provides a persistent connection for streaming data from server to client, ideal for real-time hospitality dashboards and live updates.

### SSE Architecture in Q-MAW

```mermaid
graph TB
    subgraph "Web Clients"
        Dashboard[Hospitality Dashboard]
        Mobile[Mobile App]
        POS[POS System]
    end
    
    subgraph "Q-MAW HTTP Server"
        HTTPServer[HTTP Server (Gin)]
        SSEManager[SSE Manager]
        EventBroadcaster[Event Broadcaster]
    end
    
    subgraph "Data Sources"
        MenuDB[(Menu Database)]
        OrderSystem[Order Management]
        KitchenDisplay[Kitchen Display]
        Analytics[Real-time Analytics]
    end
    
    Dashboard -->|EventSource| HTTPServer
    Mobile -->|EventSource| HTTPServer
    POS -->|EventSource| HTTPServer
    
    HTTPServer --> SSEManager
    SSEManager --> EventBroadcaster
    
    MenuDB --> EventBroadcaster
    OrderSystem --> EventBroadcaster
    KitchenDisplay --> EventBroadcaster
    Analytics --> EventBroadcaster
    
    style HTTPServer fill:#e3f2fd
    style SSEManager fill:#fff3e0
    style EventBroadcaster fill:#f3e5f5
```

### SSE Implementation

**SSE Manager (`internal/streaming/sse.go`):**

```go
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
    clients     map[string]*SSEClient
    events      chan *SSEEvent
    newClient   chan *SSEClient
    closeClient chan *SSEClient
    mutex       sync.RWMutex
}

type SSEClient struct {
    ID       string
    Channel  chan *SSEEvent
    Request  *http.Request
    Writer   gin.ResponseWriter
    Context  context.Context
    Cancel   context.CancelFunc
    UserType string // "staff", "manager", "kitchen"
    Channels []string // subscribed event channels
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
        ID:       generateClientID(),
        Channel:  make(chan *SSEEvent, 10),
        Request:  c.Request,
        Writer:   c.Writer,
        Context:  clientCtx,
        Cancel:   cancel,
        UserType: c.Query("user_type"), // staff, manager, kitchen
        Channels: parseChannels(c.Query("channels")), // menu, orders, analytics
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
```

**Real-time Event Broadcasting:**

```go
// Stream menu updates to connected clients
func (sm *SSEManager) BroadcastMenuUpdate(ctx context.Context, menuUpdate *MenuUpdate) {
    logger.FromContext(ctx).Info("Broadcasting menu update",
        "menu_id", menuUpdate.MenuID,
        "update_type", menuUpdate.Type,
        "affected_items", len(menuUpdate.Items),
    )

    event := &SSEEvent{
        ID:    fmt.Sprintf("menu_%d", time.Now().UnixNano()),
        Event: "menu_update",
        Data:  menuUpdate,
    }

    sm.broadcastToChannel(ctx, event, "menu")
}

// Stream order status updates
func (sm *SSEManager) BroadcastOrderStatus(ctx context.Context, orderUpdate *OrderStatusUpdate) {
    logger.FromContext(ctx).Info("Broadcasting order status update",
        "order_id", orderUpdate.OrderID,
        "status", orderUpdate.Status,
        "table_number", orderUpdate.TableNumber,
    )

    event := &SSEEvent{
        ID:    fmt.Sprintf("order_%d", time.Now().UnixNano()),
        Event: "order_status",
        Data:  orderUpdate,
    }

    // Send to specific user types based on order context
    sm.broadcastToUserTypes(ctx, event, []string{"kitchen", "service", "management"})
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

// Stream real-time analytics
func (sm *SSEManager) StreamAnalytics(ctx context.Context, analytics *RealTimeAnalytics) {
    logger.FromContext(ctx).Info("Broadcasting real-time analytics",
        "metric_type", analytics.Type,
        "value", analytics.Value,
        "timestamp", analytics.Timestamp,
    )

    event := &SSEEvent{
        ID:    fmt.Sprintf("analytics_%d", time.Now().UnixNano()),
        Event: "analytics_update",
        Data:  analytics,
    }

    sm.broadcastToChannel(ctx, event, "analytics")
}
```

### SSE Pros

1. **✅ Real-time Updates**
   - Instant push notifications to clients
   - Live data streaming capabilities
   - Immediate response to server-side events

2. **✅ Native Browser Support**
   - Built-in browser support via EventSource API
   - No additional libraries required on client
   - Cross-browser compatibility

3. **✅ HTTP-based Communication**
   - Works through firewalls and proxies
   - Uses standard HTTP infrastructure
   - Easy to monitor and debug with HTTP tools

4. **✅ Automatic Reconnection**
   - Browsers automatically reconnect on disconnect
   - Built-in retry mechanisms
   - Resilient to network interruptions

5. **✅ Simple Client Implementation**
   - Easy to implement on frontend
   - Minimal JavaScript code required
   - Event-driven programming model

6. **✅ Scalable Architecture**
   - Can handle many concurrent connections
   - Efficient server resource utilization
   - Horizontal scaling capabilities

7. **✅ Cross-Origin Support**
   - CORS-enabled for web applications
   - Supports cross-domain communication
   - Flexible security configurations

8. **✅ Event Type Support**
   - Support for different event types and channels
   - Selective event subscription
   - Structured event data

### SSE Cons

1. **❌ Unidirectional Communication**
   - Server-to-client only (no client-to-server streaming)
   - Requires separate HTTP requests for client-to-server communication
   - Not suitable for bidirectional real-time communication

2. **❌ Browser Connection Limits**
   - Browser limits concurrent connections per domain (typically 6)
   - Can affect other HTTP requests to the same domain
   - Requires connection pooling strategies

3. **❌ Server Memory Usage**
   - Server must maintain connection state for each client
   - Memory usage grows with concurrent connections
   - Requires careful resource management

4. **❌ Text-only Protocol**
   - No native binary data support
   - Requires encoding for binary data (base64)
   - Increased bandwidth for binary content

5. **❌ Mobile Network Challenges**
   - Can be problematic on mobile networks
   - Battery drain from persistent connections
   - Network switching issues

6. **❌ Proxy and Infrastructure Issues**
   - Some proxies may buffer or block streaming
   - Corporate firewalls may interfere
   - CDN compatibility issues

7. **❌ Resource Intensive**
   - Keeps HTTP connections open
   - Server thread/goroutine per connection
   - Load balancer complexity

## Detailed Comparison

### Technical Comparison

| Feature | STDIO | SSE |
|---------|-------|-----|
| **Communication Direction** | Bidirectional | Unidirectional (Server→Client) |
| **Transport Protocol** | Process pipes | HTTP/1.1 or HTTP/2 |
| **Data Format** | JSON-RPC | Text (typically JSON) |
| **Connection Model** | Process-based | HTTP connection-based |
| **Browser Support** | No | Yes (Native EventSource) |
| **Network Capability** | Local only | Network-capable |
| **Scalability** | Low (Process per connection) | High (Many connections per process) |
| **Debugging** | Complex (specialized tools) | Easy (HTTP debugging tools) |
| **Security Model** | Process isolation | HTTP security model |
| **Reconnection** | Manual | Automatic |
| **Event Types** | JSON-RPC methods | Named event types |
| **Binary Data** | JSON encoding required | Base64 encoding required |

### Performance Comparison

| Metric | STDIO | SSE |
|--------|-------|-----|
| **Latency** | Very Low (IPC) | Low (HTTP) |
| **Throughput** | High (direct pipes) | Medium (HTTP overhead) |
| **Memory Usage** | High (process per connection) | Medium (connection state) |
| **CPU Usage** | Medium (process management) | Low (event loop) |
| **Connection Overhead** | High (process creation) | Low (HTTP connection) |
| **Concurrent Connections** | Limited (process limits) | High (async I/O) |

### Use Case Matrix

| Scenario | STDIO | SSE | Recommendation |
|----------|-------|-----|----------------|
| **AI Tool Integration** | ✅ Excellent | ❌ Not suitable | Use STDIO |
| **Real-time Dashboard** | ❌ Not suitable | ✅ Excellent | Use SSE |
| **Mobile App Updates** | ❌ Not suitable | ✅ Good | Use SSE |
| **Desktop AI Assistant** | ✅ Excellent | ❌ Not suitable | Use STDIO |
| **Kitchen Display System** | ❌ Not suitable | ✅ Excellent | Use SSE |
| **Order Status Updates** | ❌ Not suitable | ✅ Excellent | Use SSE |
| **Code Review Tool** | ✅ Excellent | ❌ Not suitable | Use STDIO |
| **Menu Generation** | ✅ Good | ✅ Good | Both (depends on client) |
| **Analytics Dashboard** | ❌ Not suitable | ✅ Excellent | Use SSE |
| **Staff Notifications** | ❌ Not suitable | ✅ Excellent | Use SSE |

## Implementation Examples

### STDIO Client Example (MCP Client)

```go
// MCP Client connecting to Q-MAW via STDIO
package main

import (
    "context"
    "github.com/firebase/genkit/go/plugins/mcp"
    "github.com/firebase/genkit/go/core/logger"
)

func main() {
    ctx := context.Background()
    
    // Create MCP host that connects to Q-MAW server
    host, err := mcp.NewMCPHost(g, mcp.MCPHostOptions{
        Name: "hospitality-client",
        MCPServers: []mcp.MCPServerConfig{
            {
                Name: "q-maw-server",
                Config: mcp.MCPClientOptions{
                    Name:    "q-maw",
                    Version: "1.0.0",
                    Stdio: &mcp.StdioConfig{
                        Command: "go",
                        Args:    []string{"run", "./cmd/mcp-server"},
                    },
                },
            },
        },
    })
    
    if err != nil {
        logger.FromContext(ctx).Error("Failed to create MCP host", "error", err)
        return
    }
    
    // Get available tools
    tools, err := host.GetActiveTools(ctx, g)
    if err != nil {
        logger.FromContext(ctx).Error("Failed to get tools", "error", err)
        return
    }
    
    logger.FromContext(ctx).Info("Connected to Q-MAW MCP server",
        "tools_count", len(tools),
    )
    
    // Use tools in AI generation
    response, err := genkit.Generate(ctx, g,
        ai.WithMessages(ai.NewUserMessage(
            ai.NewTextPart("Please review this hotel booking code for security issues"),
        )),
        ai.WithTools(tools...),
        ai.WithToolChoice(ai.ToolChoiceAuto),
    )
    
    if err != nil {
        logger.FromContext(ctx).Error("Generation failed", "error", err)
        return
    }
    
    logger.FromContext(ctx).Info("AI generation completed",
        "response_length", len(response.Text()),
    )
}
```

### SSE Client Example (JavaScript)

```javascript
// Frontend JavaScript connecting to Q-MAW SSE
class HospitalityDashboard {
    constructor() {
        this.eventSource = null;
        this.reconnectAttempts = 0;
        this.maxReconnectAttempts = 5;
    }
    
    connect(userType = 'staff', channels = ['menu', 'orders']) {
        const params = new URLSearchParams({
            user_type: userType,
            channels: channels.join(',')
        });
        
        const url = `http://localhost:9005/sse?${params}`;
        this.eventSource = new EventSource(url);
        
        // Connection opened
        this.eventSource.onopen = (event) => {
            console.log('SSE connection opened:', event);
            this.reconnectAttempts = 0;
            this.updateConnectionStatus('connected');
        };
        
        // Menu updates
        this.eventSource.addEventListener('menu_update', (event) => {
            const menuUpdate = JSON.parse(event.data);
            this.handleMenuUpdate(menuUpdate);
        });
        
        // Order status updates
        this.eventSource.addEventListener('order_status', (event) => {
            const orderUpdate = JSON.parse(event.data);
            this.handleOrderUpdate(orderUpdate);
        });
        
        // AI generation progress
        this.eventSource.addEventListener('generation_progress', (event) => {
            const progress = JSON.parse(event.data);
            this.updateGenerationProgress(progress);
        });
        
        // Real-time analytics
        this.eventSource.addEventListener('analytics_update', (event) => {
            const analytics = JSON.parse(event.data);
            this.updateAnalyticsDashboard(analytics);
        });
        
        // Connection error
        this.eventSource.onerror = (event) => {
            console.error('SSE connection error:', event);
            this.handleConnectionError();
        };
    }
    
    handleMenuUpdate(menuUpdate) {
        console.log('Menu update received:', menuUpdate);
        
        // Update menu display
        const menuContainer = document.getElementById('menu-container');
        menuUpdate.items.forEach(item => {
            this.updateMenuItemDisplay(item);
        });
        
        // Show notification
        this.showNotification(`Menu updated: ${menuUpdate.type}`, 'info');
    }
    
    handleOrderUpdate(orderUpdate) {
        console.log('Order status update:', orderUpdate);
        
        // Update order display
        const orderElement = document.getElementById(`order-${orderUpdate.order_id}`);
        if (orderElement) {
            orderElement.classList.remove('pending', 'preparing', 'ready', 'delivered');
            orderElement.classList.add(orderUpdate.status);
            orderElement.querySelector('.status').textContent = orderUpdate.status.toUpperCase();
        }
        
        // Play notification sound for kitchen staff
        if (orderUpdate.status === 'ready' && this.userType === 'kitchen') {
            this.playNotificationSound();
        }
        
        // Show notification
        this.showNotification(
            `Order #${orderUpdate.order_id} is ${orderUpdate.status}`,
            this.getNotificationTypeForStatus(orderUpdate.status)
        );
    }
    
    updateGenerationProgress(progress) {
        console.log('AI generation progress:', progress);
        
        // Update progress bar
        const progressBar = document.getElementById('generation-progress');
        if (progressBar) {
            progressBar.style.width = `${progress.percent}%`;
            progressBar.textContent = `${progress.current_step} (${progress.percent}%)`;
        }
    }
    
    updateAnalyticsDashboard(analytics) {
        console.log('Analytics update:', analytics);
        
        // Update dashboard metrics
        const metricElement = document.getElementById(`metric-${analytics.type}`);
        if (metricElement) {
            metricElement.textContent = analytics.value;
            metricElement.classList.add('updated');
            setTimeout(() => metricElement.classList.remove('updated'), 1000);
        }
    }
    
    handleConnectionError() {
        this.updateConnectionStatus('disconnected');
        
        if (this.reconnectAttempts < this.maxReconnectAttempts) {
            this.reconnectAttempts++;
            const delay = Math.pow(2, this.reconnectAttempts) * 1000; // Exponential backoff
            
            console.log(`Attempting to reconnect in ${delay}ms (attempt ${this.reconnectAttempts})`);
            setTimeout(() => this.connect(), delay);
        } else {
            console.error('Max reconnection attempts reached');
            this.showNotification('Connection lost. Please refresh the page.', 'error');
        }
    }
    
    disconnect() {
        if (this.eventSource) {
            this.eventSource.close();
            this.eventSource = null;
            this.updateConnectionStatus('disconnected');
        }
    }
    
    updateConnectionStatus(status) {
        const statusElement = document.getElementById('connection-status');
        if (statusElement) {
            statusElement.textContent = status;
            statusElement.className = `status ${status}`;
        }
    }
    
    showNotification(message, type = 'info') {
        // Implementation for showing user notifications
        const notification = document.createElement('div');
        notification.className = `notification ${type}`;
        notification.textContent = message;
        
        document.getElementById('notifications').appendChild(notification);
        
        setTimeout(() => {
            notification.remove();
        }, 5000);
    }
    
    playNotificationSound() {
        // Play audio notification for important events
        const audio = new Audio('/sounds/notification.mp3');
        audio.play().catch(e => console.log('Could not play notification sound:', e));
    }
    
    getNotificationTypeForStatus(status) {
        const statusTypes = {
            'pending': 'info',
            'preparing': 'warning',
            'ready': 'success',
            'delivered': 'success',
            'cancelled': 'error'
        };
        return statusTypes[status] || 'info';
    }
}

// Initialize dashboard
const dashboard = new HospitalityDashboard();

// Connect based on user role
const userType = document.body.dataset.userType || 'staff';
const channels = userType === 'manager' ? 
    ['menu', 'orders', 'analytics'] : 
    ['menu', 'orders'];

dashboard.connect(userType, channels);

// Cleanup on page unload
window.addEventListener('beforeunload', () => {
    dashboard.disconnect();
});
```

### Hybrid Implementation Example

```go
// main.go - Supporting both STDIO and SSE
package main

import (
    "context"
    "os"
    
    "q-maw/internal/server"
    "q-maw/internal/streaming"
    "q-maw/internal/config"
    "github.com/firebase/genkit/go/core/logger"
)

func main() {
    ctx := context.Background()
    cfg := config.Load()
    
    logger.FromContext(ctx).Info("Starting Q-MAW hybrid server",
        "http_port", cfg.Server.Port,
        "mcp_available", true,
        "sse_enabled", true,
    )
    
    // Initialize Genkit
    g := genkit.Init(ctx, /* ... */)
    
    // Setup flows
    setupFlows(g)
    
    // Initialize HTTP server with SSE support
    httpServer := server.New(cfg, g)
    sseManager := streaming.NewSSEManager(ctx)
    
    // Add SSE endpoint to HTTP server
    httpServer.Router.GET("/sse", sseManager.HandleSSE)
    
    // Start HTTP server (includes REST API + SSE)
    go func() {
        if err := httpServer.Start(); err != nil {
            logger.FromContext(ctx).Error("HTTP server error", "error", err)
        }
    }()
    
    // MCP server is available separately via:
    // go run ./cmd/mcp-server
    
    logger.FromContext(ctx).Info("Q-MAW services ready",
        "http_api", "http://localhost:"+cfg.Server.Port,
        "sse_endpoint", "http://localhost:"+cfg.Server.Port+"/sse",
        "mcp_server", "go run ./cmd/mcp-server",
    )
    
    // Keep main process running
    select {}
}
```

## Use Case Scenarios

### Hospitality Industry Scenarios

#### 1. Kitchen Display System (SSE)

**Scenario**: Real-time order management in hotel restaurant kitchen

```javascript
// Kitchen display connecting to Q-MAW
const kitchenDisplay = new EventSource('/sse?user_type=kitchen&channels=orders');

kitchenDisplay.addEventListener('order_status', (event) => {
    const order = JSON.parse(event.data);
    
    if (order.status === 'new') {
        // New order received - add to kitchen queue
        addOrderToKitchenQueue(order);
        playNewOrderSound();
    } else if (order.status === 'ready') {
        // Order ready - notify service staff
        highlightReadyOrder(order.order_id);
        notifyServiceStaff(order);
    }
});

kitchenDisplay.addEventListener('menu_update', (event) => {
    const menuUpdate = JSON.parse(event.data);
    
    // Update available ingredients or menu items
    updateKitchenMenuDisplay(menuUpdate);
    
    if (menuUpdate.type === 'out_of_stock') {
        showOutOfStockAlert(menuUpdate.items);
    }
});
```

#### 2. AI-Powered Menu Analysis (STDIO)

**Scenario**: Using Claude Desktop with Q-MAW MCP tools for menu optimization

```bash
# Start Q-MAW MCP server
export GEMINI_API_KEY="your_key"
go run ./cmd/mcp-server
```

**Claude Desktop Configuration:**

```json
{
  "mcpServers": {
    "q-maw": {
      "command": "go",
      "args": ["run", "./cmd/mcp-server"],
      "env": {
        "GEMINI_API_KEY": "your_key"
      }
    }
  }
}
```

**Claude Desktop Usage:**

```
User: "Please analyze our current menu for profitability and suggest optimizations using the menu-generate tool"

Claude: I'll help you analyze your menu using Q-MAW's tools. Let me use the menu-generate tool to create optimized menu items based on profitability analysis.

[Uses menu-generate tool via STDIO]
[Uses code-review tool to analyze menu pricing logic]
[Uses hospitality-analyze tool for business recommendations]

Based on the analysis, here are my recommendations:
1. High-margin appetizers: Focus on items with 70%+ margins
2. Seasonal optimization: Rotate menu items based on ingredient costs
3. Portion optimization: Adjust serving sizes for better cost control
```

#### 3. Hotel Management Dashboard (SSE)

**Scenario**: Real-time hotel operations dashboard

```javascript
// Hotel management dashboard
class HotelDashboard {
    constructor() {
        this.eventSource = new EventSource('/sse?user_type=manager&channels=orders,analytics,menu');
    }
    
    init() {
        // Real-time occupancy updates
        this.eventSource.addEventListener('occupancy_update', (event) => {
            const data = JSON.parse(event.data);
            this.updateOccupancyChart(data);
        });
        
        // Revenue tracking
        this.eventSource.addEventListener('revenue_update', (event) => {
            const data = JSON.parse(event.data);
            this.updateRevenueMetrics(data);
        });
        
        // Guest satisfaction scores
        this.eventSource.addEventListener('satisfaction_update', (event) => {
            const data = JSON.parse(event.data);
            this.updateSatisfactionScore(data);
        });
        
        // Menu performance analytics
        this.eventSource.addEventListener('menu_analytics', (event) => {
            const data = JSON.parse(event.data);
            this.updateMenuPerformance(data);
        });
    }
    
    updateOccupancyChart(data) {
        // Update real-time occupancy visualization
        const chart = this.charts.occupancy;
        chart.data.datasets[0].data = data.occupancy_rates;
        chart.update('none'); // No animation for real-time updates
    }
    
    updateRevenueMetrics(data) {
        // Update revenue dashboard
        document.getElementById('daily-revenue').textContent = 
            `$${data.daily_revenue.toLocaleString()}`;
        document.getElementById('monthly-revenue').textContent = 
            `$${data.monthly_revenue.toLocaleString()}`;
        
        // Update trend indicators
        this.updateTrendIndicator('revenue-trend', data.trend);
    }
}

const dashboard = new HotelDashboard();
dashboard.init();
```

#### 4. Staff Mobile Notifications (SSE)

**Scenario**: Mobile app for hotel staff receiving real-time notifications

```javascript
// Staff mobile app (React Native or PWA)
class StaffNotificationService {
    constructor(staffId, role) {
        this.staffId = staffId;
        this.role = role; // 'housekeeping', 'maintenance', 'front_desk'
        this.eventSource = null;
    }
    
    connect() {
        const channels = this.getChannelsForRole(this.role);
        const url = `/sse?user_type=${this.role}&channels=${channels.join(',')}&staff_id=${this.staffId}`;
        
        this.eventSource = new EventSource(url);
        
        // Room cleaning requests
        this.eventSource.addEventListener('cleaning_request', (event) => {
            const request = JSON.parse(event.data);
            this.showPushNotification(`Room ${request.room_number} needs cleaning`, {
                priority: request.priority,
                action: 'cleaning'
            });
        });
        
        // Maintenance requests
        this.eventSource.addEventListener('maintenance_request', (event) => {
            const request = JSON.parse(event.data);
            this.showPushNotification(`Maintenance needed in ${request.location}`, {
                priority: request.priority,
                action: 'maintenance'
            });
        });
        
        // Guest requests
        this.eventSource.addEventListener('guest_request', (event) => {
            const request = JSON.parse(event.data);
            this.showPushNotification(`Guest request: ${request.description}`, {
                room: request.room_number,
                action: 'guest_service'
            });
        });
    }
    
    getChannelsForRole(role) {
        const roleChannels = {
            'housekeeping': ['cleaning_requests', 'room_status'],
            'maintenance': ['maintenance_requests', 'equipment_alerts'],
            'front_desk': ['guest_requests', 'check_in', 'check_out'],
            'kitchen': ['orders', 'inventory_alerts'],
            'service': ['orders', 'guest_requests']
        };
        return roleChannels[role] || ['general'];
    }
    
    showPushNotification(message, options = {}) {
        // Show local notification
        if ('Notification' in window && Notification.permission === 'granted') {
            const notification = new Notification(message, {
                icon: '/icons/hotel-icon.png',
                badge: '/icons/badge.png',
                tag: options.action,
                requireInteraction: options.priority === 'high'
            });
            
            notification.onclick = () => {
                // Navigate to relevant screen
                this.handleNotificationClick(options);
            };
        }
        
        // Also show in-app notification
        this.showInAppNotification(message, options);
    }
}
```

## Performance Considerations

### STDIO Performance

**Memory Usage:**

```go
// Process monitoring for STDIO connections
func monitorMCPProcesses(ctx context.Context) {
    ticker := time.NewTicker(30 * time.Second)
    defer ticker.Stop()
    
    for {
        select {
        case <-ticker.C:
            processes := getMCPProcesses()
            totalMemory := int64(0)
            
            for _, proc := range processes {
                memUsage, err := proc.MemoryInfo()
                if err == nil {
                    totalMemory += int64(memUsage.RSS)
                }
            }
            
            logger.FromContext(ctx).Info("MCP process monitoring",
                "active_processes", len(processes),
                "total_memory_mb", totalMemory/(1024*1024),
                "avg_memory_per_process_mb", totalMemory/(1024*1024)/int64(len(processes)),
            )
            
            // Alert if memory usage is too high
            if totalMemory > 1024*1024*1024 { // 1GB
                logger.FromContext(ctx).Warn("High MCP memory usage detected",
                    "total_memory_gb", totalMemory/(1024*1024*1024),
                )
            }
            
        case <-ctx.Done():
            return
        }
    }
}
```

**Connection Limits:**

```go
// STDIO connection management
type MCPConnectionPool struct {
    maxConnections int
    activeConns    map[string]*MCPConnection
    waitQueue      chan *ConnectionRequest
    mutex          sync.RWMutex
}

func (pool *MCPConnectionPool) AcquireConnection(ctx context.Context, clientID string) (*MCPConnection, error) {
    pool.mutex.Lock()
    defer pool.mutex.Unlock()
    
    // Check if we're at capacity
    if len(pool.activeConns) >= pool.maxConnections {
        logger.FromContext(ctx).Warn("MCP connection pool at capacity",
            "active_connections", len(pool.activeConns),
            "max_connections", pool.maxConnections,
        )
        
        // Queue the request
        request := &ConnectionRequest{
            ClientID: clientID,
            Response: make(chan *MCPConnection, 1),
        }
        
        select {
        case pool.waitQueue <- request:
            // Wait for available connection
            select {
            case conn := <-request.Response:
                return conn, nil
            case <-ctx.Done():
                return nil, ctx.Err()
            }
        case <-ctx.Done():
            return nil, ctx.Err()
        }
    }
    
    // Create new connection
    conn, err := pool.createConnection(ctx, clientID)
    if err != nil {
        return nil, err
    }
    
    pool.activeConns[clientID] = conn
    
    logger.FromContext(ctx).Info("MCP connection acquired",
        "client_id", clientID,
        "active_connections", len(pool.activeConns),
    )
    
    return conn, nil
}
```

### SSE Performance

**Connection Scaling:**

```go
// SSE connection monitoring and scaling
type SSEMetrics struct {
    ActiveConnections    int64
    TotalEventsStreamed  int64
    AverageLatency       time.Duration
    ConnectionsPerSecond float64
    EventsPerSecond      float64
    MemoryUsageBytes     int64
}

func (sm *SSEManager) monitorPerformance(ctx context.Context) {
    ticker := time.NewTicker(10 * time.Second)
    defer ticker.Stop()
    
    var lastEventCount int64
    var lastConnectionCount int64
    lastTime := time.Now()
    
    for {
        select {
        case <-ticker.C:
            sm.mutex.RLock()
            currentConnections := int64(len(sm.clients))
            currentEvents := sm.totalEventsStreamed
            sm.mutex.RUnlock()
            
            now := time.Now()
            duration := now.Sub(lastTime).Seconds()
            
            connectionsPerSec := float64(currentConnections-lastConnectionCount) / duration
            eventsPerSec := float64(currentEvents-lastEventCount) / duration
            
            metrics := SSEMetrics{
                ActiveConnections:    currentConnections,
                TotalEventsStreamed:  currentEvents,
                ConnectionsPerSecond: connectionsPerSec,
                EventsPerSecond:      eventsPerSec,
                MemoryUsageBytes:     sm.getMemoryUsage(),
            }
            
            logger.FromContext(ctx).Info("SSE performance metrics",
                "active_connections", metrics.ActiveConnections,
                "events_per_second", fmt.Sprintf("%.2f", metrics.EventsPerSecond),
                "memory_usage_mb", metrics.MemoryUsageBytes/(1024*1024),
            )
            
            // Performance alerts
            if metrics.ActiveConnections > 1000 {
                logger.FromContext(ctx).Warn("High SSE connection count",
                    "connections", metrics.ActiveConnections,
                )
            }
            
            if metrics.EventsPerSecond > 100 {
                logger.FromContext(ctx).Info("High SSE event rate",
                    "events_per_second", metrics.EventsPerSecond,
                )
            }
            
            lastEventCount = currentEvents
            lastConnectionCount = currentConnections
            lastTime = now
            
        case <-ctx.Done():
            return
        }
    }
}
```

**Memory Optimization:**

```go
// SSE memory optimization
func (sm *SSEManager) optimizeMemory(ctx context.Context) {
    // Clean up disconnected clients
    sm.mutex.Lock()
    disconnectedClients := []string{}
    
    for clientID, client := range sm.clients {
        select {
        case <-client.Context.Done():
            disconnectedClients = append(disconnectedClients, clientID)
        default:
            // Check if client is still responsive
            if time.Since(client.LastPing) > 2*time.Minute {
                disconnectedClients = append(disconnectedClients, clientID)
            }
        }
    }
    
    for _, clientID := range disconnectedClients {
        delete(sm.clients, clientID)
    }
    sm.mutex.Unlock()
    
    if len(disconnectedClients) > 0 {
        logger.FromContext(ctx).Info("Cleaned up disconnected SSE clients",
            "cleaned_count", len(disconnectedClients),
            "remaining_clients", len(sm.clients),
        )
    }
    
    // Garbage collection hint
    if len(disconnectedClients) > 10 {
        runtime.GC()
    }
}
```

## Best Practices

### STDIO Best Practices

1. **Process Management**

   ```go
   // Always handle process cleanup
   func (client *MCPClient) Disconnect(ctx context.Context) error {
       if client.process != nil {
           // Graceful shutdown first
           client.process.Signal(os.Interrupt)
           
           // Wait for graceful shutdown
           done := make(chan error, 1)
           go func() {
               done <- client.process.Wait()
           }()
           
           select {
           case err := <-done:
               logger.FromContext(ctx).Info("MCP process shutdown gracefully")
               return err
           case <-time.After(5 * time.Second):
               // Force kill if graceful shutdown fails
               logger.FromContext(ctx).Warn("Force killing MCP process")
               return client.process.Kill()
           }
       }
       return nil
   }
   ```

2. **Error Handling and Retries**

   ```go
   // Implement retry logic for STDIO connections
   func (client *MCPClient) ExecuteWithRetry(ctx context.Context, method string, params interface{}) (interface{}, error) {
       maxRetries := 3
       backoff := time.Second
       
       for attempt := 0; attempt < maxRetries; attempt++ {
           result, err := client.Execute(ctx, method, params)
           if err == nil {
               return result, nil
           }
           
           if !isRetryableError(err) {
               return nil, err
           }
           
           if attempt < maxRetries-1 {
               logger.FromContext(ctx).Warn("MCP execution failed, retrying",
                   "attempt", attempt+1,
                   "error", err,
                   "backoff_seconds", backoff.Seconds(),
               )
               
               time.Sleep(backoff)
               backoff *= 2 // Exponential backoff
           }
       }
       
       return nil, fmt.Errorf("MCP execution failed after %d attempts", maxRetries)
   }
   ```

3. **Resource Monitoring**

   ```go
   // Monitor STDIO resource usage
   func monitorMCPResources(ctx context.Context, client *MCPClient) {
       ticker := time.NewTicker(30 * time.Second)
       defer ticker.Stop()
       
       for {
           select {
           case <-ticker.C:
               if client.process != nil {
                   memInfo, err := client.process.MemoryInfo()
                   if err == nil {
                       logger.FromContext(ctx).Debug("MCP process resource usage",
                           "pid", client.process.Pid,
                           "memory_mb", memInfo.RSS/(1024*1024),
                           "cpu_percent", memInfo.CPUPercent,
                       )
                   }
               }
           case <-ctx.Done():
               return
           }
       }
   }
   ```

### SSE Best Practices

1. **Connection Management**

   ```go
   // Implement connection limits and queuing
   func (sm *SSEManager) registerClient(ctx context.Context, client *SSEClient) error {
       sm.mutex.Lock()
       defer sm.mutex.Unlock()
       
       // Check connection limits
       if len(sm.clients) >= sm.maxConnections {
           logger.FromContext(ctx).Warn("SSE connection limit reached",
               "current_connections", len(sm.clients),
               "max_connections", sm.maxConnections,
           )
           return fmt.Errorf("connection limit reached")
       }
       
       sm.clients[client.ID] = client
       
       logger.FromContext(ctx).Info("SSE client registered",
           "client_id", client.ID,
           "user_type", client.UserType,
           "total_connections", len(sm.clients),
       )
       
       return nil
   }
   ```

2. **Event Batching and Rate Limiting**

   ```go
   // Batch events to improve performance
   type EventBatcher struct {
       events    []*SSEEvent
       batchSize int
       timeout   time.Duration
       mutex     sync.Mutex
   }
   
   func (eb *EventBatcher) AddEvent(event *SSEEvent) {
       eb.mutex.Lock()
       defer eb.mutex.Unlock()
       
       eb.events = append(eb.events, event)
       
       if len(eb.events) >= eb.batchSize {
           eb.flushEvents()
       }
   }
   
   func (eb *EventBatcher) flushEvents() {
       if len(eb.events) == 0 {
           return
       }
       
       batchEvent := &SSEEvent{
           ID:    fmt.Sprintf("batch_%d", time.Now().UnixNano()),
           Event: "batch_update",
           Data:  eb.events,
       }
       
       // Send batched event
       eb.sendBatchedEvent(batchEvent)
       
       // Clear events
       eb.events = eb.events[:0]
   }
   ```

3. **Health Checks and Monitoring**

   ```javascript
   // Client-side health monitoring
   class SSEHealthMonitor {
       constructor(eventSource) {
           this.eventSource = eventSource;
           this.lastEventTime = Date.now();
           this.healthCheckInterval = 30000; // 30 seconds
           this.maxSilentTime = 60000; // 1 minute
           
           this.startHealthCheck();
       }
       
       startHealthCheck() {
           setInterval(() => {
               const timeSinceLastEvent = Date.now() - this.lastEventTime;
               
               if (timeSinceLastEvent > this.maxSilentTime) {
                   console.warn('SSE connection appears stale, reconnecting...');
                   this.reconnect();
               }
           }, this.healthCheckInterval);
           
           // Update last event time on any event
           this.eventSource.addEventListener('message', () => {
               this.lastEventTime = Date.now();
           });
       }
       
       reconnect() {
           this.eventSource.close();
           // Trigger reconnection logic
           window.dispatchEvent(new CustomEvent('sse-reconnect'));
       }
   }
   ```

4. **Security Considerations**

   ```go
   // Implement authentication and authorization for SSE
   func (sm *SSEManager) authenticateClient(c *gin.Context) (*UserInfo, error) {
       // Extract authentication token
       token := c.GetHeader("Authorization")
       if token == "" {
           token = c.Query("token")
       }
       
       if token == "" {
           return nil, fmt.Errorf("authentication token required")
       }
       
       // Validate token
       userInfo, err := sm.authService.ValidateToken(c.Request.Context(), token)
       if err != nil {
           logger.FromContext(c.Request.Context()).Warn("SSE authentication failed",
               "error", err,
               "remote_addr", c.Request.RemoteAddr,
           )
           return nil, fmt.Errorf("invalid authentication token")
       }
       
       // Check permissions for requested channels
       requestedChannels := parseChannels(c.Query("channels"))
       for _, channel := range requestedChannels {
           if !sm.authService.HasChannelPermission(userInfo, channel) {
               logger.FromContext(c.Request.Context()).Warn("SSE channel access denied",
                   "user_id", userInfo.ID,
                   "channel", channel,
               )
               return nil, fmt.Errorf("access denied to channel: %s", channel)
           }
       }
       
       return userInfo, nil
   }
   ```

## Conclusion

Both STDIO and SSE serve important but different roles in the Q-MAW architecture:

### Choose STDIO when

- Building MCP tool integrations for AI assistants
- Need bidirectional communication with external processes
- Require process isolation for security or stability
- Working with desktop applications or command-line tools
- Implementing AI-powered development tools

### Choose SSE when

- Building real-time web dashboards for hospitality staff
- Need to push live updates to browser clients
- Implementing notification systems
- Creating responsive user interfaces
- Building mobile web applications

### Hybrid Approach

Q-MAW successfully implements both patterns:

- **STDIO** powers the MCP server for AI assistant integration
- **SSE** enables real-time web dashboards for hospitality operations
- **HTTP REST** provides traditional API access for standard integrations

This multi-protocol approach ensures Q-MAW can serve diverse client needs in the hospitality industry, from AI-powered menu optimization tools to real-time kitchen management systems.

The key is understanding the strengths and limitations of each approach and selecting the right tool for each specific use case in your hospitality technology stack.

```bash
┌─────────────────┐    ┌─────────────────┐
│   HTTP Server   │    │   MCP Server    │
│   (Port 9005)   │    │   (STDIO)       │
├─────────────────┤    ├─────────────────┤
│ • REST API      │    │ • AI Tools      │
│ • SSE Events    │    │ • Prompts       │
│ • Web Clients   │    │ • AI Assistants │
└─────────────────┘    └─────────────────┘
         │                       │
         └─────── Shared ────────┘
         • Genkit Framework
         • Database Layer
         • Configuration
         • Logging System
```

#### The hybrid architecture is now fully functional with

1. For Web Applications:
    - REST API endpoints for flows
    - Real-time SSE events for live updates
    - CORS support for browser clients
2. For AI Assistants:
    - MCP server with 11 tools
    - MCP-compliant prompt exposure
    - STDIO communication protocol
3. For Development:
    - Comprehensive test suite
    - Structured logging with github.com/firebase/genkit/go/core/logger
    - Graceful shutdown handling
    - Error handling and recovery
