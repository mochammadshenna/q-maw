# Flow Process Documentation for Q-MAW

## Overview

This document provides detailed process documentation for all AI flows, operational procedures, and system workflows in the Q-MAW (AI-Powered Menu Management System). All processes include proper logging using `github.com/firebase/genkit/go/core/logger` and comprehensive error handling.

## Flow Management Processes

### 1. Flow Registration Process

#### Process Overview
The flow registration process initializes and registers all AI flows with the Genkit framework during application startup.

#### Process Steps

1. **Application Initialization**
   ```go
   func main() {
       ctx := context.Background()
       cfg := config.Load()
       
       logger.FromContext(ctx).Info("Starting Q-MAW application",
           "environment", cfg.Genkit.Environment,
           "version", "1.0.0",
       )
       
       // Initialize Genkit
       g := genkit.Init(ctx,
           genkit.WithPlugins(&googlegenai.GoogleAI{}),
           genkit.WithPromptDir(cfg.Genkit.PromptDir),
       )
   }
   ```

2. **Flow Manager Creation**
   ```go
   // Create flow managers for different categories
   promptFlowManager := flows.NewPromptBasedFlowManager(g)
   workflowFlowManager := flows.NewWorkflowFlowManager(g)
   ttsFlowManager := flows.NewTTSFlowManager(g)
   
   logger.FromContext(ctx).Info("Flow managers created",
       "prompt_flows", "enabled",
       "workflow_flows", "enabled",
       "tts_flows", "enabled",
   )
   ```

3. **Flow Registration**
   ```go
   func (m *PromptBasedFlowManager) SetupPromptBasedFlows() {
       flows := []struct {
           name    string
           handler interface{}
       }{
           {"menu-assistant", m.menuAssistantFlow},
           {"vision-menu-reader", m.visionMenuReaderFlow},
           {"menu-item-generator", m.menuItemGeneratorFlow},
       }
       
       for _, flow := range flows {
           genkit.DefineFlow(m.genkit, flow.name, flow.handler)
           logger.FromContext(context.Background()).Info("Flow registered",
               "flow_name", flow.name,
               "manager", "prompt-based",
           )
       }
       
       logger.FromContext(context.Background()).Info("All prompt-based flows registered successfully",
           "total_flows", len(flows),
       )
   }
   ```

4. **Validation and Health Check**
   ```go
   func validateFlowRegistration(ctx context.Context, g *genkit.Genkit) error {
       expectedFlows := []string{
           "menu-assistant",
           "vision-menu-reader", 
           "menu-item-generator",
           "code-review",
           "development-workflow",
           "testing-standards",
           "generate-multimodal",
           "generate-streaming",
           "generate-structured",
       }
       
       for _, flowName := range expectedFlows {
           if flow := genkit.LookupFlow(g, flowName); flow == nil {
               logger.FromContext(ctx).Error("Flow not found during validation",
                   "flow_name", flowName,
               )
               return fmt.Errorf("flow %s not registered", flowName)
           }
       }
       
       logger.FromContext(ctx).Info("Flow registration validation completed",
           "validated_flows", len(expectedFlows),
       )
       
       return nil
   }
   ```

### 2. Flow Execution Process

#### Standard Flow Execution Pipeline

```mermaid
flowchart TD
    Request[Incoming Request] --> Authenticate[Authentication Check]
    Authenticate --> Validate[Input Validation]
    Validate --> RouteFlow[Flow Routing]
    RouteFlow --> PrepareContext[Prepare Execution Context]
    PrepareContext --> ExecuteFlow[Execute Flow]
    ExecuteFlow --> ProcessResult[Process Result]
    ProcessResult --> FormatResponse[Format Response]
    FormatResponse --> LogExecution[Log Execution]
    LogExecution --> SendResponse[Send Response]
    
    Authenticate -->|Auth Failed| AuthError[Authentication Error]
    Validate -->|Invalid Input| ValidationError[Validation Error]
    RouteFlow -->|Flow Not Found| RoutingError[Routing Error]
    ExecuteFlow -->|Execution Failed| ExecutionError[Execution Error]
    
    AuthError --> ErrorResponse[Error Response]
    ValidationError --> ErrorResponse
    RoutingError --> ErrorResponse
    ExecutionError --> ErrorResponse
    ErrorResponse --> LogError[Log Error]
    LogError --> SendResponse
    
    style Request fill:#e1f5fe
    style SendResponse fill:#e8f5e8
    style ExecuteFlow fill:#fff3e0
```

