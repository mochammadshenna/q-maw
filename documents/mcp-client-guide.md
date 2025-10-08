# MCP Client Guide for Q-MAW

## Overview

This comprehensive guide covers how to use Q-MAW as an MCP (Model Context Protocol) client to connect to external MCP servers and integrate their tools and resources into AI workflows. All examples include proper logging with `github.com/firebase/genkit/go/core/logger`.

## MCP Client Setup

### 1. Basic Client Configuration

```go
// cmd/mcp-client/main.go - Basic MCP Client Setup
package main

import (
    "context"
    "os"
    "os/signal"
    "syscall"

    "github.com/firebase/genkit/go/ai"
    "github.com/firebase/genkit/go/core/logger"
    "github.com/firebase/genkit/go/genkit"
    "github.com/firebase/genkit/go/plugins/googlegenai"
    "github.com/firebase/genkit/go/plugins/mcp"
)

func main() {
    ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
    defer cancel()

    logger.FromContext(ctx).Info("Starting Q-MAW MCP Client",
        "version", "1.0.0",
    )

    // Graceful shutdown handler
    go func() {
        <-ctx.Done()
        logger.FromContext(ctx).Info("Shutting down MCP client gracefully...")
        cancel()
    }()

    // Initialize Genkit for MCP client usage
    g := genkit.Init(ctx,
        genkit.WithPlugins(&googlegenai.GoogleAI{}),
        genkit.WithDefaultModel("googleai/gemini-2.0-flash"),
    )

    logger.FromContext(ctx).Info("Genkit initialized for MCP client")

    // Run MCP client examples
    runSingleServerExample(ctx, g)
    runMultipleServerExample(ctx, g)

    logger.FromContext(ctx).Info("MCP client examples completed")
}
```

### 2. Single MCP Server Connection

```go
func runSingleServerExample(ctx context.Context, g *genkit.Genkit) {
    logger.FromContext(ctx).Info("Starting single MCP server connection example")

    // Create MCP host with single server configuration
    host, err := mcp.NewMCPHost(g, mcp.MCPHostOptions{
        Name: "q-maw-single-client",
        MCPServers: []mcp.MCPServerConfig{
            {
                Name: "time-server",
                Config: mcp.MCPClientOptions{
                    Name:    "time-tools",
                    Version: "1.0.0",
                    Stdio: &mcp.StdioConfig{
                        Command: "npx",
                        Args:    []string{"-y", "@modelcontextprotocol/server-time"},
                    },
                },
            },
        },
    })

    if err != nil {
        logger.FromContext(ctx).Error("Failed to create MCP host for single server",
            "error", err,
        )
        return
    }

    logger.FromContext(ctx).Info("MCP host created successfully")

    // Get available tools from the MCP server
    tools, err := host.GetActiveTools(ctx, g)
    if err != nil {
        logger.FromContext(ctx).Error("Failed to get tools from MCP server",
            "error", err,
        )
        return
    }

    logger.FromContext(ctx).Info("Retrieved tools from MCP server",
        "server_name", "time-server",
        "tools_count", len(tools),
        "tool_names", getToolNames(tools),
    )

    // Convert tools to ToolRef for AI generation
    var toolRefs []ai.ToolRef
    for _, tool := range tools {
        toolRefs = append(toolRefs, tool)
    }

    // Example: Use MCP tools in AI generation
    logger.FromContext(ctx).Info("Demonstrating AI generation with MCP tools")

    response, err := genkit.Generate(ctx, g,
        ai.WithMessages(ai.NewUserMessage(
            ai.NewTextPart("What's the current time? Please use the available time tool."),
        )),
        ai.WithTools(toolRefs...),
        ai.WithToolChoice(ai.ToolChoiceAuto),
    )

    if err != nil {
        logger.FromContext(ctx).Error("AI generation with MCP tools failed",
            "error", err,
        )
    } else {
        logger.FromContext(ctx).Info("AI generation with MCP tools completed",
            "response_length", len(response.Text()),
            "tool_requests", len(response.ToolRequests()),
            "latency_ms", response.LatencyMs,
        )
        
        // Log the actual response for debugging
        logger.FromContext(ctx).Debug("AI response content",
            "text", response.Text(),
        )
    }

    // Cleanup: Disconnect from MCP server
    logger.FromContext(ctx).Info("Disconnecting from MCP server",
        "server_name", "time-server",
    )
}

// Helper function to extract tool names for logging
func getToolNames(tools []ai.Tool) []string {
    names := make([]string, len(tools))
    for i, tool := range tools {
        names[i] = tool.Name()
    }
    return names
}
```

