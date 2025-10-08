# MCP Architecture Documentation for Q-MAW

## Overview

This document provides comprehensive architectural documentation for the Model Context Protocol (MCP) integration in Q-MAW (AI-Powered Menu Management System). It covers MCP server/client patterns, tool exposure, resource management, and advanced self-hosting architectures with proper logging using `github.com/firebase/genkit/go/core/logger`.

## MCP Architecture Fundamentals

### 1. MCP Protocol Overview

The Model Context Protocol (MCP) enables AI applications to securely connect to data sources and tools through a standardized interface. Q-MAW implements both MCP server and client capabilities with a complete AI Agent Pattern including session management, chat history, and context memory.

```mermaid
graph TB
    subgraph "MCP Ecosystem"
        Client[MCP Client<br/>Claude Desktop, VS Code]
        Server[Q-MAW MCP Server<br/>Tools & Resources]
        Inspector[MCP Inspector<br/>Debug & Test]
    end
    
    subgraph "Q-MAW Internal"
        App[Main Application]
        Flows[AI Flows]
        Tools[Tool Handlers]
        Resources[Resource Providers]
    end
    
    Client -->|stdio/tcp| Server
    Inspector -->|stdio/tcp| Server
    Server --> Tools
    Server --> Resources
    Tools --> Flows
    Resources --> App
    
    style Server fill:#e3f2fd
    style Tools fill:#fff3e0
    style Resources fill:#f3e5f5
```

### 2. Q-MAW MCP Implementation Architecture

#### Core Components

```go
// MCP Server Architecture
type MCPServerComponents struct {
    Server      *mcp.MCPServer      // Core MCP server
    Tools       []MCPTool           // Exposed tools
    Resources   []MCPResource       // Exposed resources
    Transport   TransportLayer      // stdio/tcp transport
    Logger      *logger.Logger      // Structured logging
}

// MCP Client Architecture  
type MCPClientComponents struct {
    Host        *mcp.MCPHost        // MCP host manager
    Clients     []*mcp.MCPClient    // Connected clients
    ToolCache   map[string]Tool     // Cached tools
    Resources   map[string]Resource // Cached resources
    Logger      *logger.Logger      // Structured logging
}
```

## MCP Server Architecture

### 1. Server Implementation Pattern

```go
// cmd/mcp-server/main.go - MCP Server Entry Point
func main() {
    ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
    defer cancel()

    logger.FromContext(ctx).Info("Starting Q-MAW MCP Server",
        "version", "1.0.0",
        "protocol", "MCP",
    )

    // Load configuration
    cfg := config.Load()

    // Initialize Genkit with plugins
    g := genkit.Init(ctx,
        genkit.WithPlugins(&googlegenai.GoogleAI{}),
        genkit.WithPromptDir(cfg.Genkit.PromptDir),
    )

    // Initialize models
    _ = googlegenai.GoogleAIModel(g, cfg.AI.ModelName)
    _ = googlegenai.GoogleAIEmbedder(g, cfg.AI.EmbedderName)

    // Initialize database (optional)
    var db *database.Database
    if cfg.Database.ConnectionString != "" {
        var err error
        db, err = database.New(&cfg.Database, g)
        if err != nil {
            logger.FromContext(ctx).Warn("Database initialization failed",
                "error", err,
                "continuing", "without database support",
            )
        } else {
            defer db.Close()
            if err := db.SetupDatabase(ctx); err != nil {
                logger.FromContext(ctx).Warn("Database setup failed",
                    "error", err,
                )
            } else {
                logger.FromContext(ctx).Info("Database initialized successfully")
            }
        }
    }

    // Define MCP tools
    setupMCPTools(g, db)

    // Create MCP server
    server := mcp.NewMCPServer(g, mcp.MCPServerOptions{
        Name:    "q-maw",
        Version: "1.0.0",
    })

    // Add MCP-compliant prompt tools
    setupMCPPromptTools(g, cfg)

    logger.FromContext(ctx).Info("Q-MAW MCP Server ready",
        "registered_tools", len(server.ListRegisteredTools()),
        "transport", "stdio",
    )

    // Start MCP server with stdio transport
    if err := server.ServeStdio(); err != nil && err != context.Canceled {
        logger.FromContext(ctx).Error("MCP server error", "error", err)
        os.Exit(1)
    }
}
```

### 2. Tool Definition Architecture

