# MCP Server Documentation for Q-MAW

## Overview

This comprehensive documentation covers the Q-MAW MCP (Model Context Protocol) server implementation, including tool definitions, resource management, client communication, and operational procedures. All implementations use proper logging with `github.com/firebase/genkit/go/core/logger`.

## MCP Server Architecture

### 1. Server Entry Point

```go
// cmd/mcp-server/main.go - MCP Server Implementation
package main

import (
    "context"
    "os"
    "os/signal"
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

    logger.FromContext(ctx).Info("Starting Q-MAW MCP Server",
        "version", "1.0.0",
        "protocol", "MCP",
        "transport", "stdio",
    )

    // Load configuration
    cfg := config.Load()

    logger.FromContext(ctx).Info("Configuration loaded",
        "environment", cfg.Genkit.Environment,
        "prompt_dir", cfg.Genkit.PromptDir,
        "model", cfg.AI.ModelName,
    )

    // Initialize Genkit with Google AI plugin
    g := genkit.Init(ctx,
        genkit.WithPlugins(&googlegenai.GoogleAI{}),
        genkit.WithPromptDir(cfg.Genkit.PromptDir),
    )

    // Initialize models
    _ = googlegenai.GoogleAIModel(g, cfg.AI.ModelName)
    _ = googlegenai.GoogleAIEmbedder(g, cfg.AI.EmbedderName)

    logger.FromContext(ctx).Info("AI models initialized",
        "model", cfg.AI.ModelName,
        "embedder", cfg.AI.EmbedderName,
    )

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

    registeredTools := server.ListRegisteredTools()
    logger.FromContext(ctx).Info("Q-MAW MCP Server ready",
        "registered_tools", len(registeredTools),
        "tool_names", registeredTools,
    )

    logger.FromContext(ctx).Info("Ready for MCP client connections")
    logger.FromContext(ctx).Info("Connect with MCP clients like Claude Desktop or VS Code")

    // Start MCP server with stdio transport
    if err := server.ServeStdio(); err != nil && err != context.Canceled {
        logger.FromContext(ctx).Error("MCP server error", "error", err)
        os.Exit(1)
    }

    logger.FromContext(ctx).Info("Q-MAW MCP Server shutdown completed")
}
```

## MCP Tool Definitions

### 1. Core AI Tools

#### Code Review Tool