### 3. Multiple MCP Servers Connection

```go
func runMultipleServerExample(ctx context.Context, g *genkit.Genkit) {
    logger.FromContext(ctx).Info("Starting multiple MCP servers connection example")

    // Create MCP host with multiple server configurations
    host, err := mcp.NewMCPHost(g, mcp.MCPHostOptions{
        Name: "q-maw-multi-client",
        MCPServers: []mcp.MCPServerConfig{
            {
                Name: "time-server",
                Config: mcp.MCPClientOptions{
                    Name:    "time-tools",
                    Version: "1.0.0",
                    Stdio: &mcp.StdioConfig{
                        Command: "npx",
                        Args:    []string{"-y", "@modelcontextprotocol/server-time"},
                    },
                },
            },
            {
                Name: "filesystem-server",
                Config: mcp.MCPClientOptions{
                    Name:    "filesystem-tools",
                    Version: "1.0.0",
                    Stdio: &mcp.StdioConfig{
                        Command: "npx",
                        Args:    []string{"-y", "@modelcontextprotocol/server-filesystem", "/tmp"},
                    },
                },
            },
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
        logger.FromContext(ctx).Error("Failed to create MCP host for multiple servers",
            "error", err,
        )
        return
    }

    logger.FromContext(ctx).Info("MCP host with multiple servers created successfully")

    // Get tools from all connected MCP servers
    tools, err := host.GetActiveTools(ctx, g)
    if err != nil {
        logger.FromContext(ctx).Error("Failed to get tools from MCP servers",
            "error", err,
        )
        return
    }

    logger.FromContext(ctx).Info("Retrieved tools from all MCP servers",
        "total_tools", len(tools),
        "tool_names", getToolNames(tools),
    )

    // Organize tools by server for better logging
    toolsByServer := organizeToolsByServer(tools)
    for serverName, serverTools := range toolsByServer {
        logger.FromContext(ctx).Info("Tools from server",
            "server_name", serverName,
            "tools_count", len(serverTools),
            "tool_names", serverTools,
        )
    }

    // Convert tools to ToolRef
    var toolRefs []ai.ToolRef
    for _, tool := range tools {
        toolRefs = append(toolRefs, tool)
    }

    // Example: Complex task using multiple MCP servers
    logger.FromContext(ctx).Info("Demonstrating complex task with multiple MCP tools")

    response, err := genkit.Generate(ctx, g,
        ai.WithMessages(ai.NewUserMessage(
            ai.NewTextPart(`Please help me with the following tasks:
1. Get the current time
2. Review this JavaScript code: function add(a, b) { return a + b; }
3. If possible, create a temporary file with the current timestamp

Use the available tools to accomplish these tasks.`),
        )),
        ai.WithTools(toolRefs...),
        ai.WithToolChoice(ai.ToolChoiceAuto),
    )

    if err != nil {
        logger.FromContext(ctx).Error("Complex task with multiple MCP tools failed",
            "error", err,
        )
    } else {
        // Analyze which tools were used
        toolsUsed := analyzeToolUsage(response)
        
        logger.FromContext(ctx).Info("Complex task with multiple MCP tools completed",
            "response_length", len(response.Text()),
            "tools_used", toolsUsed,
            "total_tool_calls", len(response.ToolRequests()),
            "latency_ms", response.LatencyMs,
        )
    }

    logger.FromContext(ctx).Info("Disconnecting from all MCP servers")
}

// Helper function to organize tools by server name
func organizeToolsByServer(tools []ai.Tool) map[string][]string {
    toolsByServer := make(map[string][]string)
    
    for _, tool := range tools {
        // Extract server name from tool (this depends on how tools are named)
        toolName := tool.Name()
        serverName := "unknown"
        
        // Try to extract server name from tool name patterns
        if strings.Contains(toolName, "time") {
            serverName = "time-server"
        } else if strings.Contains(toolName, "file") || strings.Contains(toolName, "read") || strings.Contains(toolName, "write") {
            serverName = "filesystem-server"
        } else if strings.Contains(toolName, "code-review") || strings.Contains(toolName, "menu") {
            serverName = "q-maw-server"
        }
        
        toolsByServer[serverName] = append(toolsByServer[serverName], toolName)
    }
    
    return toolsByServer
}

// Helper function to analyze which tools were used in the response
func analyzeToolUsage(response *ai.GenerateResponse) []string {
    var toolsUsed []string
    
    for _, msg := range response.History() {
        if msg.Role == ai.RoleTool {
            for _, part := range msg.Content {
                if part.IsToolResponse() && part.ToolResponse != nil {
                    toolsUsed = append(toolsUsed, part.ToolResponse.Name)
                }
            }
        }
    }
    
    return toolsUsed
}
```