#### Implementation Details

```go
func (s *Server) executeFlowHandler(c *gin.Context) {
    ctx := c.Request.Context()
    flowName := c.Param("flowName")
    
    logger.FromContext(ctx).Info("Flow execution requested",
        "flow_name", flowName,
        "remote_addr", c.Request.RemoteAddr,
        "user_agent", c.Request.UserAgent(),
    )
    
    // Step 1: Input Validation
    var input interface{}
    if err := c.ShouldBindJSON(&input); err != nil {
        logger.FromContext(ctx).Warn("Invalid JSON input for flow",
            "flow_name", flowName,
            "error", err.Error(),
            "content_type", c.Request.Header.Get("Content-Type"),
        )
        c.JSON(http.StatusBadRequest, gin.H{
            "error": "Invalid JSON input",
            "flow":  flowName,
        })
        return
    }
    
    // Step 2: Flow Lookup
    flow := genkit.LookupFlow(s.genkit, flowName)
    if flow == nil {
        logger.FromContext(ctx).Error("Flow not found",
            "flow_name", flowName,
            "available_flows", s.getAvailableFlows(),
        )
        c.JSON(http.StatusNotFound, gin.H{
            "error": fmt.Sprintf("Flow '%s' not found", flowName),
        })
        return
    }
    
    // Step 3: Execute Flow with Timeout
    start := time.Now()
    result, err := s.executeFlowWithTimeout(ctx, flow, input)
    duration := time.Since(start)
    
    if err != nil {
        logger.FromContext(ctx).Error("Flow execution failed",
            "flow_name", flowName,
            "duration_ms", duration.Milliseconds(),
            "error", err.Error(),
        )
        c.JSON(http.StatusInternalServerError, gin.H{
            "error": "Flow execution failed",
            "flow":  flowName,
        })
        return
    }
    
    // Step 4: Success Response
    logger.FromContext(ctx).Info("Flow execution completed",
        "flow_name", flowName,
        "duration_ms", duration.Milliseconds(),
        "result_type", reflect.TypeOf(result).String(),
    )
    
    c.JSON(http.StatusOK, gin.H{
        "result":            result,
        "execution_time_ms": duration.Milliseconds(),
        "flow_name":         flowName,
    })
}

func (s *Server) executeFlowWithTimeout(ctx context.Context, flow genkit.Flow, input interface{}) (interface{}, error) {
    // Create timeout context
    ctxTimeout, cancel := context.WithTimeout(ctx, 5*time.Minute)
    defer cancel()
    
    // Execute in goroutine for timeout handling
    resultChan := make(chan interface{}, 1)
    errorChan := make(chan error, 1)
    
    go func() {
        result, err := flow.Execute(ctxTimeout, input)
        if err != nil {
            errorChan <- err
        } else {
            resultChan <- result
        }
    }()
    
    // Wait for result or timeout
    select {
    case result := <-resultChan:
        return result, nil
    case err := <-errorChan:
        return nil, err
    case <-ctxTimeout.Done():
        logger.FromContext(ctx).Warn("Flow execution timeout",
            "timeout_duration", "5m",
        )
        return nil, fmt.Errorf("flow execution timeout")
    }
}
```

### 3. Prompt Processing Process

#### Prompt Loading and Parsing

