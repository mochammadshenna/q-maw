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

// MCPManager manages multiple MCP server connections using the official Genkit MCP host
type MCPManager struct {
	host    *mcp.MCPHost
	clients map[string]*MCPClientImpl
	config  *MCPConfig
	mutex   sync.RWMutex
}

// ToolInfo represents information about a tool from an MCP server
type ToolInfo struct {
	Name     string
	Server   string
	Tool     ai.Tool
	Priority int
	LastUsed time.Time
}

func NewMCPManager(configPath string) (*MCPManager, error) {
	config, err := loadConfig(configPath)
	if err != nil {
		return nil, err
	}

	manager := &MCPManager{
		clients: make(map[string]*MCPClientImpl),
		config:  config,
	}

	return manager, nil
}

func (m *MCPManager) Start(ctx context.Context, g *genkit.Genkit) error {
	// Convert our config to Genkit MCP manager options
	var serverConfigs []mcp.MCPServerConfig

	for _, serverConfig := range m.config.Servers {
		if !serverConfig.Enabled {
			continue
		}

		var clientOptions mcp.MCPClientOptions

		switch serverConfig.Type {
		case "stdio":
			// Convert environment variables to slice
			var envVars []string
			for key, value := range serverConfig.Env {
				envVars = append(envVars, fmt.Sprintf("%s=%s", key, value))
			}

			clientOptions = mcp.MCPClientOptions{
				Name:    serverConfig.Name,
				Version: "1.0.0",
				Stdio: &mcp.StdioConfig{
					Command: serverConfig.Command,
					Args:    serverConfig.Args,
					Env:     envVars,
				},
			}
		case "sse":
			clientOptions = mcp.MCPClientOptions{
				Name:    serverConfig.Name,
				Version: "1.0.0",
				SSE: &mcp.SSEConfig{
					BaseURL: serverConfig.URL,
				},
			}
		default:
			logger.FromContext(ctx).Warn("Skipping server %s: unsupported transport type %s", "name", serverConfig.Name, "type", serverConfig.Type)
			continue
		}

		serverConfigs = append(serverConfigs, mcp.MCPServerConfig{
			Name:   serverConfig.Name,
			Config: clientOptions,
		})
	}

	// Create the Genkit MCP host using the official API
	hostOptions := mcp.MCPHostOptions{
		Name:       "q-maw-mcp-host",
		MCPServers: serverConfigs,
	}

	host, err := mcp.NewMCPHost(g, hostOptions)
	if err != nil {
		return fmt.Errorf("failed to create MCP host: %v", err)
	}

	m.host = host

	logger.FromContext(ctx).Info("MCP Manager started with %d servers", "count", len(serverConfigs))
	return nil
}

func (m *MCPManager) GetTools(ctx context.Context, g *genkit.Genkit) ([]ai.Tool, error) {
	if m.host == nil {
		return nil, fmt.Errorf("manager not started")
	}

	return m.host.GetActiveTools(ctx, g)
}

func (m *MCPManager) GetTool(ctx context.Context, g *genkit.Genkit, toolName string) (ai.Tool, error) {
	if m.host == nil {
		return nil, fmt.Errorf("manager not started")
	}

	// Get all tools and find the one with the matching name
	tools, err := m.host.GetActiveTools(ctx, g)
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

func (m *MCPManager) GetPrompts(ctx context.Context, g *genkit.Genkit) ([]ai.Prompt, error) {
	if m.host == nil {
		return nil, fmt.Errorf("manager not started")
	}

	// The Genkit MCP host doesn't provide a direct GetActivePrompts method
	// This would need to be implemented differently or use individual clients
	return []ai.Prompt{}, nil
}

func (m *MCPManager) GetPrompt(ctx context.Context, g *genkit.Genkit, serverName, promptName string, args map[string]interface{}) (ai.Prompt, error) {
	if m.host == nil {
		return nil, fmt.Errorf("manager not started")
	}

	// The Genkit MCP host doesn't provide a direct GetPrompt method
	// This would need to be implemented differently or use individual clients
	return nil, fmt.Errorf("prompt retrieval not implemented")
}

func (m *MCPManager) ConnectServer(ctx context.Context, g *genkit.Genkit, serverName string, config ServerConfig) error {
	if m.host == nil {
		return fmt.Errorf("manager not started")
	}

	var clientOptions mcp.MCPClientOptions

	switch config.Type {
	case "stdio":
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

	return m.host.Connect(ctx, g, serverName, clientOptions)
}

func (m *MCPManager) DisconnectServer(ctx context.Context, serverName string) error {
	if m.host == nil {
		return fmt.Errorf("manager not started")
	}

	return m.host.Disconnect(ctx, serverName)
}

func (m *MCPManager) ListAvailableTools(ctx context.Context, g *genkit.Genkit) map[string]*ToolInfo {
	m.mutex.RLock()
	defer m.mutex.RUnlock()

	tools, err := m.GetTools(ctx, g)
	if err != nil {
		logger.FromContext(ctx).Error("Failed to get tools:", "error", err.Error())
		return make(map[string]*ToolInfo)
	}

	result := make(map[string]*ToolInfo)
	for _, tool := range tools {
		toolInfo := &ToolInfo{
			Name:     tool.Name(),
			Tool:     tool,
			Priority: 1, // Default priority
			LastUsed: time.Now(),
		}
		result[tool.Name()] = toolInfo
	}

	return result
}

func (m *MCPManager) GetToolsByServer(ctx context.Context, g *genkit.Genkit, serverName string) map[string]*ToolInfo {
	// Note: The Genkit MCP host doesn't provide a direct way to get tools by server
	// This would require additional implementation or using individual clients
	tools := m.ListAvailableTools(ctx, g)

	result := make(map[string]*ToolInfo)
	for name, toolInfo := range tools {
		// For now, we can't easily determine which server a tool came from
		// This would need to be tracked separately or use individual clients
		if name != "" { // Placeholder condition
			result[name] = toolInfo
		}
	}

	return result
}

func (m *MCPManager) GetServerStatus(ctx context.Context, serverName string) (*ServerStatus, error) {
	// The Genkit MCP host doesn't provide direct server status
	// This would need to be implemented by checking if tools are available
	return &ServerStatus{
		Name:      serverName,
		Status:    "healthy", // Placeholder
		LastCheck: time.Now(),
		Error:     "",
	}, nil
}

func (m *MCPManager) Stop(ctx context.Context) error {
	if m.host != nil {
		// The Genkit MCP host doesn't have a direct Stop method
		// We would need to disconnect all servers individually
		for _, serverConfig := range m.config.Servers {
			if serverConfig.Enabled {
				m.host.Disconnect(ctx, serverConfig.Name)
			}
		}
		m.host = nil
	}

	return nil
}

type ServerStatus struct {
	Name      string
	Status    string
	LastCheck time.Time
	Error     string
}