## Advanced MCP Client Patterns

### 1. Custom MCP Client Wrapper

```go
// internal/mcp/client.go - Custom MCP Client Implementation
package mcp

import (
    "context"
    "fmt"
    "sync"
    "time"

    "github.com/firebase/genkit/go/ai"
    "github.com/firebase/genkit/go/core/logger"
    "github.com/firebase/genkit/go/genkit"
    "github.com/firebase/genkit/go/plugins/mcp"
)

type MCPClient struct {
    config       MCPServerConfig
    host         *mcp.MCPHost
    tools        map[string]ai.Tool
    resources    map[string]ai.Resource
    connected    bool
    lastActivity time.Time
    mutex        sync.RWMutex
}

type MCPServerConfig struct {
    Name        string            `json:"name"`
    Type        string            `json:"type"` // "stdio", "tcp"
    Command     string            `json:"command,omitempty"`
    Args        []string          `json:"args,omitempty"`
    Address     string            `json:"address,omitempty"`
    Port        int               `json:"port,omitempty"`
    Environment map[string]string `json:"environment,omitempty"`
    Timeout     time.Duration     `json:"timeout,omitempty"`
}

func NewMCPClient(config MCPServerConfig) *MCPClient {
    if config.Timeout == 0 {
        config.Timeout = 30 * time.Second
    }
    
    return &MCPClient{
        config:    config,
        tools:     make(map[string]ai.Tool),
        resources: make(map[string]ai.Resource),
        connected: false,
    }
}

func (c *MCPClient) Connect(ctx context.Context, g *genkit.Genkit) error {
    c.mutex.Lock()
    defer c.mutex.Unlock()

    if c.connected {
        logger.FromContext(ctx).Info("MCP client already connected",
            "server_name", c.config.Name,
        )
        return nil
    }

    logger.FromContext(ctx).Info("Connecting to MCP server",
        "server_name", c.config.Name,
        "type", c.config.Type,
        "timeout_seconds", c.config.Timeout.Seconds(),
    )

    // Create MCP host configuration
    var mcpConfig mcp.MCPClientOptions
    
    switch c.config.Type {
    case "stdio":
        mcpConfig = mcp.MCPClientOptions{
            Name:    c.config.Name,
            Version: "1.0.0",
            Stdio: &mcp.StdioConfig{
                Command: c.config.Command,
                Args:    c.config.Args,
            },
        }
    case "tcp":
        // TCP configuration (future implementation)
        return fmt.Errorf("TCP transport not yet implemented")
    default:
        return fmt.Errorf("unsupported transport type: %s", c.config.Type)
    }

    // Create MCP host
    host, err := mcp.NewMCPHost(g, mcp.MCPHostOptions{
        Name: fmt.Sprintf("%s-client", c.config.Name),
        MCPServers: []mcp.MCPServerConfig{
            {
                Name:   c.config.Name,
                Config: mcpConfig,
            },
        },
    })

    if err != nil {
        logger.FromContext(ctx).Error("Failed to create MCP host",
            "server_name", c.config.Name,
            "error", err,
        )
        return fmt.Errorf("failed to create MCP host: %w", err)
    }

    c.host = host

    // Get tools from the server
    tools, err := host.GetActiveTools(ctx, g)
    if err != nil {
        logger.FromContext(ctx).Error("Failed to get tools from MCP server",
            "server_name", c.config.Name,
            "error", err,
        )
        return fmt.Errorf("failed to get tools: %w", err)
    }

    // Cache tools
    for _, tool := range tools {
        c.tools[tool.Name()] = tool
    }

    // Get resources from the server
    resources, err := host.GetActiveResources(ctx)
    if err != nil {
        logger.FromContext(ctx).Warn("Failed to get resources from MCP server",
            "server_name", c.config.Name,
            "error", err,
        )
        // Resources are optional, continue without them
    } else {
        // Cache resources
        for _, resource := range resources {
            c.resources[resource.Name()] = resource
        }
    }

    c.connected = true
    c.lastActivity = time.Now()

    logger.FromContext(ctx).Info("Successfully connected to MCP server",
        "server_name", c.config.Name,
        "tools_count", len(c.tools),
        "resources_count", len(c.resources),
    )

    return nil
}

func (c *MCPClient) GetTool(name string) (ai.Tool, bool) {
    c.mutex.RLock()
    defer c.mutex.RUnlock()
    
    tool, exists := c.tools[name]
    return tool, exists
}

func (c *MCPClient) GetAllTools() map[string]ai.Tool {
    c.mutex.RLock()
    defer c.mutex.RUnlock()
    
    // Return a copy to avoid race conditions
    tools := make(map[string]ai.Tool)
    for name, tool := range c.tools {
        tools[name] = tool
    }
    
    return tools
}

func (c *MCPClient) GetResource(name string) (ai.Resource, bool) {
    c.mutex.RLock()
    defer c.mutex.RUnlock()
    
    resource, exists := c.resources[name]
    return resource, exists
}

func (c *MCPClient) GetAllResources() map[string]ai.Resource {
    c.mutex.RLock()
    defer c.mutex.RUnlock()
    
    // Return a copy to avoid race conditions
    resources := make(map[string]ai.Resource)
    for name, resource := range c.resources {
        resources[name] = resource
    }
    
    return resources
}

func (c *MCPClient) ExecuteTool(ctx context.Context, toolName string, input interface{}) (interface{}, error) {
    c.mutex.Lock()
    c.lastActivity = time.Now()
    c.mutex.Unlock()

    logger.FromContext(ctx).Info("Executing MCP tool",
        "server_name", c.config.Name,
        "tool_name", toolName,
    )

    tool, exists := c.GetTool(toolName)
    if !exists {
        logger.FromContext(ctx).Error("Tool not found",
            "server_name", c.config.Name,
            "tool_name", toolName,
            "available_tools", c.getToolNames(),
        )
        return nil, fmt.Errorf("tool %s not found", toolName)
    }

    // Create tool context
    toolCtx := &ai.ToolContext{Context: ctx}

    // Execute tool with timeout
    ctxTimeout, cancel := context.WithTimeout(ctx, c.config.Timeout)
    defer cancel()

    toolCtx.Context = ctxTimeout
    
    result, err := tool.Execute(toolCtx, input)
    if err != nil {
        if ctxTimeout.Err() == context.DeadlineExceeded {
            logger.FromContext(ctx).Warn("MCP tool execution timeout",
                "server_name", c.config.Name,
                "tool_name", toolName,
                "timeout_seconds", c.config.Timeout.Seconds(),
            )
            return nil, fmt.Errorf("tool execution timeout")
        }
        
        logger.FromContext(ctx).Error("MCP tool execution failed",
            "server_name", c.config.Name,
            "tool_name", toolName,
            "error", err,
        )
        return nil, fmt.Errorf("tool execution failed: %w", err)
    }

    logger.FromContext(ctx).Info("MCP tool executed successfully",
        "server_name", c.config.Name,
        "tool_name", toolName,
        "result_type", fmt.Sprintf("%T", result),
    )

    return result, nil
}

func (c *MCPClient) IsConnected() bool {
    c.mutex.RLock()
    defer c.mutex.RUnlock()
    
    return c.connected
}

func (c *MCPClient) GetLastActivity() time.Time {
    c.mutex.RLock()
    defer c.mutex.RUnlock()
    
    return c.lastActivity
}

func (c *MCPClient) Disconnect(ctx context.Context) error {
    c.mutex.Lock()
    defer c.mutex.Unlock()

    if !c.connected {
        return nil
    }

    logger.FromContext(ctx).Info("Disconnecting from MCP server",
        "server_name", c.config.Name,
    )

    // Clear cached tools and resources
    c.tools = make(map[string]ai.Tool)
    c.resources = make(map[string]ai.Resource)
    c.connected = false
    c.host = nil

    logger.FromContext(ctx).Info("Disconnected from MCP server",
        "server_name", c.config.Name,
    )

    return nil
}

func (c *MCPClient) getToolNames() []string {
    names := make([]string, 0, len(c.tools))
    for name := range c.tools {
        names = append(names, name)
    }
    return names
}
```