```go
type PromptProcessor struct {
    promptDir string
    cache     map[string]*ParsedPrompt
    mutex     sync.RWMutex
}

type ParsedPrompt struct {
    Metadata PromptMetadata            `yaml:"metadata"`
    Input    PromptInputSchema         `yaml:"input"`
    Template string                    `yaml:"template"`
    FilePath string
    LoadTime time.Time
}

func (pp *PromptProcessor) LoadPrompt(ctx context.Context, promptName string) (*ParsedPrompt, error) {
    logger.FromContext(ctx).Debug("Loading prompt",
        "prompt_name", promptName,
        "prompt_dir", pp.promptDir,
    )
    
    // Check cache first
    pp.mutex.RLock()
    if cached, exists := pp.cache[promptName]; exists {
        pp.mutex.RUnlock()
        logger.FromContext(ctx).Debug("Prompt loaded from cache",
            "prompt_name", promptName,
            "load_time", cached.LoadTime,
        )
        return cached, nil
    }
    pp.mutex.RUnlock()
    
    // Load from file
    filePath := filepath.Join(pp.promptDir, promptName+".prompt")
    content, err := os.ReadFile(filePath)
    if err != nil {
        logger.FromContext(ctx).Error("Failed to read prompt file",
            "prompt_name", promptName,
            "file_path", filePath,
            "error", err,
        )
        return nil, fmt.Errorf("failed to read prompt file: %w", err)
    }
    
    // Parse prompt content
    parsed, err := pp.parsePromptContent(ctx, string(content), filePath)
    if err != nil {
        logger.FromContext(ctx).Error("Failed to parse prompt content",
            "prompt_name", promptName,
            "error", err,
        )
        return nil, fmt.Errorf("failed to parse prompt: %w", err)
    }
    
    // Cache the parsed prompt
    pp.mutex.Lock()
    pp.cache[promptName] = parsed
    pp.mutex.Unlock()
    
    logger.FromContext(ctx).Info("Prompt loaded and cached successfully",
        "prompt_name", promptName,
        "template_length", len(parsed.Template),
        "input_fields", len(parsed.Input.Schema),
    )
    
    return parsed, nil
}

func (pp *PromptProcessor) parsePromptContent(ctx context.Context, content, filePath string) (*ParsedPrompt, error) {
    lines := strings.Split(content, "\n")
    
    var frontmatterLines []string
    var templateLines []string
    
    inFrontmatter := false
    frontmatterEnded := false
    
    for i, line := range lines {
        trimmed := strings.TrimSpace(line)
        
        if i == 0 && trimmed == "---" {
            inFrontmatter = true
            continue
        }
        
        if inFrontmatter && trimmed == "---" {
            inFrontmatter = false
            frontmatterEnded = true
            continue
        }
        
        if inFrontmatter {
            frontmatterLines = append(frontmatterLines, line)
        } else if frontmatterEnded {
            templateLines = append(templateLines, line)
        }
    }
    
    // Parse YAML frontmatter
    var metadata PromptMetadata
    var input PromptInputSchema
    
    if len(frontmatterLines) > 0 {
        frontmatterContent := strings.Join(frontmatterLines, "\n")
        
        var yamlData map[string]interface{}
        if err := yaml.Unmarshal([]byte(frontmatterContent), &yamlData); err != nil {
            logger.FromContext(ctx).Error("Failed to parse YAML frontmatter",
                "file_path", filePath,
                "error", err,
            )
            return nil, fmt.Errorf("invalid YAML frontmatter: %w", err)
        }
        
        // Extract metadata and input schema
        if metaData, exists := yamlData["metadata"]; exists {
            metaBytes, _ := yaml.Marshal(metaData)
            yaml.Unmarshal(metaBytes, &metadata)
        }
        
        if inputData, exists := yamlData["input"]; exists {
            inputBytes, _ := yaml.Marshal(inputData)
            yaml.Unmarshal(inputBytes, &input)
        }
    }
    
    template := strings.Join(templateLines, "\n")
    template = strings.TrimSpace(template)
    
    parsed := &ParsedPrompt{
        Metadata: metadata,
        Input:    input,
        Template: template,
        FilePath: filePath,
        LoadTime: time.Now(),
    }
    
    logger.FromContext(ctx).Debug("Prompt parsing completed",
        "metadata_fields", len(metadata.Title),
        "input_schema_fields", len(input.Schema),
        "template_length", len(template),
    )
    
    return parsed, nil
}
```

#### Template Rendering Process

