package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"os"

	"github.com/firebase/genkit/go/ai"
	"github.com/firebase/genkit/go/core/logger"
	"github.com/firebase/genkit/go/genkit"
	"github.com/firebase/genkit/go/plugins/mcp"
)

// MCPClientImpl wraps the official Genkit MCP client
type MCPClientImpl struct {
	client *mcp.GenkitMCPClient
	name   string
}

// MCPConfig represents the configuration for MCP servers
type MCPConfig struct {
	Servers []ServerConfig `json:"servers"`
	Global  GlobalConfig   `json:"global"`
}

type ServerConfig struct {
	Name          string            `json:"name"`
	Type          string            `json:"type"`
	Command       string            `json:"command"`
	Args          []string          `json:"args"`
	Env           map[string]string `json:"env"`
	Enabled       bool              `json:"enabled"`
	Timeout       int               `json:"timeout"`
	RetryAttempts int               `json:"retry_attempts"`
	Priority      int               `json:"priority"`
	URL           string            `json:"url,omitempty"`
}

type GlobalConfig struct {
	MaxConcurrentConnections int `json:"max_concurrent_connections"`
	ConnectionPoolSize       int `json:"connection_pool_size"`
	HealthCheckInterval      int `json:"health_check_interval"`
	CircuitBreakerThreshold  int `json:"circuit_breaker_threshold"`
	CircuitBreakerTimeout    int `json:"circuit_breaker_timeout"`
}

func NewMCPClient(configPath string) (*MCPClientImpl, error) {
	_, err := loadConfig(configPath)
	if err != nil {
		return nil, err
	}

	// For now, return a client that will be configured later
	client := &MCPClientImpl{
		name: "q-maw-mcp-client",
	}

	return client, nil
}

func (c *MCPClientImpl) ConnectToServer(ctx context.Context, g *genkit.Genkit, config ServerConfig) error {
	if !config.Enabled {
		return nil
	}

	var clientOptions mcp.MCPClientOptions

	switch config.Type {
	case "stdio":
		// Convert environment variables to slice
		var envVars []string
		for key, value := range config.Env {
			envVars = append(envVars, fmt.Sprintf("%s=%s", key, value))
		}

		clientOptions = mcp.MCPClientOptions{
			Name:    config.Name,
			Version: "1.0.0",
			Stdio: &mcp.StdioConfig{
				Command: config.Command,
				Args:    config.Args,
				Env:     envVars,
			},
		}
	case "sse":
		clientOptions = mcp.MCPClientOptions{
			Name:    config.Name,
			Version: "1.0.0",
			SSE: &mcp.SSEConfig{
				BaseURL: config.URL,
			},
		}
	default:
		return fmt.Errorf("unsupported transport type: %s", config.Type)
	}

	client, err := mcp.NewGenkitMCPClient(clientOptions)
	if err != nil {
		return fmt.Errorf("failed to create MCP client for %s: %v", config.Name, err)
	}

	c.client = client
	c.name = config.Name

	logger.FromContext(ctx).Info("Connected to MCP server:", "name", config.Name)
	return nil
}

func (c *MCPClientImpl) GetTools(ctx context.Context, g *genkit.Genkit) ([]ai.Tool, error) {
	if c.client == nil {
		return nil, fmt.Errorf("client not connected")
	}

	return c.client.GetActiveTools(ctx, g)
}

func (c *MCPClientImpl) GetTool(ctx context.Context, g *genkit.Genkit, toolName string) (ai.Tool, error) {
	if c.client == nil {
		return nil, fmt.Errorf("client not connected")
	}

	// Get all tools and find the one with the matching name
	tools, err := c.client.GetActiveTools(ctx, g)
	if err != nil {
		return nil, err
	}

	for _, tool := range tools {
		if tool.Name() == toolName {
			return tool, nil
		}
	}

	return nil, fmt.Errorf("tool %s not found", toolName)
}

func (c *MCPClientImpl) GetPrompts(ctx context.Context, g *genkit.Genkit) ([]ai.Prompt, error) {
	if c.client == nil {
		return nil, fmt.Errorf("client not connected")
	}

	// Get prompts and convert to ai.Prompt slice
	prompts, err := c.client.GetActivePrompts(ctx)
	if err != nil {
		return nil, err
	}

	// Convert to ai.Prompt slice (this may need adjustment based on actual types)
	var aiPrompts []ai.Prompt
	for _, prompt := range prompts {
		// This conversion depends on the actual prompt types
		// For now, we'll create a simple wrapper
		aiPrompts = append(aiPrompts, &promptWrapper{prompt: prompt})
	}

	return aiPrompts, nil
}

func (c *MCPClientImpl) GetPrompt(ctx context.Context, g *genkit.Genkit, promptName string, args map[string]interface{}) (ai.Prompt, error) {
	if c.client == nil {
		return nil, fmt.Errorf("client not connected")
	}

	// Convert args to map[string]string
	argsStr := make(map[string]string)
	for k, v := range args {
		if str, ok := v.(string); ok {
			argsStr[k] = str
		} else {
			argsStr[k] = fmt.Sprintf("%v", v)
		}
	}

	return c.client.GetPrompt(ctx, g, promptName, argsStr)
}

func (c *MCPClientImpl) Disconnect() error {
	if c.client != nil {
		c.client.Disconnect()
		c.client = nil
	}
	return nil
}

func (c *MCPClientImpl) GetName() string {
	return c.name
}

func loadConfig(configPath string) (*MCPConfig, error) {
	if configPath == "" {
		// Return default config for testing
		return &MCPConfig{
			Servers: []ServerConfig{},
			Global: GlobalConfig{
				MaxConcurrentConnections: 10,
				ConnectionPoolSize:       5,
				HealthCheckInterval:      30,
				CircuitBreakerThreshold:  5,
				CircuitBreakerTimeout:    60,
			},
		}, nil
	}

	data, err := os.ReadFile(configPath)
	if err != nil {
		return nil, err
	}

	var config MCPConfig
	if err := json.Unmarshal(data, &config); err != nil {
		return nil, err
	}

	return &config, nil
}

// promptWrapper wraps MCP prompt to implement ai.Prompt interface
type promptWrapper struct {
	prompt interface{} // This should be the actual MCP prompt type
}

func (pw *promptWrapper) Name() string {
	// Implement based on actual MCP prompt structure
	return "mcp-prompt"
}

func (pw *promptWrapper) Messages() []*ai.Message {
	// Implement based on actual MCP prompt structure
	return []*ai.Message{}
}

func (pw *promptWrapper) Execute(ctx context.Context, opts ...ai.PromptExecuteOption) (*ai.ModelResponse, error) {
	// Implement based on actual MCP prompt structure
	return nil, fmt.Errorf("prompt execution not implemented")
}

func (pw *promptWrapper) Render(ctx context.Context, input any) (*ai.GenerateActionOptions, error) {
	// Implement based on actual MCP prompt structure
	return &ai.GenerateActionOptions{}, nil
}
