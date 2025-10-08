package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/firebase/genkit/go/ai"
	"github.com/firebase/genkit/go/core/logger"
	"github.com/firebase/genkit/go/genkit"
	"github.com/firebase/genkit/go/plugins/googlegenai"
	"github.com/firebase/genkit/go/plugins/mcp"

	"q-maw/internal/config"
)

// MCP self-hosting example: Q-MAW serves its prompts through MCP
// 1. Start a Go MCP server that exposes Genkit prompts as resources
// 2. Connect to that server as an MCP client
// 3. Use the prompts from the server for AI generation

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

	// Initialize models
	_ = googlegenai.GoogleAIModel(g, cfg.AI.ModelName)
	_ = googlegenai.GoogleAIEmbedder(g, cfg.AI.EmbedderName)

	// Define prompts as MCP resources (auto-exposed via MCP)
	definePromptResources(g, cfg)

	// Define tools that work with prompts
	definePromptTools(g, cfg)

	// Create MCP server (automatically exposes all defined tools and resources)
	server := mcp.NewMCPServer(g, mcp.MCPServerOptions{
		Name:    "q-maw-self-host",
		Version: "1.0.0",
	})

	logger.FromContext(ctx).Info("Q-MAW MCP Self-Host Server configured successfully")
	logger.FromContext(ctx).Info("Starting MCP server on stdio")
	logger.FromContext(ctx).Info("Registered tools", "count", len(server.ListRegisteredTools()))
	logger.FromContext(ctx).Info("Registered resources", "count", len(server.ListRegisteredResources()))

	// Start the server
	if err := server.ServeStdio(); err != nil && err != context.Canceled {
		logger.FromContext(ctx).Error("MCP server failed", "error", err)
		os.Exit(1)
	}
}

// definePromptResources exposes all .prompt files as MCP resources
func definePromptResources(g *genkit.Genkit, cfg *config.Config) {
	err := filepath.Walk(cfg.Genkit.PromptDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil // Continue walking
		}

		if !info.IsDir() && strings.HasSuffix(path, ".prompt") {
			relPath, err := filepath.Rel(cfg.Genkit.PromptDir, path)
			if err != nil {
				return nil
			}

			promptName := strings.TrimSuffix(relPath, ".prompt")
			resourceURI := fmt.Sprintf("prompt://%s", promptName)

			// Define each prompt as an MCP resource
			genkit.DefineResource(g, fmt.Sprintf("prompt-%s", promptName), &ai.ResourceOptions{
				URI: resourceURI,
			}, func(ctx context.Context, input *ai.ResourceInput) (*ai.ResourceOutput, error) {
				// Read the prompt file
				content, err := os.ReadFile(path)
				if err != nil {
					return nil, fmt.Errorf("failed to read prompt %s: %w", promptName, err)
				}

				// Parse prompt metadata
				metadata := parsePromptMetadata(string(content))

				promptInfo := fmt.Sprintf(`# Prompt: %s

## Description
%s

## Arguments
%s

## Template Content
%s`, promptName, metadata.Description, formatArguments(metadata.Arguments), string(content))

				return &ai.ResourceOutput{
					Content: []*ai.Part{ai.NewTextPart(promptInfo)},
				}, nil
			})

			logger.FromContext(context.Background()).Info("Defined prompt resource", "name", promptName, "uri", resourceURI)
		}
		return nil
	})

	if err != nil {
		logger.FromContext(context.Background()).Error("Failed to scan prompts directory", "error", err)
	}
}

// definePromptTools creates tools for prompt execution
func definePromptTools(g *genkit.Genkit, cfg *config.Config) {
	// Tool to execute any prompt by name
	genkit.DefineTool(g, "execute-prompt", "Execute a Genkit prompt with arguments",
		func(ctx *ai.ToolContext, input struct {
			Name      string            `json:"name" description:"Name of the prompt to execute"`
			Arguments map[string]string `json:"arguments,omitempty" description:"Arguments for the prompt"`
		}) (map[string]interface{}, error) {
			// Add timeout context
			ctxBg := context.Background()
			ctxTimeout, cancel := context.WithTimeout(ctxBg, time.Minute*5)
			defer cancel()

			// Look up the prompt in Genkit
			prompt := genkit.LookupPrompt(g, input.Name)
			if prompt == nil {
				return nil, fmt.Errorf("prompt not found: %s", input.Name)
			}

			// Convert string arguments to interface{} map for Genkit
			args := make(map[string]interface{})
			for k, v := range input.Arguments {
				args[k] = v
			}

			// Execute the prompt
			resp, err := prompt.Execute(ctxTimeout, ai.WithInput(args))
			if err != nil {
				if ctxTimeout.Err() == context.DeadlineExceeded {
					return map[string]interface{}{
						"name":   input.Name,
						"result": "Prompt execution timed out. Please try again later.",
						"error":  "timeout",
					}, nil
				}
				return nil, fmt.Errorf("failed to execute prompt: %w", err)
			}

			return map[string]interface{}{
				"name":      input.Name,
				"result":    resp.Text(),
				"arguments": input.Arguments,
			}, nil
		})

	// Tool for prompt discovery
	genkit.DefineTool(g, "list-prompts", "List all available Genkit prompts",
		func(ctx *ai.ToolContext, input struct{}) (map[string]interface{}, error) {
			var prompts []map[string]interface{}

			err := filepath.Walk(cfg.Genkit.PromptDir, func(path string, info os.FileInfo, err error) error {
				if err != nil {
					return nil
				}

				if !info.IsDir() && strings.HasSuffix(path, ".prompt") {
					relPath, err := filepath.Rel(cfg.Genkit.PromptDir, path)
					if err != nil {
						return nil
					}

					promptName := strings.TrimSuffix(relPath, ".prompt")
					content, err := os.ReadFile(path)
					if err != nil {
						return nil
					}

					metadata := parsePromptMetadata(string(content))

					prompts = append(prompts, map[string]interface{}{
						"name":        promptName,
						"description": metadata.Description,
						"arguments":   metadata.Arguments,
						"uri":         fmt.Sprintf("prompt://%s", promptName),
					})
				}
				return nil
			})

			if err != nil {
				return nil, fmt.Errorf("failed to scan prompts: %w", err)
			}

			return map[string]interface{}{
				"prompts": prompts,
				"count":   len(prompts),
			}, nil
		})
}

