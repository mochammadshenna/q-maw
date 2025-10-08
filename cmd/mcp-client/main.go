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
	// Set up signal handling
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	c := make(chan os.Signal, 1)
	signal.Notify(c, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-c
		logger.FromContext(ctx).Info("Shutting down MCP client...")
		cancel()
	}()

	// Initialize Genkit
	g := genkit.Init(ctx,
		genkit.WithPlugins(&googlegenai.GoogleAI{}),
		genkit.WithDefaultModel("googleai/gemini-2.5-flash"),
	)

	// Example 1: Single MCP server connection
	singleServerExample(ctx, g)

	// Example 2: Multiple server management
	multipleServerExample(ctx, g)

	logger.FromContext(ctx).Info("MCP client examples completed")
}

func singleServerExample(ctx context.Context, g *genkit.Genkit) {
	logger.FromContext(ctx).Info("Starting single server example")

	// Create MCP host with single server (following the working pattern)
	host, err := mcp.NewMCPHost(g, mcp.MCPHostOptions{
		Name: "q-maw-single-server",
		MCPServers: []mcp.MCPServerConfig{
			{
				Name: "time-server",
				Config: mcp.MCPClientOptions{
					Name:    "time-server",
					Version: "1.0.0",
					Stdio: &mcp.StdioConfig{
						Command: "uvx",
						Args:    []string{"mcp-server-time", "--local-timezone=America/New_York"},
					},
				},
			},
		},
	})
	if err != nil {
		logger.FromContext(ctx).Error("Failed to create MCP host", "error", err)
		return
	}
	defer host.Disconnect(ctx, "time-server")

	// Get tools from the server
	tools, err := host.GetActiveTools(ctx, g)
	if err != nil {
		logger.FromContext(ctx).Error("Failed to get tools from MCP server", "error", err)
		return
	}

	logger.FromContext(ctx).Info("Connected to MCP server", "tools", getToolNames(tools))

	// Convert to ToolRef
	var toolRefs []ai.ToolRef
	for _, tool := range tools {
		toolRefs = append(toolRefs, tool)
	}

	// Use tools with AI
	logger.FromContext(ctx).Info("Starting demo: Get current time")

	response, err := genkit.Generate(ctx, g,
		ai.WithModelName("googleai/gemini-2.5-flash"),
		ai.WithPrompt("What time is it in New York? Use the available tools to get the current time."),
		ai.WithTools(toolRefs...),
		ai.WithToolChoice(ai.ToolChoiceAuto),
	)

	if err != nil {
		logger.FromContext(ctx).Error("Generation failed", "error", err)
	} else {
		logger.FromContext(ctx).Info("Generation completed", "result", response.Text())
	}
}

func multipleServerExample(ctx context.Context, g *genkit.Genkit) {
	logger.FromContext(ctx).Info("Starting multiple server example")

	// Create MCP host to manage multiple servers
	host, err := mcp.NewMCPHost(g, mcp.MCPHostOptions{
		Name: "q-maw-multi-server",
		MCPServers: []mcp.MCPServerConfig{
			{
				Name: "time-server",
				Config: mcp.MCPClientOptions{
					Name:    "time-server",
					Version: "1.0.0",
					Stdio: &mcp.StdioConfig{
						Command: "uvx",
						Args:    []string{"mcp-server-time", "--local-timezone=America/New_York"},
					},
				},
			},
			// Add more servers here as needed
			// {
			// 	Name: "another-server",
			// 	Config: mcp.MCPClientOptions{
			// 		Name: "another-server",
			// 		Stdio: &mcp.StdioConfig{
			// 			Command: "python",
			// 			Args:    []string{"another_server.py"},
			// 		},
			// 	},
			// },
		},
	})
	if err != nil {
		logger.FromContext(ctx).Error("Failed to create MCP host", "error", err)
		return
	}

	// Get tools and resources from all MCP servers
	tools, err := host.GetActiveTools(ctx, g)
	if err != nil {
		logger.FromContext(ctx).Error("Failed to get tools from MCP servers", "error", err)
		return
	}

	logger.FromContext(ctx).Info("Found MCP tools", "count", len(tools))

	var toolRefs []ai.ToolRef
	for _, tool := range tools {
		toolRefs = append(toolRefs, tool)
	}

	// Use tools with AI
	response, err := genkit.Generate(ctx, g,
		ai.WithModelName("googleai/gemini-2.5-flash"),
		ai.WithPrompt("What time is it in New York and Tokyo? Use the available tools to get the current time in both locations."),
		ai.WithTools(toolRefs...),
		ai.WithToolChoice(ai.ToolChoiceAuto),
	)

	if err != nil {
		logger.FromContext(ctx).Error("Generation failed", "error", err)
	} else {
		logger.FromContext(ctx).Info("Generation completed", "response", response.Text())
	}

	// Disconnect from servers
	host.Disconnect(ctx, "time-server")
	logger.FromContext(ctx).Info("Disconnected from MCP server", "server", "time-server")
}

func getToolNames(tools []ai.Tool) []string {
	var names []string
	for _, tool := range tools {
		names = append(names, tool.Name())
	}
	return names
}