```go
func (pp *PromptProcessor) RenderTemplate(ctx context.Context, parsed *ParsedPrompt, args map[string]interface{}) (string, error) {
    logger.FromContext(ctx).Debug("Rendering prompt template",
        "template_length", len(parsed.Template),
        "args_count", len(args),
    )
    
    // Validate required arguments
    if err := pp.validateArguments(ctx, parsed.Input, args); err != nil {
        logger.FromContext(ctx).Error("Argument validation failed",
            "error", err,
            "provided_args", getArgKeys(args),
            "required_args", getRequiredArgs(parsed.Input),
        )
        return "", fmt.Errorf("argument validation failed: %w", err)
    }
    
    // Create template with custom functions
    tmpl, err := template.New("prompt").Funcs(template.FuncMap{
        "upper": strings.ToUpper,
        "lower": strings.ToLower,
        "title": strings.Title,
        "join":  strings.Join,
    }).Parse(parsed.Template)
    
    if err != nil {
        logger.FromContext(ctx).Error("Template parsing failed",
            "error", err,
            "template_length", len(parsed.Template),
        )
        return "", fmt.Errorf("template parsing failed: %w", err)
    }
    
    // Render template
    var rendered bytes.Buffer
    if err := tmpl.Execute(&rendered, args); err != nil {
        logger.FromContext(ctx).Error("Template execution failed",
            "error", err,
            "args", args,
        )
        return "", fmt.Errorf("template execution failed: %w", err)
    }
    
    result := rendered.String()
    
    logger.FromContext(ctx).Info("Template rendered successfully",
        "original_length", len(parsed.Template),
        "rendered_length", len(result),
        "args_used", len(args),
    )
    
    return result, nil
}

func (pp *PromptProcessor) validateArguments(ctx context.Context, schema PromptInputSchema, args map[string]interface{}) error {
    for fieldName, fieldDef := range schema.Schema {
        value, exists := args[fieldName]
        
        if !exists {
            if fieldDef.Required {
                return fmt.Errorf("required argument '%s' is missing", fieldName)
            }
            
            // Use default value if available
            if fieldDef.Default != nil {
                args[fieldName] = fieldDef.Default
                logger.FromContext(ctx).Debug("Using default value",
                    "field", fieldName,
                    "default", fieldDef.Default,
                )
            }
            continue
        }
        
        // Type validation
        if err := pp.validateArgumentType(fieldName, value, fieldDef.Type); err != nil {
            return fmt.Errorf("argument '%s' validation failed: %w", fieldName, err)
        }
    }
    
    return nil
}
```

### 4. AI Service Integration Process

#### AI Request Processing