### 2. MCP Client Manager

```go
// internal/mcp/manager.go - Multiple MCP Client Management
package mcp

import (
    "context"
    "fmt"
    "sync"
    "time"

    "github.com/firebase/genkit/go/ai"
    "github.com/firebase/genkit/go/core/logger"
    "github.com/firebase/genkit/go/genkit"
)

type MCPManager struct {
    clients map[string]*MCPClient
    genkit  *genkit.Genkit
    mutex   sync.RWMutex
}

func NewMCPManager(g *genkit.Genkit) *MCPManager {
    return &MCPManager{
        clients: make(map[string]*MCPClient),
        genkit:  g,
    }
}

func (m *MCPManager) AddServer(ctx context.Context, config MCPServerConfig) error {
    m.mutex.Lock()
    defer m.mutex.Unlock()

    logger.FromContext(ctx).Info("Adding MCP server to manager",
        "server_name", config.Name,
        "type", config.Type,
    )

    if _, exists := m.clients[config.Name]; exists {
        logger.FromContext(ctx).Warn("MCP server already exists, replacing",
            "server_name", config.Name,
        )
    }

    client := NewMCPClient(config)
    if err := client.Connect(ctx, m.genkit); err != nil {
        logger.FromContext(ctx).Error("Failed to connect to MCP server",
            "server_name", config.Name,
            "error", err,
        )
        return fmt.Errorf("failed to connect to server %s: %w", config.Name, err)
    }

    m.clients[config.Name] = client

    logger.FromContext(ctx).Info("MCP server added successfully",
        "server_name", config.Name,
        "total_servers", len(m.clients),
    )

    return nil
}

func (m *MCPManager) RemoveServer(ctx context.Context, serverName string) error {
    m.mutex.Lock()
    defer m.mutex.Unlock()

    logger.FromContext(ctx).Info("Removing MCP server from manager",
        "server_name", serverName,
    )

    client, exists := m.clients[serverName]
    if !exists {
        logger.FromContext(ctx).Warn("MCP server not found",
            "server_name", serverName,
        )
        return fmt.Errorf("server %s not found", serverName)
    }

    if err := client.Disconnect(ctx); err != nil {
        logger.FromContext(ctx).Error("Failed to disconnect from MCP server",
            "server_name", serverName,
            "error", err,
        )
    }

    delete(m.clients, serverName)

    logger.FromContext(ctx).Info("MCP server removed successfully",
        "server_name", serverName,
        "remaining_servers", len(m.clients),
    )

    return nil
}

func (m *MCPManager) GetAllTools(ctx context.Context) map[string]ai.Tool {
    m.mutex.RLock()
    defer m.mutex.RUnlock()

    allTools := make(map[string]ai.Tool)

    for serverName, client := range m.clients {
        if !client.IsConnected() {
            logger.FromContext(ctx).Warn("Skipping disconnected MCP server",
                "server_name", serverName,
            )
            continue
        }

        tools := client.GetAllTools()
        for toolName, tool := range tools {
            // Prefix tool name with server name to avoid conflicts
            prefixedName := fmt.Sprintf("%s/%s", serverName, toolName)
            allTools[prefixedName] = tool
        }

        logger.FromContext(ctx).Debug("Retrieved tools from MCP server",
            "server_name", serverName,
            "tools_count", len(tools),
        )
    }

    logger.FromContext(ctx).Info("Retrieved all tools from MCP servers",
        "total_tools", len(allTools),
        "active_servers", len(m.clients),
    )

    return allTools
}

func (m *MCPManager) GetAllResources(ctx context.Context) map[string]ai.Resource {
    m.mutex.RLock()
    defer m.mutex.RUnlock()

    allResources := make(map[string]ai.Resource)

    for serverName, client := range m.clients {
        if !client.IsConnected() {
            continue
        }

        resources := client.GetAllResources()
        for resourceName, resource := range resources {
            // Prefix resource name with server name to avoid conflicts
            prefixedName := fmt.Sprintf("%s/%s", serverName, resourceName)
            allResources[prefixedName] = resource
        }

        logger.FromContext(ctx).Debug("Retrieved resources from MCP server",
            "server_name", serverName,
            "resources_count", len(resources),
        )
    }

    logger.FromContext(ctx).Info("Retrieved all resources from MCP servers",
        "total_resources", len(allResources),
        "active_servers", len(m.clients),
    )

    return allResources
}

func (m *MCPManager) ExecuteToolOnServer(ctx context.Context, serverName, toolName string, input interface{}) (interface{}, error) {
    m.mutex.RLock()
    client, exists := m.clients[serverName]
    m.mutex.RUnlock()

    if !exists {
        logger.FromContext(ctx).Error("MCP server not found for tool execution",
            "server_name", serverName,
            "tool_name", toolName,
        )
        return nil, fmt.Errorf("server %s not found", serverName)
    }

    if !client.IsConnected() {
        logger.FromContext(ctx).Error("MCP server not connected for tool execution",
            "server_name", serverName,
            "tool_name", toolName,
        )
        return nil, fmt.Errorf("server %s not connected", serverName)
    }

    return client.ExecuteTool(ctx, toolName, input)
}

func (m *MCPManager) GetServerStatus(ctx context.Context) map[string]ServerStatus {
    m.mutex.RLock()
    defer m.mutex.RUnlock()

    status := make(map[string]ServerStatus)

    for serverName, client := range m.clients {
        tools := client.GetAllTools()
        resources := client.GetAllResources()
        
        status[serverName] = ServerStatus{
            Name:         serverName,
            Connected:    client.IsConnected(),
            ToolsCount:   len(tools),
            ResourcesCount: len(resources),
            LastActivity: client.GetLastActivity(),
        }
    }

    logger.FromContext(ctx).Debug("Retrieved server status",
        "servers_count", len(status),
    )

    return status
}

func (m *MCPManager) HealthCheck(ctx context.Context) error {
    m.mutex.RLock()
    defer m.mutex.RUnlock()

    var disconnectedServers []string

    for serverName, client := range m.clients {
        if !client.IsConnected() {
            disconnectedServers = append(disconnectedServers, serverName)
        }
    }

    if len(disconnectedServers) > 0 {
        logger.FromContext(ctx).Warn("Some MCP servers are disconnected",
            "disconnected_servers", disconnectedServers,
            "total_servers", len(m.clients),
        )
        return fmt.Errorf("disconnected servers: %v", disconnectedServers)
    }

    logger.FromContext(ctx).Info("All MCP servers are healthy",
        "total_servers", len(m.clients),
    )

    return nil
}

func (m *MCPManager) Shutdown(ctx context.Context) error {
    m.mutex.Lock()
    defer m.mutex.Unlock()

    logger.FromContext(ctx).Info("Shutting down MCP manager",
        "servers_count", len(m.clients),
    )

    var errors []error

    for serverName, client := range m.clients {
        if err := client.Disconnect(ctx); err != nil {
            logger.FromContext(ctx).Error("Failed to disconnect from MCP server during shutdown",
                "server_name", serverName,
                "error", err,
            )
            errors = append(errors, fmt.Errorf("server %s: %w", serverName, err))
        }
    }

    m.clients = make(map[string]*MCPClient)

    if len(errors) > 0 {
        logger.FromContext(ctx).Error("Some errors occurred during MCP manager shutdown",
            "errors_count", len(errors),
        )
        return fmt.Errorf("shutdown errors: %v", errors)
    }

    logger.FromContext(ctx).Info("MCP manager shutdown completed successfully")
    return nil
}

type ServerStatus struct {
    Name           string    `json:"name"`
    Connected      bool      `json:"connected"`
    ToolsCount     int       `json:"tools_count"`
    ResourcesCount int       `json:"resources_count"`
    LastActivity   time.Time `json:"last_activity"`
}
```