```go
func createCodeReviewTool(g *genkit.Genkit) func(*ai.ToolContext, CodeReviewInput) (CodeReviewOutput, error) {
    return func(ctx *ai.ToolContext, input CodeReviewInput) (CodeReviewOutput, error) {
        logger.FromContext(ctx.Context).Info("Code review tool execution started",
            "language", input.Language,
            "framework", input.Framework,
            "code_length", len(input.Code),
            "standards", input.Standards,
        )

        // Validate input
        if err := validateCodeReviewInput(input); err != nil {
            logger.FromContext(ctx.Context).Error("Code review input validation failed",
                "error", err,
            )
            return CodeReviewOutput{}, fmt.Errorf("invalid input: %w", err)
        }

        // Add timeout context
        ctxTimeout, cancel := context.WithTimeout(ctx.Context, 2*time.Minute)
        defer cancel()

        // Build comprehensive review prompt
        prompt := buildCodeReviewPrompt(input)

        logger.FromContext(ctx.Context).Debug("Executing AI code review",
            "prompt_length", len(prompt),
            "timeout_seconds", 120,
        )

        // Execute AI review
        resp, err := genkit.Generate(ctxTimeout, g,
            ai.WithMessages(ai.NewUserMessage(ai.NewTextPart(prompt))),
        )

        if err != nil {
            if ctxTimeout.Err() == context.DeadlineExceeded {
                logger.FromContext(ctx.Context).Warn("Code review timeout",
                    "language", input.Language,
                    "code_length", len(input.Code),
                )
                return CodeReviewOutput{
                    Output: CodeReviewResult{
                        Score:       5,
                        Issues:      []string{"Review timed out - code may be too complex"},
                        Suggestions: []string{"Consider breaking down into smaller functions"},
                        Compliance:  "Unable to complete review due to timeout",
                        Improvements: []string{"Simplify code structure", "Reduce complexity"},
                    },
                }, nil
            }

            logger.FromContext(ctx.Context).Error("Code review AI generation failed",
                "error", err,
                "language", input.Language,
            )
            return CodeReviewOutput{}, fmt.Errorf("code review failed: %w", err)
        }

        // Parse structured response
        result, err := parseCodeReviewResponse(resp.Text())
        if err != nil {
            logger.FromContext(ctx.Context).Warn("Failed to parse structured code review response",
                "error", err,
                "response_length", len(resp.Text()),
            )
            // Fallback to basic analysis
            result = &CodeReviewResult{
                Score:       7,
                Issues:      []string{},
                Suggestions: []string{resp.Text()},
                Compliance:  "Review completed with basic analysis",
                Improvements: []string{"See suggestions for details"},
            }
        }

        logger.FromContext(ctx.Context).Info("Code review completed successfully",
            "score", result.Score,
            "issues_count", len(result.Issues),
            "suggestions_count", len(result.Suggestions),
            "latency_ms", resp.LatencyMs,
        )

        return CodeReviewOutput{Output: *result}, nil
    }
}

// Code Review Input/Output Types
type CodeReviewInput struct {
    Code      string `json:"code" description:"The code to review"`
    Language  string `json:"language" description:"Programming language (e.g., javascript, python, go)"`
    Framework string `json:"framework,omitempty" description:"Framework being used (e.g., react, django, gin)"`
    Standards string `json:"standards,omitempty" description:"Coding standards to apply (e.g., clean code, hospitality industry)"`
}

type CodeReviewOutput struct {
    Output CodeReviewResult `json:"output" description:"Detailed code review results"`
}

type CodeReviewResult struct {
    Score        int      `json:"score" description:"Code quality score (1-10)"`
    Issues       []string `json:"issues" description:"List of identified issues"`
    Suggestions  []string `json:"suggestions" description:"Improvement suggestions"`
    Compliance   string   `json:"compliance" description:"Standards compliance assessment"`
    Improvements []string `json:"improvements" description:"Specific improvement recommendations"`
}

func validateCodeReviewInput(input CodeReviewInput) error {
    if strings.TrimSpace(input.Code) == "" {
        return fmt.Errorf("code is required")
    }
    if strings.TrimSpace(input.Language) == "" {
        return fmt.Errorf("language is required")
    }
    if len(input.Code) > 10000 {
        return fmt.Errorf("code too long (max 10,000 characters)")
    }
    return nil
}

func buildCodeReviewPrompt(input CodeReviewInput) string {
    var prompt strings.Builder
    
    prompt.WriteString("Please perform a comprehensive code review of the following ")
    prompt.WriteString(input.Language)
    prompt.WriteString(" code")
    
    if input.Framework != "" {
        prompt.WriteString(" using the ")
        prompt.WriteString(input.Framework)
        prompt.WriteString(" framework")
    }
    
    prompt.WriteString(".\n\n")
    
    if input.Standards != "" {
        prompt.WriteString("Apply ")
        prompt.WriteString(input.Standards)
        prompt.WriteString(" standards in your review.\n\n")
    }
    
    prompt.WriteString("Code to review:\n```")
    prompt.WriteString(input.Language)
    prompt.WriteString("\n")
    prompt.WriteString(input.Code)
    prompt.WriteString("\n```\n\n")
    
    prompt.WriteString("Please provide a detailed review including:\n")
    prompt.WriteString("1. Overall quality score (1-10)\n")
    prompt.WriteString("2. Specific issues found\n")
    prompt.WriteString("3. Improvement suggestions\n")
    prompt.WriteString("4. Standards compliance assessment\n")
    prompt.WriteString("5. Specific improvement recommendations\n")
    
    if strings.Contains(strings.ToLower(input.Standards), "hospitality") {
        prompt.WriteString("\nFocus on hospitality industry best practices including:\n")
        prompt.WriteString("- Error handling for guest-facing operations\n")
        prompt.WriteString("- Performance considerations for high-traffic scenarios\n")
        prompt.WriteString("- Security practices for customer data\n")
        prompt.WriteString("- Maintainability for 24/7 operations\n")
    }
    
    return prompt.String()
}
```

#### Menu Generation Tool

```go
func createMenuGenerateTool(g *genkit.Genkit) func(*ai.ToolContext, MenuGenerateInput) (MenuGenerateOutput, error) {
    return func(ctx *ai.ToolContext, input MenuGenerateInput) (MenuGenerateOutput, error) {
        logger.FromContext(ctx.Context).Info("Menu generation tool started",
            "theme", input.Theme,
            "category", input.Category,
            "dietary_restrictions", input.Dietary,
            "price_range", input.PriceRange,
        )

        // Validate input
        if err := validateMenuGenerateInput(input); err != nil {
            logger.FromContext(ctx.Context).Error("Menu generation input validation failed",
                "error", err,
            )
            return MenuGenerateOutput{}, fmt.Errorf("invalid input: %w", err)
        }

        // Add timeout context
        ctxTimeout, cancel := context.WithTimeout(ctx.Context, 1*time.Minute)
        defer cancel()

        // Build menu generation prompt
        prompt := buildMenuGenerationPrompt(input)

        logger.FromContext(ctx.Context).Debug("Executing menu generation",
            "prompt_length", len(prompt),
            "timeout_seconds", 60,
        )

        // Execute AI generation
        resp, err := genkit.Generate(ctxTimeout, g,
            ai.WithMessages(ai.NewUserMessage(ai.NewTextPart(prompt))),
        )

        if err != nil {
            if ctxTimeout.Err() == context.DeadlineExceeded {
                logger.FromContext(ctx.Context).Warn("Menu generation timeout",
                    "theme", input.Theme,
                    "category", input.Category,
                )
                return MenuGenerateOutput{
                    Title:       "Timeout Special",
                    Description: "Our chefs are working on something amazing. Please try again in a moment.",
                    Category:    input.Category,
                    Available:   false,
                }, nil
            }

            logger.FromContext(ctx.Context).Error("Menu generation AI failed",
                "error", err,
                "theme", input.Theme,
            )
            return MenuGenerateOutput{}, fmt.Errorf("menu generation failed: %w", err)
        }

        // Parse structured response
        result, err := parseMenuGenerationResponse(resp.Text(), input)
        if err != nil {
            logger.FromContext(ctx.Context).Warn("Failed to parse structured menu response",
                "error", err,
                "response_length", len(resp.Text()),
            )
            // Fallback to basic menu item
            result = &MenuGenerateOutput{
                Title:       fmt.Sprintf("%s %s Special", input.Theme, input.Category),
                Description: resp.Text(),
                Category:    input.Category,
                Available:   true,
                Price:       estimatePriceFromRange(input.PriceRange),
            }
        }

        logger.FromContext(ctx.Context).Info("Menu generation completed",
            "title", result.Title,
            "category", result.Category,
            "price", result.Price,
            "latency_ms", resp.LatencyMs,
        )

        return *result, nil
    }
}