```go
type AIServiceManager struct {
    genkit    *genkit.Genkit
    models    map[string]ai.Model
    timeout   time.Duration
    retryConf RetryConfiguration
}

func (asm *AIServiceManager) ProcessAIRequest(ctx context.Context, request *AIRequest) (*AIResponse, error) {
    logger.FromContext(ctx).Info("AI request processing started",
        "model", request.Model,
        "message_count", len(request.Messages),
        "has_tools", len(request.Tools) > 0,
    )
    
    // Step 1: Prepare request context
    ctxTimeout, cancel := context.WithTimeout(ctx, asm.timeout)
    defer cancel()
    
    // Step 2: Build generation options
    options := []ai.GenerateOption{
        ai.WithMessages(request.Messages...),
    }
    
    if len(request.Tools) > 0 {
        options = append(options, ai.WithTools(request.Tools...))
        logger.FromContext(ctx).Debug("Tools attached to request",
            "tool_count", len(request.Tools),
        )
    }
    
    if request.Config != nil {
        if request.Config.Temperature != 0 {
            options = append(options, ai.WithConfig(map[string]interface{}{
                "temperature": request.Config.Temperature,
            }))
        }
        if request.Config.MaxTokens != 0 {
            options = append(options, ai.WithConfig(map[string]interface{}{
                "maxOutputTokens": request.Config.MaxTokens,
            }))
        }
    }
    
    // Step 3: Execute with retry logic
    var response *ai.GenerateResponse
    var err error
    
    for attempt := 0; attempt < asm.retryConf.MaxAttempts; attempt++ {
        if attempt > 0 {
            backoff := time.Duration(attempt) * asm.retryConf.BackoffDelay
            logger.FromContext(ctx).Info("Retrying AI request",
                "attempt", attempt+1,
                "backoff_ms", backoff.Milliseconds(),
            )
            time.Sleep(backoff)
        }
        
        response, err = genkit.Generate(ctxTimeout, asm.genkit, options...)
        
        if err == nil {
            break
        }
        
        if ctxTimeout.Err() == context.DeadlineExceeded {
            logger.FromContext(ctx).Warn("AI request timeout",
                "attempt", attempt+1,
                "timeout_duration", asm.timeout,
            )
            break
        }
        
        if !asm.isRetryableError(err) {
            logger.FromContext(ctx).Error("Non-retryable AI error",
                "attempt", attempt+1,
                "error", err,
            )
            break
        }
        
        logger.FromContext(ctx).Warn("Retryable AI error",
            "attempt", attempt+1,
            "error", err,
        )
    }
    
    if err != nil {
        logger.FromContext(ctx).Error("AI request failed after all attempts",
            "total_attempts", asm.retryConf.MaxAttempts,
            "final_error", err,
        )
        return nil, fmt.Errorf("AI request failed: %w", err)
    }
    
    // Step 4: Process response
    aiResponse := &AIResponse{
        Text:     response.Text(),
        Usage:    extractUsageInfo(response),
        Latency:  time.Duration(response.LatencyMs) * time.Millisecond,
        Metadata: extractMetadata(response),
    }
    
    logger.FromContext(ctx).Info("AI request completed successfully",
        "response_length", len(aiResponse.Text),
        "latency_ms", aiResponse.Latency.Milliseconds(),
        "input_tokens", aiResponse.Usage.InputTokens,
        "output_tokens", aiResponse.Usage.OutputTokens,
    )
    
    return aiResponse, nil
}

func (asm *AIServiceManager) isRetryableError(err error) bool {
    errorString := err.Error()
    retryableErrors := []string{
        "rate limit",
        "quota exceeded",
        "service unavailable",
        "internal server error",
        "connection reset",
        "timeout",
    }
    
    for _, retryable := range retryableErrors {
        if strings.Contains(strings.ToLower(errorString), retryable) {
            return true
        }
    }
    
    return false
}
```

### 5. MCP Tool Processing

#### MCP Tool Registration Process