### 3. Configuration-Based Client Setup

```go
// Configuration file: configs/mcp-clients.json
{
  "mcp_clients": {
    "servers": [
      {
        "name": "time-server",
        "type": "stdio",
        "command": "npx",
        "args": ["-y", "@modelcontextprotocol/server-time"],
        "timeout": "30s",
        "environment": {
          "NODE_ENV": "production"
        }
      },
      {
        "name": "filesystem-server",
        "type": "stdio",
        "command": "npx",
        "args": ["-y", "@modelcontextprotocol/server-filesystem", "/tmp"],
        "timeout": "60s"
      },
      {
        "name": "q-maw-server",
        "type": "stdio",
        "command": "go",
        "args": ["run", "./cmd/mcp-server"],
        "timeout": "120s"
      }
    ]
  }
}

// Configuration loading
func LoadMCPClientConfig(configPath string) (*MCPClientConfig, error) {
    data, err := os.ReadFile(configPath)
    if err != nil {
        return nil, fmt.Errorf("failed to read config file: %w", err)
    }

    var config MCPClientConfig
    if err := json.Unmarshal(data, &config); err != nil {
        return nil, fmt.Errorf("failed to parse config: %w", err)
    }

    return &config, nil
}

// Usage example with configuration
func runConfigBasedClient(ctx context.Context, g *genkit.Genkit) {
    logger.FromContext(ctx).Info("Starting configuration-based MCP client")

    // Load configuration
    config, err := LoadMCPClientConfig("configs/mcp-clients.json")
    if err != nil {
        logger.FromContext(ctx).Error("Failed to load MCP client configuration",
            "error", err,
        )
        return
    }

    logger.FromContext(ctx).Info("MCP client configuration loaded",
        "servers_count", len(config.MCPClients.Servers),
    )

    // Create and configure MCP manager
    manager := NewMCPManager(g)

    // Add all configured servers
    for _, serverConfig := range config.MCPClients.Servers {
        if err := manager.AddServer(ctx, serverConfig); err != nil {
            logger.FromContext(ctx).Error("Failed to add MCP server",
                "server_name", serverConfig.Name,
                "error", err,
            )
            continue
        }
    }

    // Perform health check
    if err := manager.HealthCheck(ctx); err != nil {
        logger.FromContext(ctx).Warn("MCP health check failed",
            "error", err,
        )
    }

    // Get all available tools
    tools := manager.GetAllTools(ctx)
    
    // Convert to ToolRef for AI generation
    var toolRefs []ai.ToolRef
    for _, tool := range tools {
        toolRefs = append(toolRefs, tool)
    }

    // Example usage with all configured tools
    response, err := genkit.Generate(ctx, g,
        ai.WithMessages(ai.NewUserMessage(
            ai.NewTextPart("Please help me with multiple tasks using available tools: get current time, review some code, and check filesystem if possible."),
        )),
        ai.WithTools(toolRefs...),
        ai.WithToolChoice(ai.ToolChoiceAuto),
    )

    if err != nil {
        logger.FromContext(ctx).Error("Multi-tool generation failed",
            "error", err,
        )
    } else {
        logger.FromContext(ctx).Info("Multi-tool generation completed",
            "response_length", len(response.Text()),
            "tools_available", len(toolRefs),
        )
    }

    // Cleanup
    if err := manager.Shutdown(ctx); err != nil {
        logger.FromContext(ctx).Error("Failed to shutdown MCP manager",
            "error", err,
        )
    }
}
```

This comprehensive MCP Client Guide provides detailed examples and patterns for integrating Q-MAW with external MCP servers, enabling powerful AI workflows that leverage tools and resources from multiple sources.