// Menu Generation Input/Output Types
type MenuGenerateInput struct {
    Theme      string   `json:"theme" description:"Cuisine theme (e.g., Italian, Mediterranean, Asian)"`
    Category   string   `json:"category" description:"Menu category (e.g., appetizer, main, dessert)"`
    Dietary    []string `json:"dietary,omitempty" description:"Dietary restrictions (e.g., vegetarian, gluten-free)"`
    PriceRange string   `json:"price_range,omitempty" description:"Price range (e.g., budget, mid-range, premium)"`
}

type MenuGenerateOutput struct {
    Title       string            `json:"title" description:"Menu item title"`
    Description string            `json:"description" description:"Detailed description"`
    Category    string            `json:"category" description:"Menu category"`
    Price       float64           `json:"price,omitempty" description:"Estimated price"`
    Available   bool              `json:"available" description:"Availability status"`
    DietaryInfo map[string]bool   `json:"dietary_info,omitempty" description:"Dietary information"`
    Allergens   []string          `json:"allergens,omitempty" description:"Known allergens"`
    PrepTime    int               `json:"prep_time,omitempty" description:"Preparation time in minutes"`
}
```

#### Text Encoding Tool

```go
func createTextEncodeTool(g *genkit.Genkit) func(*ai.ToolContext, TextEncodeInput) (TextEncodeOutput, error) {
    return func(ctx *ai.ToolContext, input TextEncodeInput) (TextEncodeOutput, error) {
        logger.FromContext(ctx.Context).Info("Text encoding tool started",
            "text_length", len(input.Text),
            "format", input.Format,
            "encoding", input.Encoding,
        )

        // Validate input
        if err := validateTextEncodeInput(input); err != nil {
            logger.FromContext(ctx.Context).Error("Text encoding input validation failed",
                "error", err,
            )
            return TextEncodeOutput{}, fmt.Errorf("invalid input: %w", err)
        }

        var result string
        var err error

        switch strings.ToLower(input.Format) {
        case "base64":
            result = base64.StdEncoding.EncodeToString([]byte(input.Text))
        case "url":
            result = url.QueryEscape(input.Text)
        case "html":
            result = html.EscapeString(input.Text)
        case "json":
            jsonBytes, jsonErr := json.Marshal(input.Text)
            if jsonErr != nil {
                err = fmt.Errorf("JSON encoding failed: %w", jsonErr)
            } else {
                result = string(jsonBytes)
            }
        case "hex":
            result = hex.EncodeToString([]byte(input.Text))
        default:
            err = fmt.Errorf("unsupported format: %s", input.Format)
        }

        if err != nil {
            logger.FromContext(ctx.Context).Error("Text encoding failed",
                "format", input.Format,
                "error", err,
            )
            return TextEncodeOutput{}, err
        }

        logger.FromContext(ctx.Context).Info("Text encoding completed",
            "format", input.Format,
            "original_length", len(input.Text),
            "encoded_length", len(result),
        )

        return TextEncodeOutput{
            EncodedText: result,
            Format:      input.Format,
            Encoding:    input.Encoding,
            OriginalLength: len(input.Text),
            EncodedLength:  len(result),
        }, nil
    }
}