// PromptMetadata holds parsed prompt information
type PromptMetadata struct {
	Description string
	Arguments   []map[string]interface{}
}

// parsePromptMetadata extracts metadata from prompt content
func parsePromptMetadata(content string) PromptMetadata {
	lines := strings.Split(content, "\n")

	metadata := PromptMetadata{
		Description: "Genkit prompt template",
		Arguments:   []map[string]interface{}{},
	}

	inInputSection := false
	inSchemaSection := false

	for _, line := range lines {
		line = strings.TrimSpace(line)

		if line == "input:" {
			inInputSection = true
			continue
		}
		if inInputSection && line == "schema:" {
			inSchemaSection = true
			continue
		}
		if inInputSection && inSchemaSection && strings.Contains(line, ":") && !strings.HasPrefix(line, "default:") {
			parts := strings.SplitN(line, ":", 2)
			if len(parts) == 2 {
				fieldName := strings.TrimSpace(parts[0])
				fieldType := strings.TrimSpace(parts[1])
				if fieldName != "" {
					metadata.Arguments = append(metadata.Arguments, map[string]interface{}{
						"name":        fieldName,
						"type":        fieldType,
						"description": fmt.Sprintf("Prompt parameter: %s", fieldName),
						"required":    true,
					})
				}
			}
		}
		if line == "---" && inInputSection {
			break
		}
	}

	return metadata
}

// formatArguments formats argument list for display
func formatArguments(args []map[string]interface{}) string {
	if len(args) == 0 {
		return "None"
	}

	var formatted []string
	for _, arg := range args {
		if name, ok := arg["name"].(string); ok {
			if argType, ok := arg["type"].(string); ok {
				formatted = append(formatted, fmt.Sprintf("- %s (%s)", name, argType))
			} else {
				formatted = append(formatted, fmt.Sprintf("- %s", name))
			}
		}
	}

	return strings.Join(formatted, "\n")
}

// Create the MCP Client that connects to our server
func mcpSelfConnection() {
	ctx := context.Background()

	logger.FromContext(ctx).Info("")
	logger.FromContext(ctx).Info("Q-MAW MCP Self-Host Demo: Use your own MCP server from your own client")
	logger.FromContext(ctx).Info("This demo will: connect to a local MCP server, use prompt resources, and call prompt tools")
	logger.FromContext(ctx).Info("Connecting to local MCP server (the sample will spawn it for you)")

	// Load configuration
	cfg := config.Load()

	// Initialize Genkit with Google AI for the client
	g := genkit.Init(ctx,
		genkit.WithPlugins(&googlegenai.GoogleAI{}),
		genkit.WithDefaultModel(cfg.AI.ModelName),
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
						Args:    []string{"run", "./cmd/mcp-self-host", "server"},
					},
				},
			},
		},
	})
	if err != nil {
		logger.FromContext(ctx).Error("Failed to create MCP host", "error", err)
		return
	}

	// Get resources from our Q-MAW server
	logger.FromContext(ctx).Info("Getting prompt resources from Q-MAW MCP server")
	resources, err := host.GetActiveResources(ctx)
	if err != nil {
		logger.FromContext(ctx).Error("Failed to get resources", "error", err)
		return
	}
	logger.FromContext(ctx).Info("Retrieved prompt resources from server", "count", len(resources))
	for _, r := range resources {
		logger.FromContext(ctx).Info("Prompt resource discovered", "name", r.Name())
	}
	logger.FromContext(ctx).Info("")

	// Get tools from our Q-MAW server
	logger.FromContext(ctx).Info("Getting prompt tools from Q-MAW MCP server")
	tools, err := host.GetActiveTools(ctx, g)
	if err != nil {
		logger.FromContext(ctx).Error("Failed to get tools", "error", err)
		return
	}
	logger.FromContext(ctx).Info("Retrieved prompt tools from server", "count", len(tools))
	for _, t := range tools {
		logger.FromContext(ctx).Info("Prompt tool discovered", "name", t.Name())
	}
	logger.FromContext(ctx).Info("")

	// Convert tools to refs
	var toolRefs []ai.ToolRef
	for _, tool := range tools {
		toolRefs = append(toolRefs, tool)
	}

	// Guided demos
	runPromptResourceDemo(ctx, g, resources)
	logger.FromContext(ctx).Info("")
	runPromptToolDemo(ctx, g, toolRefs)
	logger.FromContext(ctx).Info("")

	logger.FromContext(ctx).Info("Q-MAW MCP self-hosting demos finished")
}