```go
func setupMCPTools(g *genkit.Genkit, db *database.Database) {
    logger.FromContext(context.Background()).Info("Setting up MCP tools")
    
    tools := []struct {
        name        string
        description string
        handler     interface{}
    }{
        {
            name:        "code-review",
            description: "Performs comprehensive code review with hospitality industry standards",
            handler:     createCodeReviewTool(g),
        },
        {
            name:        "menu-generate",
            description: "Generates creative menu items for hospitality businesses",
            handler:     createMenuGenerateTool(g),
        },
        {
            name:        "text-encode",
            description: "Encodes text for various formats and use cases",
            handler:     createTextEncodeTool(g),
        },
        // Additional tools...
    }
    
    for _, tool := range tools {
        genkit.DefineTool(g, tool.name, tool.description, tool.handler)
        logger.FromContext(context.Background()).Info("MCP tool registered",
            "tool_name", tool.name,
            "description_length", len(tool.description),
        )
    }
    
    logger.FromContext(context.Background()).Info("All MCP tools registered successfully",
        "total_tools", len(tools),
    )
}

func createCodeReviewTool(g *genkit.Genkit) func(*ai.ToolContext, CodeReviewInput) (CodeReviewOutput, error) {
    return func(ctx *ai.ToolContext, input CodeReviewInput) (CodeReviewOutput, error) {
        logger.FromContext(ctx.Context).Info("Code review tool execution started",
            "language", input.Language,
            "framework", input.Framework,
            "code_length", len(input.Code),
        )
        
        // Add timeout context
        ctxTimeout, cancel := context.WithTimeout(ctx.Context, 2*time.Minute)
        defer cancel()
        
        // Build review prompt
        prompt := buildCodeReviewPrompt(input)
        
        // Execute AI review
        resp, err := genkit.Generate(ctxTimeout, g,
            ai.WithMessages(ai.NewUserMessage(ai.NewTextPart(prompt))),
        )
        
        if err != nil {
            if ctxTimeout.Err() == context.DeadlineExceeded {
                logger.FromContext(ctx.Context).Warn("Code review timeout")
                return CodeReviewOutput{
                    Output: CodeReviewResult{
                        Score:       5,
                        Issues:      []string{"Review timed out - code may be too complex"},
                        Suggestions: []string{"Consider breaking down into smaller functions"},
                        Compliance:  "Unable to complete review due to timeout",
                    },
                }, nil
            }
            
            logger.FromContext(ctx.Context).Error("Code review failed",
                "error", err,
                "language", input.Language,
            )
            return CodeReviewOutput{}, fmt.Errorf("code review failed: %w", err)
        }
        
        // Parse structured response
        result, err := parseCodeReviewResponse(resp.Text())
        if err != nil {
            logger.FromContext(ctx.Context).Warn("Failed to parse structured response, using fallback",
                "error", err,
            )
            result = &CodeReviewResult{
                Score:       7,
                Issues:      []string{},
                Suggestions: []string{resp.Text()},
                Compliance:  "Review completed with basic analysis",
            }
        }
        
        logger.FromContext(ctx.Context).Info("Code review completed",
            "score", result.Score,
            "issues_count", len(result.Issues),
            "suggestions_count", len(result.Suggestions),
        )
        
        return CodeReviewOutput{Output: *result}, nil
    }
}
```

### 6. Error Handling and Recovery Process

#### Comprehensive Error Handling Pipeline

```go
type ErrorHandler struct {
    logger     *logger.Logger
    fallbacks  map[string]FallbackHandler
    notifier   ErrorNotifier
    metrics    ErrorMetrics
}

func (eh *ErrorHandler) HandleError(ctx context.Context, err error, operation string, metadata map[string]interface{}) error {
    // Classify error
    errorType := eh.classifyError(err)
    
    logger.FromContext(ctx).Error("Error occurred during operation",
        "operation", operation,
        "error_type", errorType,
        "error", err.Error(),
        "metadata", metadata,
    )
    
    // Update metrics
    eh.metrics.RecordError(errorType, operation)
    
    // Check for fallback handler
    if fallback, exists := eh.fallbacks[operation]; exists {
        logger.FromContext(ctx).Info("Attempting fallback recovery",
            "operation", operation,
            "fallback_type", fallback.Type(),
        )
        
        result, fallbackErr := fallback.Handle(ctx, err, metadata)
        if fallbackErr == nil {
            logger.FromContext(ctx).Info("Fallback recovery successful",
                "operation", operation,
                "fallback_result", result,
            )
            return nil
        }
        
        logger.FromContext(ctx).Warn("Fallback recovery failed",
            "operation", operation,
            "fallback_error", fallbackErr,
        )
    }
    
    // Send notification for critical errors
    if eh.isCriticalError(errorType) {
        eh.notifier.NotifyCriticalError(ctx, err, operation, metadata)
        logger.FromContext(ctx).Error("Critical error notification sent",
            "operation", operation,
            "error_type", errorType,
        )
    }
    
    return fmt.Errorf("operation %s failed: %w", operation, err)
}

func (eh *ErrorHandler) classifyError(err error) string {
    errorString := strings.ToLower(err.Error())
    
    classifications := map[string][]string{
        "timeout":     {"timeout", "deadline exceeded", "context canceled"},
        "network":     {"connection refused", "network unreachable", "dns resolution"},
        "auth":        {"unauthorized", "authentication failed", "invalid token"},
        "rate_limit":  {"rate limit", "quota exceeded", "too many requests"},
        "validation":  {"validation failed", "invalid input", "schema error"},
        "ai_service":  {"model error", "generation failed", "ai service"},
        "database":    {"database error", "connection failed", "query failed"},
        "unknown":     {},
    }
    
    for errorType, keywords := range classifications {
        for _, keyword := range keywords {
            if strings.Contains(errorString, keyword) {
                return errorType
            }
        }
    }
    
    return "unknown"
}

func (eh *ErrorHandler) isCriticalError(errorType string) bool {
    criticalTypes := []string{"database", "auth", "ai_service"}
    for _, critical := range criticalTypes {
        if errorType == critical {
            return true
        }
    }
    return false
}
```