```go
// MCP Tool Definition Pattern
func setupMCPTools(g *genkit.Genkit, db *database.Database) {
    logger.FromContext(context.Background()).Info("Setting up MCP tools")

    // Define AI-powered tools with timeout handling
    tools := []MCPToolDefinition{
        {
            Name:        "code-review",
            Description: "Performs comprehensive code review with hospitality industry standards",
            Handler:     createCodeReviewTool(g),
            Timeout:     2 * time.Minute,
        },
        {
            Name:        "menu-generate",
            Description: "Generates creative menu items for hospitality businesses",
            Handler:     createMenuGenerateTool(g),
            Timeout:     1 * time.Minute,
        },
        {
            Name:        "text-encode",
            Description: "Encodes text for various formats and use cases",
            Handler:     createTextEncodeTool(g),
            Timeout:     30 * time.Second,
        },
        {
            Name:        "hospitality-analyze",
            Description: "Analyzes hospitality business scenarios and provides recommendations",
            Handler:     createHospitalityAnalyzeTool(g),
            Timeout:     90 * time.Second,
        },
        {
            Name:        "workflow-assist",
            Description: "Provides development workflow assistance and best practices",
            Handler:     createWorkflowAssistTool(g),
            Timeout:     45 * time.Second,
        },
    }

    for _, toolDef := range tools {
        genkit.DefineTool(g, toolDef.Name, toolDef.Description, 
            createTimeoutWrapper(toolDef.Handler, toolDef.Timeout))
        
        logger.FromContext(context.Background()).Info("MCP tool registered",
            "tool_name", toolDef.Name,
            "timeout_seconds", toolDef.Timeout.Seconds(),
        )
    }

    logger.FromContext(context.Background()).Info("All MCP tools registered",
        "total_tools", len(tools),
    )
}

// Timeout wrapper for all MCP tools
func createTimeoutWrapper(handler interface{}, timeout time.Duration) interface{} {
    return func(ctx *ai.ToolContext, input interface{}) (interface{}, error) {
        logger.FromContext(ctx.Context).Debug("Tool execution started with timeout",
            "timeout_seconds", timeout.Seconds(),
        )

        // Create timeout context
        ctxTimeout, cancel := context.WithTimeout(ctx.Context, timeout)
        defer cancel()

        // Execute with timeout
        done := make(chan struct {
            result interface{}
            err    error
        }, 1)

        go func() {
            // Create new tool context with timeout
            timeoutCtx := &ai.ToolContext{Context: ctxTimeout}
            
            // Execute original handler
            result, err := executeToolHandler(handler, timeoutCtx, input)
            done <- struct {
                result interface{}
                err    error
            }{result, err}
        }()

        select {
        case result := <-done:
            if result.err != nil {
                logger.FromContext(ctx.Context).Error("Tool execution failed",
                    "error", result.err,
                )
                return nil, result.err
            }
            
            logger.FromContext(ctx.Context).Info("Tool execution completed",
                "has_result", result.result != nil,
            )
            return result.result, nil

        case <-ctxTimeout.Done():
            logger.FromContext(ctx.Context).Warn("Tool execution timeout",
                "timeout_seconds", timeout.Seconds(),
            )
            return map[string]interface{}{
                "error":   "timeout",
                "message": "Tool execution timed out. Please try again with simpler input.",
                "timeout": timeout.Seconds(),
            }, nil
        }
    }
}
```

### 3. MCP-Compliant Prompt Tools

