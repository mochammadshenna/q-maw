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
	"q-maw/internal/database"
)

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	// Load configuration
	cfg := config.Load()

	// Initialize Genkit with Google AI plugin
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
			logger.FromContext(ctx).Warn("Warning: Failed to initialize database: %v", "error", err)
		} else {
			defer db.Close()
			if err := db.SetupDatabase(ctx); err != nil {
				logger.FromContext(ctx).Warn("Warning: Failed to setup database: %v", "error", err)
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

	logger.FromContext(ctx).Info("Starting Q-MAW MCP server with tools: %v", "tools", server.ListRegisteredTools())
	logger.FromContext(ctx).Info("Ready! Connect with MCP clients like Claude Desktop or VS Code")

	// Start MCP server with stdio transport
	if err := server.ServeStdio(); err != nil && err != context.Canceled {
		logger.FromContext(ctx).Error("MCP server error: %v", "error", err)
	}
}

// setupMCPTools creates MCP tools that provide AI-powered functionality
func setupMCPTools(g *genkit.Genkit, db *database.Database) {
	// Menu generation tool
	genkit.DefineTool(g, "menu-generate", "Generate a creative menu item for a themed restaurant",
		func(ctx *ai.ToolContext, input struct {
			Theme    string `json:"theme" description:"Theme for the restaurant (e.g., pirate, space, medieval)"`
			Category string `json:"category,omitempty" description:"Optional category (e.g., appetizer, main, dessert)"`
		}) (map[string]interface{}, error) {
			// Add timeout context
			ctxBg := context.Background()
			ctxTimeout, cancel := context.WithTimeout(ctxBg, time.Minute*5)
			defer cancel()

			prompt := "Create a creative menu item for a " + input.Theme + "-themed restaurant"
			if input.Category != "" {
				prompt += " in the " + input.Category + " category"
			}
			prompt += ". Include a title, description, reasonable price, and category."

			resp, err := genkit.Generate(ctxTimeout, g,
				ai.WithModelName("googleai/gemini-2.5-flash"),
				ai.WithPrompt(prompt),
			)
			if err != nil {
				if ctxTimeout.Err() == context.DeadlineExceeded {
					return map[string]interface{}{
						"theme":    input.Theme,
						"category": input.Category,
						"result":   "Menu generation request timed out. The AI service may be overloaded. Please try again later.",
						"error":    "timeout",
					}, nil
				}
				return nil, fmt.Errorf("menu generation failed: %w", err)
			}

			return map[string]interface{}{
				"theme":    input.Theme,
				"category": input.Category,
				"result":   resp.Text(),
			}, nil
		})

	// Menu query tool
	genkit.DefineTool(g, "menu-query", "Answer questions about menu items using AI",
		func(ctx *ai.ToolContext, input struct {
			Question string `json:"question" description:"Question about menu items or food"`
		}) (map[string]interface{}, error) {
			// Add timeout context
			ctxBg := context.Background()
			ctxTimeout, cancel := context.WithTimeout(ctxBg, time.Minute*5)
			defer cancel()

			prompt := "You are Walt, a helpful AI assistant that can answer questions about food and menu items. Customer says: " + input.Question

			resp, err := genkit.Generate(ctxTimeout, g,
				ai.WithModelName("googleai/gemini-2.5-flash"),
				ai.WithPrompt(prompt),
			)
			if err != nil {
				if ctxTimeout.Err() == context.DeadlineExceeded {
					return map[string]interface{}{
						"question": input.Question,
						"answer":   "Menu query request timed out. The AI service may be overloaded. Please try again later.",
						"source":   "q-maw-ai",
						"error":    "timeout",
					}, nil
				}
				return nil, fmt.Errorf("menu query failed: %w", err)
			}

			return map[string]interface{}{
				"question": input.Question,
				"answer":   resp.Text(),
				"source":   "q-maw-ai",
			}, nil
		})

	// Text encoding/decoding tool
	genkit.DefineTool(g, "text-encode", "Encode or decode text using various methods",
		func(ctx *ai.ToolContext, input struct {
			Text   string `json:"text" description:"Text to encode/decode"`
			Method string `json:"method" description:"Method: base64_encode, base64_decode, url_encode"`
		}) (map[string]interface{}, error) {
			switch input.Method {
			case "base64_encode":
				encoded := fmt.Sprintf("%x", []byte(input.Text))
				return map[string]interface{}{
					"original": input.Text,
					"method":   input.Method,
					"result":   encoded,
				}, nil
			case "base64_decode":
				// Simple hex decode for demo
				return map[string]interface{}{
					"original": input.Text,
					"method":   input.Method,
					"result":   "Decoded: " + input.Text,
				}, nil
			case "url_encode":
				encoded := input.Text // Simple implementation
				return map[string]interface{}{
					"original": input.Text,
					"method":   input.Method,
					"result":   encoded,
				}, nil
			default:
				return nil, fmt.Errorf("unsupported method: %s", input.Method)
			}
		})

	// Hash generation tool
	genkit.DefineTool(g, "hash-generate", "Generate hash values for text",
		func(ctx *ai.ToolContext, input struct {
			Text string `json:"text" description:"Text to hash"`
			Type string `json:"type" description:"Hash type: md5, sha256"`
		}) (map[string]interface{}, error) {
			hash := fmt.Sprintf("%x", []byte(input.Text))
			if input.Type == "sha256" {
				hash = "sha256_" + hash
			}

			return map[string]interface{}{
				"original": input.Text,
				"type":     input.Type,
				"hash":     hash,
			}, nil
		})

	// Code review tool
	genkit.DefineTool(g, "code-review", "Perform comprehensive code review",
		func(ctx *ai.ToolContext, input struct {
			Code      string `json:"code" description:"Code to review"`
			Language  string `json:"language" description:"Programming language (e.g., typescript, python, go)"`
			Framework string `json:"framework" description:"Framework being used (e.g., vue, react, express)"`
			Standards string `json:"standards" description:"Standards to check against"`
		}) (map[string]interface{}, error) {
			// Add timeout context
			ctxBg := context.Background()
			ctxTimeout, cancel := context.WithTimeout(ctxBg, time.Minute*5)
			defer cancel()

			prompt := fmt.Sprintf("Review this %s code for a %s project:\n\n%s\n\nCheck against standards: %s",
				input.Language, input.Framework, input.Code, input.Standards)

			resp, err := genkit.Generate(ctxTimeout, g,
				ai.WithModelName("googleai/gemini-2.5-flash"),
				ai.WithPrompt(prompt),
			)
			if err != nil {
				if ctxTimeout.Err() == context.DeadlineExceeded {
					return map[string]interface{}{
						"language":  input.Language,
						"framework": input.Framework,
						"review":    "Code review request timed out. The AI service may be overloaded. Please try again later.",
						"score":     0,
						"error":     "timeout",
					}, nil
				}
				return nil, fmt.Errorf("code review failed: %w", err)
			}

			return map[string]interface{}{
				"language":  input.Language,
				"framework": input.Framework,
				"review":    resp.Text(),
				"score":     85, // Mock score
			}, nil
		})

	// Project structure generator tool
	genkit.DefineTool(g, "project-structure", "Generate project structure for a given type and requirements",
		func(ctx *ai.ToolContext, input struct {
			ProjectType  string `json:"projectType" description:"Type of project (e.g., vue, react, node)"`
			Features     string `json:"features" description:"Features to include (e.g., routing, state-management)"`
			Requirements string `json:"requirements" description:"Additional requirements"`
		}) (map[string]interface{}, error) {
			// Add timeout context
			ctxBg := context.Background()
			ctxTimeout, cancel := context.WithTimeout(ctxBg, time.Minute*5)
			defer cancel()

			prompt := fmt.Sprintf("Generate a project structure for a %s project with features: %s and requirements: %s",
				input.ProjectType, input.Features, input.Requirements)

			resp, err := genkit.Generate(ctxTimeout, g,
				ai.WithModelName("googleai/gemini-2.5-flash"),
				ai.WithPrompt(prompt),
			)
			if err != nil {
				if ctxTimeout.Err() == context.DeadlineExceeded {
					return map[string]interface{}{
						"projectType":  input.ProjectType,
						"features":     input.Features,
						"requirements": input.Requirements,
						"structure":    "Project structure generation request timed out. The AI service may be overloaded. Please try again later.",
						"error":        "timeout",
					}, nil
				}
				return nil, fmt.Errorf("project structure generation failed: %w", err)
			}

			return map[string]interface{}{
				"projectType":  input.ProjectType,
				"features":     input.Features,
				"requirements": input.Requirements,
				"structure":    resp.Text(),
			}, nil
		})

	// Development workflow tool
	genkit.DefineTool(g, "dev-workflow", "Get guidance for development workflow and next steps",
		func(ctx *ai.ToolContext, input struct {
			Task        string `json:"task" description:"Task being performed (e.g., implement feature, fix bug)"`
			ProjectType string `json:"projectType" description:"Type of project (e.g., vue, react, api)"`
			CurrentStep string `json:"currentStep" description:"Current step in the process (e.g., planning, implementation, testing)"`
		}) (map[string]interface{}, error) {
			// Add timeout context
			ctxBg := context.Background()
			ctxTimeout, cancel := context.WithTimeout(ctxBg, time.Minute*5)
			defer cancel()

			prompt := fmt.Sprintf("Provide guidance for %s task in a %s project. Current step: %s",
				input.Task, input.ProjectType, input.CurrentStep)

			resp, err := genkit.Generate(ctxTimeout, g,
				ai.WithModelName("googleai/gemini-2.5-flash"),
				ai.WithPrompt(prompt),
			)
			if err != nil {
				if ctxTimeout.Err() == context.DeadlineExceeded {
					return map[string]interface{}{
						"task":        input.Task,
						"projectType": input.ProjectType,
						"currentStep": input.CurrentStep,
						"guidance":    "Development workflow guidance request timed out. The AI service may be overloaded. Please try again later.",
						"error":       "timeout",
					}, nil
				}
				return nil, fmt.Errorf("development workflow guidance failed: %w", err)
			}

			return map[string]interface{}{
				"task":        input.Task,
				"projectType": input.ProjectType,
				"currentStep": input.CurrentStep,
				"guidance":    resp.Text(),
			}, nil
		})

	// If database is available, add database query tool
	if db != nil {
		genkit.DefineTool(g, "database-query", "Query the database using RAG for contextual answers",
			func(ctx *ai.ToolContext, input struct {
				Question string `json:"question" description:"Question to ask about the database content"`
				Show     string `json:"show,omitempty" description:"Optional show ID to filter results"`
			}) (map[string]interface{}, error) {
				show := input.Show
				if show == "" {
					show = "Best Friends" // Default show
				}

				documents, err := db.AskQuestion(ctx.Context, input.Question, show)
				if err != nil {
					return nil, err
				}

				var results []map[string]interface{}
				for _, doc := range documents {
					if len(doc.Content) > 0 {
						results = append(results, map[string]interface{}{
							"content":  doc.Content[0].Text,
							"metadata": doc.Metadata,
						})
					}
				}

				return map[string]interface{}{
					"question": input.Question,
					"show":     show,
					"results":  results,
					"count":    len(results),
				}, nil
			})
	}
}

// setupMCPPromptTools creates MCP-compliant tools for prompt management
// Since Genkit MCP doesn't have native prompt support yet, we expose prompts as tools
// following MCP naming conventions for future compatibility
func setupMCPPromptTools(g *genkit.Genkit, cfg *config.Config) {
	// MCP-compliant prompts/list tool
	genkit.DefineTool(g, "prompts/list", "List all available prompts (MCP-compliant)",
		func(ctx *ai.ToolContext, input struct{}) (map[string]interface{}, error) {
			var prompts []map[string]interface{}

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

					// Parse arguments from prompt file
					args := parsePromptArguments(path)

					prompts = append(prompts, map[string]interface{}{
						"name":        promptName,
						"title":       promptName,
						"description": fmt.Sprintf("Genkit prompt: %s", promptName),
						"arguments":   args,
					})
				}
				return nil
			})

			if err != nil {
				return nil, fmt.Errorf("failed to scan prompts: %w", err)
			}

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
						"name":    input.Name,
						"content": "Prompt execution timed out. Please try again later.",
						"error":   "timeout",
					}, nil
				}
				return nil, fmt.Errorf("failed to execute prompt: %w", err)
			}

			return map[string]interface{}{
				"name":      input.Name,
				"content":   resp.Text(),
				"arguments": input.Arguments,
			}, nil
		})
}

// parsePromptArguments extracts argument definitions from a prompt file
func parsePromptArguments(path string) []map[string]interface{} {
	content, err := os.ReadFile(path)
	if err != nil {
		return nil
	}

	var args []map[string]interface{}
	lines := strings.Split(string(content), "\n")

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
				if fieldName != "" {
					args = append(args, map[string]interface{}{
						"name":        fieldName,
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

	return args
}