// Text Encoding Input/Output Types
type TextEncodeInput struct {
    Text     string `json:"text" description:"Text to encode"`
    Format   string `json:"format" description:"Encoding format (base64, url, html, json, hex)"`
    Encoding string `json:"encoding,omitempty" description:"Character encoding (utf-8, ascii)"`
}

type TextEncodeOutput struct {
    EncodedText    string `json:"encoded_text" description:"Encoded result"`
    Format         string `json:"format" description:"Format used"`
    Encoding       string `json:"encoding" description:"Character encoding used"`
    OriginalLength int    `json:"original_length" description:"Original text length"`
    EncodedLength  int    `json:"encoded_length" description:"Encoded text length"`
}
```

### 2. Hospitality-Specific Tools

#### Hospitality Analysis Tool

```go
func createHospitalityAnalyzeTool(g *genkit.Genkit) func(*ai.ToolContext, HospitalityAnalyzeInput) (HospitalityAnalyzeOutput, error) {
    return func(ctx *ai.ToolContext, input HospitalityAnalyzeInput) (HospitalityAnalyzeOutput, error) {
        logger.FromContext(ctx.Context).Info("Hospitality analysis tool started",
            "scenario_type", input.ScenarioType,
            "business_type", input.BusinessType,
            "scenario_length", len(input.Scenario),
        )

        // Validate input
        if err := validateHospitalityAnalyzeInput(input); err != nil {
            logger.FromContext(ctx.Context).Error("Hospitality analysis input validation failed",
                "error", err,
            )
            return HospitalityAnalyzeOutput{}, fmt.Errorf("invalid input: %w", err)
        }

        // Add timeout context
        ctxTimeout, cancel := context.WithTimeout(ctx.Context, 90*time.Second)
        defer cancel()

        // Build hospitality analysis prompt
        prompt := buildHospitalityAnalysisPrompt(input)

        logger.FromContext(ctx.Context).Debug("Executing hospitality analysis",
            "prompt_length", len(prompt),
            "business_type", input.BusinessType,
        )

        // Execute AI analysis
        resp, err := genkit.Generate(ctxTimeout, g,
            ai.WithMessages(ai.NewUserMessage(ai.NewTextPart(prompt))),
        )

        if err != nil {
            if ctxTimeout.Err() == context.DeadlineExceeded {
                logger.FromContext(ctx.Context).Warn("Hospitality analysis timeout",
                    "scenario_type", input.ScenarioType,
                    "business_type", input.BusinessType,
                )
                return HospitalityAnalyzeOutput{
                    Analysis: "Analysis timed out due to scenario complexity. Please try with a simpler scenario.",
                    Recommendations: []string{
                        "Break down complex scenarios into smaller parts",
                        "Focus on specific aspects of the hospitality challenge",
                    },
                    Priority: "medium",
                    Category: input.ScenarioType,
                }, nil
            }

            logger.FromContext(ctx.Context).Error("Hospitality analysis AI failed",
                "error", err,
                "scenario_type", input.ScenarioType,
            )
            return HospitalityAnalyzeOutput{}, fmt.Errorf("hospitality analysis failed: %w", err)
        }

        // Parse structured response
        result, err := parseHospitalityAnalysisResponse(resp.Text(), input)
        if err != nil {
            logger.FromContext(ctx.Context).Warn("Failed to parse structured hospitality analysis",
                "error", err,
                "response_length", len(resp.Text()),
            )
            // Fallback to basic analysis
            result = &HospitalityAnalyzeOutput{
                Analysis:        resp.Text(),
                Recommendations: []string{"See analysis for detailed recommendations"},
                Priority:        "medium",
                Category:        input.ScenarioType,
            }
        }

        logger.FromContext(ctx.Context).Info("Hospitality analysis completed",
            "category", result.Category,
            "priority", result.Priority,
            "recommendations_count", len(result.Recommendations),
            "latency_ms", resp.LatencyMs,
        )

        return *result, nil
    }
}