```go
// MCP Prompt Tools Implementation
func setupMCPPromptTools(g *genkit.Genkit, cfg *config.Config) {
    logger.FromContext(context.Background()).Info("Setting up MCP-compliant prompt tools")

    // MCP-compliant prompts/list tool
    genkit.DefineTool(g, "prompts/list", "List all available prompts (MCP-compliant)",
        func(ctx *ai.ToolContext, input struct{}) (map[string]interface{}, error) {
            logger.FromContext(ctx.Context).Debug("Listing available prompts")

            var prompts []map[string]interface{}

            err := filepath.Walk(cfg.Genkit.PromptDir, func(path string, info os.FileInfo, err error) error {
                if err != nil {
                    logger.FromContext(ctx.Context).Warn("Error walking prompts directory",
                        "error", err,
                        "path", path,
                    )
                    return nil // Continue walking
                }

                if !info.IsDir() && strings.HasSuffix(path, ".prompt") {
                    relPath, err := filepath.Rel(cfg.Genkit.PromptDir, path)
                    if err != nil {
                        logger.FromContext(ctx.Context).Warn("Error getting relative path",
                            "error", err,
                            "path", path,
                        )
                        return nil
                    }

                    promptName := strings.TrimSuffix(relPath, ".prompt")
                    args := parsePromptArguments(path)

                    prompts = append(prompts, map[string]interface{}{
                        "name":        promptName,
                        "title":       promptName,
                        "description": fmt.Sprintf("Genkit prompt: %s", promptName),
                        "arguments":   args,
                    })

                    logger.FromContext(ctx.Context).Debug("Prompt discovered",
                        "name", promptName,
                        "arguments_count", len(args),
                    )
                }
                return nil
            })

            if err != nil {
                logger.FromContext(ctx.Context).Error("Failed to scan prompts directory",
                    "error", err,
                )
                return nil, fmt.Errorf("failed to scan prompts: %w", err)
            }

            logger.FromContext(ctx.Context).Info("Prompts listed successfully",
                "total_prompts", len(prompts),
            )

            return map[string]interface{}{
                "prompts": prompts,
            }, nil
        })

    // MCP-compliant prompts/get tool
    genkit.DefineTool(g, "prompts/get", "Get and execute a prompt (MCP-compliant)",
        func(ctx *ai.ToolContext, input struct {
            Name      string            `json:"name" description:"Name of the prompt"`
            Arguments map[string]string `json:"arguments,omitempty" description:"Arguments for the prompt (MCP only supports strings)"`
        }) (map[string]interface{}, error) {
            logger.FromContext(ctx.Context).Info("Executing prompt",
                "prompt_name", input.Name,
                "arguments_count", len(input.Arguments),
            )

            // Add timeout context
            ctxTimeout, cancel := context.WithTimeout(ctx.Context, 5*time.Minute)
            defer cancel()

            // Look up the prompt in Genkit
            prompt := genkit.LookupPrompt(g, input.Name)
            if prompt == nil {
                logger.FromContext(ctx.Context).Error("Prompt not found",
                    "prompt_name", input.Name,
                )
                return nil, fmt.Errorf("prompt not found: %s", input.Name)
            }

            // Convert string arguments to interface{} map for Genkit
            args := make(map[string]interface{})
            for k, v := range input.Arguments {
                args[k] = v
            }

            logger.FromContext(ctx.Context).Debug("Converting arguments for prompt execution",
                "original_args", input.Arguments,
                "converted_args", args,
            )

            // Execute the prompt
            resp, err := prompt.Execute(ctxTimeout, ai.WithInput(args))
            if err != nil {
                if ctxTimeout.Err() == context.DeadlineExceeded {
                    logger.FromContext(ctx.Context).Warn("Prompt execution timeout",
                        "prompt_name", input.Name,
                        "timeout_minutes", 5,
                    )
                    return map[string]interface{}{
                        "name":    input.Name,
                        "content": "Prompt execution timed out. Please try again later.",
                        "error":   "timeout",
                    }, nil
                }
                
                logger.FromContext(ctx.Context).Error("Prompt execution failed",
                    "prompt_name", input.Name,
                    "error", err,
                )
                return nil, fmt.Errorf("failed to execute prompt: %w", err)
            }

            logger.FromContext(ctx.Context).Info("Prompt executed successfully",
                "prompt_name", input.Name,
                "response_length", len(resp.Text()),
                "latency_ms", resp.LatencyMs,
            )

            return map[string]interface{}{
                "name":      input.Name,
                "content":   resp.Text(),
                "arguments": input.Arguments,
            }, nil
        })

    logger.FromContext(context.Background()).Info("MCP-compliant prompt tools registered",
        "tools", []string{"prompts/list", "prompts/get"},
    )
}
```

## MCP Client Architecture

### 1. Client Implementation Pattern