// runPromptResourceDemo demonstrates referencing a prompt resource from the MCP server
func runPromptResourceDemo(ctx context.Context, g *genkit.Genkit, resources []ai.Resource) {
	logger.FromContext(ctx).Info("")
	logger.FromContext(ctx).Info("Prompt Resource Demo: Use a prompt resource from our own MCP server")
	logger.FromContext(ctx).Info("We will reference URI 'prompt://vanilla' and pass detached resources via WithResources")

	// Select and log target resource
	selectedURI := "prompt://vanilla"
	matchedName := ""
	matched := false
	for _, r := range resources {
		if r.Matches(selectedURI) {
			matched = true
			matchedName = r.Name()
			break
		}
	}
	logger.FromContext(ctx).Info("prompt_resource_demo: selected_resource", "uri", selectedURI, "matched", matched, "resource", matchedName)

	// Call generate using prompt resource
	resp, err := genkit.Generate(ctx, g,
		ai.WithMessages(ai.NewUserMessage(
			ai.NewTextPart("Based on this prompt template:"),
			ai.NewResourcePart(selectedURI),
			ai.NewTextPart("What kind of assistant is this and what can it help with?"),
		)),
		ai.WithResources(resources...),
	)
	if err != nil {
		logger.FromContext(ctx).Error("prompt_resource_demo: generation failed", "error", err)
		return
	}

	// Diagnostics and preview
	preview := resp.Text()
	if len(preview) > 200 {
		preview = preview[:200] + "..."
	}
	logger.FromContext(ctx).Info("prompt_resource_demo: completed", "latency_ms", resp.LatencyMs, "output_chars", len(resp.Text()))
	logger.FromContext(ctx).Info("prompt_resource_demo: response_preview", "text", preview)
}

// runPromptToolDemo demonstrates calling prompt tools from the MCP server
func runPromptToolDemo(ctx context.Context, g *genkit.Genkit, toolRefs []ai.ToolRef) {
	logger.FromContext(ctx).Info("")
	logger.FromContext(ctx).Info("Prompt Tool Demo: Use prompt tools from our own MCP server")
	logger.FromContext(ctx).Info("We will enable prompt tools and let the model call them")

	// List tools we are enabling
	toolNames := []string{}
	for _, t := range toolRefs {
		toolNames = append(toolNames, t.Name())
	}
	logger.FromContext(ctx).Info("prompt_tool_demo: starting", "tool_choice", string(ai.ToolChoiceAuto), "tool_count", len(toolRefs), "tools", toolNames)

	// Call generate with prompt tools enabled
	resp, err := genkit.Generate(ctx, g,
		ai.WithMessages(ai.NewUserMessage(
			ai.NewTextPart("Use the list-prompts tool to show me all available prompts, then execute the 'vanilla' prompt with the question 'What are your capabilities?'"),
		)),
		ai.WithTools(toolRefs...),
		ai.WithToolChoice(ai.ToolChoiceAuto),
	)
	if err != nil {
		logger.FromContext(ctx).Error("prompt_tool_demo: generation failed", "error", err)
		return
	}

	// Which tools executed?
	calledTools := []string{}
	for _, msg := range resp.History() {
		if msg.Role != ai.RoleTool {
			continue
		}
		for _, p := range msg.Content {
			if p.IsToolResponse() && p.ToolResponse != nil {
				calledTools = append(calledTools, p.ToolResponse.Name)
			}
		}
	}
	preview := resp.Text()
	if len(preview) > 200 {
		preview = preview[:200] + "..."
	}
	logger.FromContext(ctx).Info("prompt_tool_demo: executed_tools", "tools_called", calledTools, "count", len(calledTools))
	logger.FromContext(ctx).Info("prompt_tool_demo: completed", "latency_ms", resp.LatencyMs, "output_chars", len(resp.Text()))
	logger.FromContext(ctx).Info("prompt_tool_demo: response_preview", "text", preview)
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: go run ./cmd/mcp-self-host [server|demo]")
		fmt.Println("  server - Run as MCP server (exposes Q-MAW prompt resources)")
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