// Hospitality Analysis Input/Output Types
type HospitalityAnalyzeInput struct {
    Scenario     string `json:"scenario" description:"Hospitality scenario to analyze"`
    ScenarioType string `json:"scenario_type" description:"Type of scenario (guest_service, operations, revenue, staff)"`
    BusinessType string `json:"business_type" description:"Business type (hotel, restaurant, resort, cafe)"`
    Context      string `json:"context,omitempty" description:"Additional context or constraints"`
}

type HospitalityAnalyzeOutput struct {
    Analysis        string   `json:"analysis" description:"Detailed scenario analysis"`
    Recommendations []string `json:"recommendations" description:"Actionable recommendations"`
    Priority        string   `json:"priority" description:"Priority level (low, medium, high, urgent)"`
    Category        string   `json:"category" description:"Analysis category"`
    Impact          string   `json:"impact,omitempty" description:"Potential business impact"`
    Timeline        string   `json:"timeline,omitempty" description:"Recommended implementation timeline"`
}
```

#### Workflow Assistance Tool

```go
func createWorkflowAssistTool(g *genkit.Genkit) func(*ai.ToolContext, WorkflowAssistInput) (WorkflowAssistOutput, error) {
    return func(ctx *ai.ToolContext, input WorkflowAssistInput) (WorkflowAssistOutput, error) {
        logger.FromContext(ctx.Context).Info("Workflow assistance tool started",
            "task_type", input.TaskType,
            "project_type", input.ProjectType,
            "current_step", input.CurrentStep,
        )

        // Validate input
        if err := validateWorkflowAssistInput(input); err != nil {
            logger.FromContext(ctx.Context).Error("Workflow assistance input validation failed",
                "error", err,
            )
            return WorkflowAssistOutput{}, fmt.Errorf("invalid input: %w", err)
        }

        // Add timeout context
        ctxTimeout, cancel := context.WithTimeout(ctx.Context, 45*time.Second)
        defer cancel()

        // Build workflow assistance prompt
        prompt := buildWorkflowAssistancePrompt(input)

        logger.FromContext(ctx.Context).Debug("Executing workflow assistance",
            "prompt_length", len(prompt),
            "task_type", input.TaskType,
        )

        // Execute AI assistance
        resp, err := genkit.Generate(ctxTimeout, g,
            ai.WithMessages(ai.NewUserMessage(ai.NewTextPart(prompt))),
        )

        if err != nil {
            if ctxTimeout.Err() == context.DeadlineExceeded {
                logger.FromContext(ctx.Context).Warn("Workflow assistance timeout",
                    "task_type", input.TaskType,
                    "project_type", input.ProjectType,
                )
                return WorkflowAssistOutput{
                    NextSteps: []string{
                        "Request timed out - please try with a more specific task",
                        "Break down the workflow into smaller steps",
                    },
                    Checklist: []string{"Define clear, specific requirements"},
                    Commands:  []string{},
                    Testing:   "Unable to provide testing guidance due to timeout",
                }, nil
            }

            logger.FromContext(ctx.Context).Error("Workflow assistance AI failed",
                "error", err,
                "task_type", input.TaskType,
            )
            return WorkflowAssistOutput{}, fmt.Errorf("workflow assistance failed: %w", err)
        }

        // Parse structured response
        result, err := parseWorkflowAssistanceResponse(resp.Text(), input)
        if err != nil {
            logger.FromContext(ctx.Context).Warn("Failed to parse structured workflow assistance",
                "error", err,
                "response_length", len(resp.Text()),
            )
            // Fallback to basic assistance
            result = &WorkflowAssistOutput{
                NextSteps: []string{resp.Text()},
                Checklist: []string{"Review the provided guidance"},
                Commands:  []string{},
                Testing:   "See next steps for testing guidance",
            }
        }

        logger.FromContext(ctx.Context).Info("Workflow assistance completed",
            "next_steps_count", len(result.NextSteps),
            "checklist_items", len(result.Checklist),
            "commands_count", len(result.Commands),
            "latency_ms", resp.LatencyMs,
        )

        return *result, nil
    }
}