```go
// cmd/mcp-client/main.go - MCP Client Entry Point
func main() {
    ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
    defer cancel()

    logger.FromContext(ctx).Info("Starting Q-MAW MCP Client",
        "version", "1.0.0",
    )

    // Initialize Genkit for client
    g := genkit.Init(ctx,
        genkit.WithPlugins(&googlegenai.GoogleAI{}),
        genkit.WithDefaultModel("googleai/gemini-2.0-flash"),
    )

    // Run client examples
    runSingleServerExample(ctx, g)
    runMultipleServerExample(ctx, g)

    logger.FromContext(ctx).Info("MCP client examples completed")
}

func runSingleServerExample(ctx context.Context, g *genkit.Genkit) {
    logger.FromContext(ctx).Info("Starting single server example")

    // Create MCP host with single server
    host, err := mcp.NewMCPHost(g, mcp.MCPHostOptions{
        Name: "q-maw-client",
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
        logger.FromContext(ctx).Error("Failed to create MCP host",
            "error", err,
        )
        return
    }

    // Get tools from MCP server
    tools, err := host.GetActiveTools(ctx, g)
    if err != nil {
        logger.FromContext(ctx).Error("Failed to get tools from MCP server",
            "error", err,
        )
        return
    }

    logger.FromContext(ctx).Info("Connected to MCP server",
        "tools_count", len(tools),
        "tools", getToolNames(tools),
    )

    // Convert to ToolRef for generation
    var toolRefs []ai.ToolRef
    for _, tool := range tools {
        toolRefs = append(toolRefs, tool)
    }

    // Example: Use MCP tools in AI generation
    logger.FromContext(ctx).Info("Starting demo: AI generation with MCP tools")

    response, err := genkit.Generate(ctx, g,
        ai.WithMessages(ai.NewUserMessage(
            ai.NewTextPart("Please review this JavaScript code: function hello() { console.log('Hello World'); }"),
        )),
        ai.WithTools(toolRefs...),
        ai.WithToolChoice(ai.ToolChoiceAuto),
    )

    if err != nil {
        logger.FromContext(ctx).Error("Generation with MCP tools failed",
            "error", err,
        )
    } else {
        logger.FromContext(ctx).Info("Generation with MCP tools completed",
            "response_length", len(response.Text()),
            "tools_used", len(response.ToolRequests()),
        )
    }
}
```

### 2. MCP Manager Architecture

```go
// internal/mcp/manager.go - Multiple MCP Server Management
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

func (m *MCPManager) Start(ctx context.Context, serverConfigs []MCPServerConfig) error {
    logger.FromContext(ctx).Info("Starting MCP Manager",
        "server_count", len(serverConfigs),
    )

    for _, serverConfig := range serverConfigs {
        logger.FromContext(ctx).Info("Initializing MCP server connection",
            "server_name", serverConfig.Name,
            "server_type", serverConfig.Type,
        )

        client := NewMCPClient(serverConfig)
        
        if err := client.Connect(ctx); err != nil {
            logger.FromContext(ctx).Error("Failed to connect to MCP server",
                "server_name", serverConfig.Name,
                "error", err,
            )
            continue
        }

        m.mutex.Lock()
        m.clients[serverConfig.Name] = client
        m.mutex.Unlock()

        logger.FromContext(ctx).Info("MCP server connected successfully",
            "server_name", serverConfig.Name,
            "tools_count", len(client.GetTools()),
        )
    }

    logger.FromContext(ctx).Info("MCP Manager started",
        "connected_servers", len(m.clients),
    )

    return nil
}

func (m *MCPManager) GetAllTools(ctx context.Context) map[string]*ToolInfo {
    m.mutex.RLock()
    defer m.mutex.RUnlock()

    allTools := make(map[string]*ToolInfo)

    for serverName, client := range m.clients {
        tools := client.GetTools()
        
        logger.FromContext(ctx).Debug("Retrieving tools from server",
            "server_name", serverName,
            "tools_count", len(tools),
        )

        for toolName, toolInfo := range tools {
            // Prefix tool name with server name to avoid conflicts
            prefixedName := fmt.Sprintf("%s/%s", serverName, toolName)
            toolInfo.Server = serverName
            allTools[prefixedName] = toolInfo
        }
    }

    logger.FromContext(ctx).Info("Retrieved tools from all servers",
        "total_tools", len(allTools),
        "servers", len(m.clients),
    )

    return allTools
}
```

## MCP Self-Hosting Architecture

### 1. Self-Hosting Pattern

The MCP self-hosting pattern allows Q-MAW to act as both an MCP server (exposing its own resources) and an MCP client (connecting to itself to use those resources).