### 7. Performance Monitoring Process

#### Performance Metrics Collection

```go
type PerformanceMonitor struct {
    metrics map[string]*OperationMetrics
    mutex   sync.RWMutex
}

type OperationMetrics struct {
    TotalCount      int64
    SuccessCount    int64
    ErrorCount      int64
    TotalLatency    time.Duration
    MinLatency      time.Duration
    MaxLatency      time.Duration
    AverageLatency  time.Duration
    P95Latency      time.Duration
    LastExecution   time.Time
}

func (pm *PerformanceMonitor) RecordOperation(ctx context.Context, operation string, duration time.Duration, success bool) {
    pm.mutex.Lock()
    defer pm.mutex.Unlock()
    
    metrics, exists := pm.metrics[operation]
    if !exists {
        metrics = &OperationMetrics{
            MinLatency: duration,
            MaxLatency: duration,
        }
        pm.metrics[operation] = metrics
    }
    
    // Update counters
    metrics.TotalCount++
    if success {
        metrics.SuccessCount++
    } else {
        metrics.ErrorCount++
    }
    
    // Update latency metrics
    metrics.TotalLatency += duration
    metrics.AverageLatency = metrics.TotalLatency / time.Duration(metrics.TotalCount)
    metrics.LastExecution = time.Now()
    
    if duration < metrics.MinLatency {
        metrics.MinLatency = duration
    }
    if duration > metrics.MaxLatency {
        metrics.MaxLatency = duration
    }
    
    logger.FromContext(ctx).Debug("Operation metrics recorded",
        "operation", operation,
        "duration_ms", duration.Milliseconds(),
        "success", success,
        "total_count", metrics.TotalCount,
        "avg_latency_ms", metrics.AverageLatency.Milliseconds(),
    )
    
    // Log performance alerts
    if duration > 5*time.Second {
        logger.FromContext(ctx).Warn("Slow operation detected",
            "operation", operation,
            "duration_ms", duration.Milliseconds(),
            "threshold_ms", 5000,
        )
    }
    
    if metrics.ErrorCount > 0 && float64(metrics.ErrorCount)/float64(metrics.TotalCount) > 0.1 {
        logger.FromContext(ctx).Warn("High error rate detected",
            "operation", operation,
            "error_rate", float64(metrics.ErrorCount)/float64(metrics.TotalCount),
            "error_count", metrics.ErrorCount,
            "total_count", metrics.TotalCount,
        )
    }
}

func (pm *PerformanceMonitor) GetMetrics(ctx context.Context) map[string]*OperationMetrics {
    pm.mutex.RLock()
    defer pm.mutex.RUnlock()
    
    // Create a copy to avoid race conditions
    result := make(map[string]*OperationMetrics)
    for operation, metrics := range pm.metrics {
        result[operation] = &OperationMetrics{
            TotalCount:     metrics.TotalCount,
            SuccessCount:   metrics.SuccessCount,
            ErrorCount:     metrics.ErrorCount,
            TotalLatency:   metrics.TotalLatency,
            MinLatency:     metrics.MinLatency,
            MaxLatency:     metrics.MaxLatency,
            AverageLatency: metrics.AverageLatency,
            LastExecution:  metrics.LastExecution,
        }
    }
    
    logger.FromContext(ctx).Info("Performance metrics retrieved",
        "operations_count", len(result),
    )
    
    return result
}
```

This comprehensive flow process documentation provides detailed operational procedures, implementation patterns, and monitoring processes for all aspects of the Q-MAW system, ensuring robust and observable operation with proper logging throughout.