// Workflow Assistance Input/Output Types
type WorkflowAssistInput struct {
    TaskType    string `json:"task_type" description:"Type of task (development, deployment, testing, design)"`
    ProjectType string `json:"project_type" description:"Project type (web app, api, mobile, desktop)"`
    CurrentStep string `json:"current_step" description:"Current step or phase"`
    Context     string `json:"context,omitempty" description:"Additional context or requirements"`
}

type WorkflowAssistOutput struct {
    NextSteps []string `json:"next_steps" description:"Recommended next steps"`
    Checklist []string `json:"checklist" description:"Task checklist"`
    Commands  []string `json:"commands" description:"CLI commands to execute"`
    Testing   string   `json:"testing" description:"Testing recommendations"`
    Resources []string `json:"resources,omitempty" description:"Helpful resources"`
    Timeline  string   `json:"timeline,omitempty" description:"Estimated timeline"`
}
```

## MCP Prompt Tools

### 1. MCP-Compliant Prompt Management

```go
// setupMCPPromptTools creates MCP-compliant tools for prompt management
func setupMCPPromptTools(g *genkit.Genkit, cfg *config.Config) {
    logger.FromContext(context.Background()).Info("Setting up MCP-compliant prompt tools",
        "prompt_dir", cfg.Genkit.PromptDir,
    )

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
                        "file_path", path,
                    )
                }
                return nil
            })

            if err != nil {
                logger.FromContext(ctx.Context).Error("Failed to scan prompts directory",
                    "error", err,
                    "prompt_dir", cfg.Genkit.PromptDir,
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
            logger.FromContext(ctx.Context).Info("Executing prompt via MCP",
                "prompt_name", input.Name,
                "arguments_count", len(input.Arguments),
                "arguments", input.Arguments,
            )

            // Add timeout context
            ctxTimeout, cancel := context.WithTimeout(ctx.Context, 5*time.Minute)
            defer cancel()

            // Look up the prompt in Genkit
            prompt := genkit.LookupPrompt(g, input.Name)
            if prompt == nil {
                logger.FromContext(ctx.Context).Error("Prompt not found",
                    "prompt_name", input.Name,
                    "available_prompts", getAvailablePrompts(g),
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
                        "content": "Prompt execution timed out. Please try again later or simplify your input.",
                        "error":   "timeout",
                        "arguments": input.Arguments,
                    }, nil
                }

                logger.FromContext(ctx.Context).Error("Prompt execution failed",
                    "prompt_name", input.Name,
                    "error", err,
                    "arguments", input.Arguments,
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
                "metadata": map[string]interface{}{
                    "latency_ms": resp.LatencyMs,
                    "timestamp":  time.Now().UTC().Format(time.RFC3339),
                },
            }, nil
        })

    logger.FromContext(context.Background()).Info("MCP-compliant prompt tools registered successfully",
        "tools", []string{"prompts/list", "prompts/get"},
    )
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
                if fieldName != "" && !strings.HasPrefix(fieldName, "#") {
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

func getAvailablePrompts(g *genkit.Genkit) []string {
    // This would need to be implemented based on Genkit's internal prompt registry
    // For now, return a placeholder
    return []string{"menu-assistant", "vision-menu-reader", "menu-item-generator"}
}
```

## Server Configuration

### 1. Environment Configuration

```bash
# Environment variables for MCP Server
export GEMINI_API_KEY="your_gemini_api_key_here"
export GENKIT_ENV="production"
export GENKIT_TELEMETRY="false"
export GENKIT_DEVELOPER_UI="false"

# Database configuration (optional)
export DATABASE_CONNECTION_STRING="postgresql://user:pass@localhost/qmaw"
export DATABASE_AUTO_INDEX="true"

# Server configuration
export SERVER_HOST="0.0.0.0"
export SERVER_PORT="9005"

# AI configuration
export AI_MODEL_NAME="googleai/gemini-2.0-flash"
export AI_EMBEDDER_NAME="googleai/text-embedding-004"

# Prompt directory
export GENKIT_PROMPT_DIR="./prompts"
```

### 2. Startup Script

```bash
#!/bin/bash
# run-mcp-server.sh - MCP Server Startup Script

set -e

echo "Starting Q-MAW MCP Server..."

# Check required environment variables
if [ -z "$GEMINI_API_KEY" ]; then
    echo "Error: GEMINI_API_KEY environment variable is required"
    exit 1
fi

# Set default values
export GENKIT_ENV="${GENKIT_ENV:-development}"
export GENKIT_TELEMETRY="${GENKIT_TELEMETRY:-false}"
export GENKIT_DEVELOPER_UI="${GENKIT_DEVELOPER_UI:-false}"
export AI_MODEL_NAME="${AI_MODEL_NAME:-googleai/gemini-2.0-flash}"
export AI_EMBEDDER_NAME="${AI_EMBEDDER_NAME:-googleai/text-embedding-004}"
export GENKIT_PROMPT_DIR="${GENKIT_PROMPT_DIR:-./prompts}"

echo "Configuration:"
echo "  Environment: $GENKIT_ENV"
echo "  Model: $AI_MODEL_NAME"
echo "  Embedder: $AI_EMBEDDER_NAME"
echo "  Prompt Directory: $GENKIT_PROMPT_DIR"
echo "  Telemetry: $GENKIT_TELEMETRY"

# Build the application
echo "Building Q-MAW MCP Server..."
go build -o q-maw-mcp ./cmd/mcp-server

# Start the MCP server
echo "Starting MCP server on stdio transport..."
./q-maw-mcp
```

## Client Integration Examples

### 1. Claude Desktop Integration

```json
// claude_desktop_config.json
{
  "mcpServers": {
    "q-maw": {
      "command": "go",
      "args": ["run", "./cmd/mcp-server"],
      "cwd": "/path/to/q-maw",
      "env": {
        "GEMINI_API_KEY": "your_api_key_here",
        "GENKIT_ENV": "production",
        "GENKIT_TELEMETRY": "false"
      }
    }
  }
}
```

### 2. VS Code MCP Extension

```json
// .vscode/settings.json
{
  "mcp.servers": [
    {
      "name": "q-maw",
      "command": "go",
      "args": ["run", "./cmd/mcp-server"],
      "env": {
        "GEMINI_API_KEY": "your_api_key_here",
        "GENKIT_ENV": "development"
      }
    }
  ]
}
```

### 3. MCP Inspector Testing

```bash
# Test with MCP Inspector
cd /path/to/q-maw
export GEMINI_API_KEY="your_api_key_here"
npx @modelcontextprotocol/inspector go run ./cmd/mcp-server
```

## Monitoring and Logging

### 1. Structured Logging Examples

```go
// Logging patterns used throughout MCP server
func logToolExecution(ctx context.Context, toolName string, duration time.Duration, success bool) {
    if success {
        logger.FromContext(ctx).Info("MCP tool execution completed",
            "tool_name", toolName,
            "duration_ms", duration.Milliseconds(),
            "status", "success",
        )
    } else {
        logger.FromContext(ctx).Error("MCP tool execution failed",
            "tool_name", toolName,
            "duration_ms", duration.Milliseconds(),
            "status", "failed",
        )
    }
}

func logServerMetrics(ctx context.Context, metrics ServerMetrics) {
    logger.FromContext(ctx).Info("MCP server metrics",
        "total_requests", metrics.TotalRequests,
        "successful_requests", metrics.SuccessfulRequests,
        "failed_requests", metrics.FailedRequests,
        "average_latency_ms", metrics.AverageLatency.Milliseconds(),
        "uptime_seconds", metrics.Uptime.Seconds(),
    )
}
```

### 2. Health Monitoring

```go
// Health check endpoint for MCP server monitoring
func healthCheck(ctx context.Context) map[string]interface{} {
    return map[string]interface{}{
        "status":    "healthy",
        "timestamp": time.Now().UTC().Format(time.RFC3339),
        "version":   "1.0.0",
        "tools": map[string]interface{}{
            "registered": len(getRegisteredTools()),
            "active":     len(getActiveTools()),
        },
        "resources": map[string]interface{}{
            "prompts_available": len(getAvailablePrompts(nil)),
        },
        "database": map[string]interface{}{
            "connected": isDatabaseConnected(),
        },
    }
}
```

This comprehensive MCP Server Documentation provides detailed implementation guidance, tool definitions, configuration examples, and operational procedures for the Q-MAW MCP server.