```go
// cmd/mcp-self-host/main.go - Self-Hosting Implementation
func main() {
    if len(os.Args) < 2 {
        fmt.Println("Usage: go run mcp-self-host/main.go [server|demo]")
        fmt.Println("  server - Run as MCP server (exposes Q-MAW resources)")
        fmt.Println("  demo   - Run MCP self-connection demo (connects to server)")
        os.Exit(1)
    }

    switch os.Args[1] {
    case "server":
        createMCPServer()
    case "demo":
        mcpSelfConnection()
    default:
        fmt.Printf("Unknown command: %s\n", os.Args[1])
        fmt.Println("Use 'server' or 'demo'")
        os.Exit(1)
    }
}

// Create the MCP Server (runs in background)
func createMCPServer() {
    ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
    defer cancel()

    logger.FromContext(ctx).Info("Starting Q-MAW MCP Self-Host Server")

    // Load configuration
    cfg := config.Load()

    // Initialize Genkit for the server
    g := genkit.Init(ctx,
        genkit.WithPlugins(&googlegenai.GoogleAI{}),
        genkit.WithPromptDir(cfg.Genkit.PromptDir),
    )

    // Define tools that will be auto-exposed via MCP
    genkit.DefineTool(g, "q-maw-brainstorm", "Generate creative ideas about a topic",
        func(ctx *ai.ToolContext, input struct {
            Topic string `json:"topic" description:"The topic to brainstorm about"`
        }) (map[string]interface{}, error) {
            logger.FromContext(ctx.Context).Debug("Executing brainstorm tool",
                "topic", input.Topic,
            )

            ideas := fmt.Sprintf(`Creative Ideas for "%s":

1. Interactive Experience: Create an immersive, hands-on workshop
2. Digital Innovation: Develop a mobile app or web platform
3. Community Building: Start a local meetup or online community
4. Educational Content: Design a course or tutorial series
5. Collaborative Project: Partner with others for cross-pollination

These ideas can be customized for "%s".`, input.Topic, input.Topic)

            logger.FromContext(ctx.Context).Info("Brainstorm completed",
                "topic", input.Topic,
                "ideas_length", len(ideas),
            )

            return map[string]interface{}{
                "topic": input.Topic,
                "ideas": ideas,
            }, nil
        })

    // Define resources that will be auto-exposed via MCP
    genkit.DefineResource(g, "q-maw-knowledge", &ai.ResourceOptions{
        URI: "knowledge://q-maw-docs",
    }, func(ctx context.Context, input *ai.ResourceInput) (*ai.ResourceOutput, error) {
        knowledge := `# Q-MAW Knowledge Base

## What is Q-MAW?
Q-MAW is an AI-powered menu management system for the hospitality industry.

## Key Features:
- Multi-modal AI generation (text, images, audio)
- Tool calling and function execution
- RAG (Retrieval Augmented Generation) support
- MCP integration for external tools
- Hospitality-focused business logic

## Use Cases:
- Menu item generation and optimization
- Customer service automation
- Kitchen workflow optimization
- Revenue management assistance
- Staff training and support`

        logger.FromContext(ctx).Debug("Q-MAW knowledge resource accessed")

        return &ai.ResourceOutput{
            Content: []*ai.Part{ai.NewTextPart(knowledge)},
        }, nil
    })

    // Define prompts as resources
    err := definePromptsAsResources(ctx, g, cfg.Genkit.PromptDir)
    if err != nil {
        logger.FromContext(ctx).Error("Failed to define prompt resources",
            "error", err,
        )
    }

    // Create MCP server (automatically exposes all defined tools and resources)
    server := mcp.NewMCPServer(g, mcp.MCPServerOptions{
        Name:    "q-maw-self-host",
        Version: "1.0.0",
    })

    logger.FromContext(ctx).Info("Q-MAW MCP Self-Host Server configured",
        "registered_tools", len(server.ListRegisteredTools()),
        "registered_resources", len(server.ListRegisteredResources()),
    )

    // Start the server
    if err := server.ServeStdio(); err != nil && err != context.Canceled {
        logger.FromContext(ctx).Error("MCP server failed", "error", err)
        os.Exit(1)
    }
}

func definePromptsAsResources(ctx context.Context, g *genkit.Genkit, promptDir string) error {
    return filepath.Walk(promptDir, func(path string, info os.FileInfo, err error) error {
        if err != nil {
            logger.FromContext(ctx).Error("Error walking prompts directory",
                "error", err,
                "path", path,
            )
            return nil // Continue walking
        }

        if !info.IsDir() && strings.HasSuffix(path, ".prompt") {
            relPath, err := filepath.Rel(promptDir, path)
            if err != nil {
                logger.FromContext(ctx).Error("Error getting relative path for prompt",
                    "path", path,
                    "error", err,
                )
                return nil
            }
            
            promptName := strings.TrimSuffix(relPath, ".prompt")
            resourceURI := fmt.Sprintf("prompt://%s", promptName)

            content, err := os.ReadFile(path)
            if err != nil {
                logger.FromContext(ctx).Error("Error reading prompt file",
                    "path", path,
                    "error", err,
                )
                return nil
            }

            genkit.DefineResource(g, promptName, &ai.ResourceOptions{
                URI: resourceURI,
            }, func(ctx context.Context, input *ai.ResourceInput) (*ai.ResourceOutput, error) {
                logger.FromContext(ctx).Debug("Prompt resource accessed",
                    "prompt_name", promptName,
                )

                return &ai.ResourceOutput{
                    Content: []*ai.Part{ai.NewTextPart(string(content))},
                }, nil
            })

            logger.FromContext(ctx).Info("Prompt resource defined",
                "name", promptName,
                "uri", resourceURI,
                "content_length", len(content),
            )
        }
        return nil
    })
}
```

### 2. Self-Connection Demo

```go
// Create the MCP Client that connects to our server
func mcpSelfConnection() {
    ctx := context.Background()

    logger.FromContext(ctx).Info("Q-MAW MCP Self-Host Demo: Connect to own MCP server")

    // Load configuration
    cfg := config.Load()

    // Initialize Genkit with Google AI for the client
    g := genkit.Init(ctx,
        genkit.WithPlugins(&googlegenai.GoogleAI{}),
        genkit.WithDefaultModel("googleai/gemini-2.0-flash"),
    )

    // Create MCP Host that connects to our Q-MAW server
    host, err := mcp.NewMCPHost(g, mcp.MCPHostOptions{
        Name: "q-maw-self-host-client",
        MCPServers: []mcp.MCPServerConfig{
            {
                Name: "q-maw-server",
                Config: mcp.MCPClientOptions{
                    Name:    "q-maw-self-host",
                    Version: "1.0.0",
                    Stdio: &mcp.StdioConfig{
                        Command: "go",
                        Args:    []string{"run", "mcp-self-host/main.go", "server"},
                    },
                },
            },
        },
    })
    
    if err != nil {
        logger.FromContext(ctx).Error("Failed to create MCP host",
            "error", err,
        )
        return
    }

    // Get resources from our Q-MAW server
    logger.FromContext(ctx).Info("Getting resources from Q-MAW MCP server")
    resources, err := host.GetActiveResources(ctx)
    if err != nil {
        logger.FromContext(ctx).Error("Failed to get resources",
            "error", err,
        )
        return
    }
    
    logger.FromContext(ctx).Info("Retrieved resources from server",
        "resources_count", len(resources),
    )
    
    for _, r := range resources {
        logger.FromContext(ctx).Info("Resource discovered",
            "name", r.Name(),
            "uri", r.URI(),
        )
    }

    // Get tools from our Q-MAW server
    logger.FromContext(ctx).Info("Getting tools from Q-MAW MCP server")
    tools, err := host.GetActiveTools(ctx, g)
    if err != nil {
        logger.FromContext(ctx).Error("Failed to get tools",
            "error", err,
        )
        return
    }
    
    logger.FromContext(ctx).Info("Retrieved tools from server",
        "tools_count", len(tools),
    )
    
    for _, t := range tools {
        logger.FromContext(ctx).Info("Tool discovered",
            "name", t.Name(),
        )
    }

    // Convert tools to refs
    var toolRefs []ai.ToolRef
    for _, tool := range tools {
        toolRefs = append(toolRefs, tool)
    }

    // Demo: Use resource in generation
    runResourceDemo(ctx, g, resources)
    
    // Demo: Use tool in generation
    runToolDemo(ctx, g, toolRefs)

    logger.FromContext(ctx).Info("MCP self-connection demo completed")
}

func runResourceDemo(ctx context.Context, g *genkit.Genkit, resources []ai.Resource) {
    logger.FromContext(ctx).Info("Resource demo: Use Q-MAW knowledge resource")

    selectedURI := "knowledge://q-maw-docs"
    
    resp, err := genkit.Generate(ctx, g,
        ai.WithMessages(ai.NewUserMessage(
            ai.NewTextPart("Based on this Q-MAW knowledge:"),
            ai.NewResourcePart(selectedURI),
            ai.NewTextPart("What is Q-MAW and what are its key features?"),
        )),
        ai.WithResources(resources...),
    )
    
    if err != nil {
        logger.FromContext(ctx).Error("Resource demo generation failed",
            "error", err,
        )
        return
    }

    logger.FromContext(ctx).Info("Resource demo completed",
        "latency_ms", resp.LatencyMs,
        "response_length", len(resp.Text()),
    )
}

func runToolDemo(ctx context.Context, g *genkit.Genkit, toolRefs []ai.ToolRef) {
    logger.FromContext(ctx).Info("Tool demo: Use Q-MAW brainstorm tool")

    resp, err := genkit.Generate(ctx, g,
        ai.WithMessages(ai.NewUserMessage(
            ai.NewTextPart("Use the brainstorm tool to generate ideas for 'AI-powered restaurant management'"),
        )),
        ai.WithTools(toolRefs...),
        ai.WithToolChoice(ai.ToolChoiceAuto),
    )
    
    if err != nil {
        logger.FromContext(ctx).Error("Tool demo generation failed",
            "error", err,
        )
        return
    }

    // Check which tools were called
    toolsCalled := []string{}
    for _, msg := range resp.History() {
        if msg.Role == ai.RoleTool {
            for _, part := range msg.Content {
                if part.IsToolResponse() && part.ToolResponse != nil {
                    toolsCalled = append(toolsCalled, part.ToolResponse.Name)
                }
            }
        }
    }

    logger.FromContext(ctx).Info("Tool demo completed",
        "latency_ms", resp.LatencyMs,
        "tools_called", toolsCalled,
        "response_length", len(resp.Text()),
    )
}
```

## MCP Transport Layers

### 1. Stdio Transport

```go
// Stdio transport implementation for MCP communication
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
    
    // Setup pipes
    st.stdin, err = st.cmd.StdinPipe()
    if err != nil {
        logger.FromContext(ctx).Error("Failed to create stdin pipe",
            "error", err,
        )
        return fmt.Errorf("failed to create stdin pipe: %w", err)
    }

    st.stdout, err = st.cmd.StdoutPipe()
    if err != nil {
        logger.FromContext(ctx).Error("Failed to create stdout pipe",
            "error", err,
        )
        return fmt.Errorf("failed to create stdout pipe: %w", err)
    }

    st.stderr, err = st.cmd.StderrPipe()
    if err != nil {
        logger.FromContext(ctx).Error("Failed to create stderr pipe",
            "error", err,
        )
        return fmt.Errorf("failed to create stderr pipe: %w", err)
    }

    // Start the process
    if err := st.cmd.Start(); err != nil {
        logger.FromContext(ctx).Error("Failed to start MCP process",
            "error", err,
            "command", st.cmd.Path,
        )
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
            logger.FromContext(ctx).Debug("MCP process stderr",
                "message", line,
            )
        }
    }
}
```

### 2. TCP Transport (Future Enhancement)

```go
// TCP transport for MCP communication (future implementation)
type TCPTransport struct {
    address string
    port    int
    conn    net.Conn
    logger  *logger.Logger
}

func NewTCPTransport(address string, port int) *TCPTransport {
    return &TCPTransport{
        address: address,
        port:    port,
    }
}

func (tt *TCPTransport) Connect(ctx context.Context) error {
    addr := fmt.Sprintf("%s:%d", tt.address, tt.port)
    
    logger.FromContext(ctx).Info("Connecting to MCP server via TCP",
        "address", addr,
    )

    var err error
    tt.conn, err = net.DialTimeout("tcp", addr, 30*time.Second)
    if err != nil {
        logger.FromContext(ctx).Error("Failed to connect to MCP server",
            "address", addr,
            "error", err,
        )
        return fmt.Errorf("failed to connect: %w", err)
    }

    logger.FromContext(ctx).Info("TCP connection established",
        "local_addr", tt.conn.LocalAddr(),
        "remote_addr", tt.conn.RemoteAddr(),
    )

    return nil
}
```

This comprehensive MCP architecture documentation provides detailed insights into all aspects of MCP integration in Q-MAW, from basic server/client patterns to advanced self-hosting architectures, all with proper logging and error handling.
