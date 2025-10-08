# Flow Diagrams Documentation for Q-MAW

## Overview

This document provides comprehensive flow diagrams for all AI flows, processes, and system interactions in the Q-MAW (AI-Powered Menu Management System). All flows are documented with proper logging integration using `github.com/firebase/genkit/go/core/logger`.

## AI Flow Categories

### 1. Prompt-Based Flows

These flows use `.prompt` files for template-driven AI interactions with structured input/output handling.

#### Menu Assistant Flow

```mermaid
flowchart TD
    Start([Client Request]) --> Validate[Validate Input]
    Validate --> LoadPrompt[Load menu-assistant.prompt]
    LoadPrompt --> ParseArgs[Parse Arguments]
    ParseArgs --> RenderTemplate[Render Template]
    
    RenderTemplate --> AICall[Google AI API Call]
    AICall --> ProcessResponse[Process AI Response]
    ProcessResponse --> FormatOutput[Format JSON Output]
    FormatOutput --> LogSuccess[Log Success]
    LogSuccess --> End([Return Response])
    
    Validate -->|Invalid| LogError[Log Validation Error]
    AICall -->|Timeout| LogTimeout[Log Timeout Error]
    AICall -->|Error| LogAIError[Log AI Error]
    
    LogError --> ErrorResponse[Return Error Response]
    LogTimeout --> ErrorResponse
    LogAIError --> ErrorResponse
    ErrorResponse --> End
    
    style Start fill:#e1f5fe
    style End fill:#e8f5e8
    style AICall fill:#fff3e0
    style LogSuccess fill:#e8f5e8
    style LogError fill:#ffebee
    style LogTimeout fill:#ffebee
    style LogAIError fill:#ffebee
```

**Implementation Details:**
```go
func (m *PromptBasedFlowManager) menuAssistantFlow(ctx context.Context, input *MenuAssistantInput) (*MenuAssistantOutput, error) {
    logger.FromContext(ctx).Info("Menu assistant flow started",
        "question_length", len(input.Question),
        "has_context", input.Context != "",
    )
    
    // Load and execute prompt
    prompt := genkit.LookupPrompt(m.genkit, "menu-assistant")
    if prompt == nil {
        logger.FromContext(ctx).Error("Prompt not found", "prompt", "menu-assistant")
        return nil, fmt.Errorf("menu-assistant prompt not found")
    }
    
    // Execute with timeout
    ctxTimeout, cancel := context.WithTimeout(ctx, 30*time.Second)
    defer cancel()
    
    resp, err := prompt.Execute(ctxTimeout, ai.WithInput(input))
    if err != nil {
        if ctxTimeout.Err() == context.DeadlineExceeded {
            logger.FromContext(ctx).Warn("Menu assistant flow timeout")
            return &MenuAssistantOutput{
                Answer: "I'm currently experiencing high demand. Please try again in a moment.",
                Source: "timeout-fallback",
            }, nil
        }
        logger.FromContext(ctx).Error("Menu assistant flow failed", "error", err)
        return nil, fmt.Errorf("flow execution failed: %w", err)
    }
    
    output := &MenuAssistantOutput{
        Answer: resp.Text(),
        Source: "Q-MAW Menu Assistant",
    }
    
    logger.FromContext(ctx).Info("Menu assistant flow completed",
        "answer_length", len(output.Answer),
        "execution_time_ms", resp.LatencyMs,
    )
    
    return output, nil
}
```

#### Vision Menu Reader Flow

```mermaid
flowchart TD
    Start([Image Analysis Request]) --> ValidateURL[Validate Image URL]
    ValidateURL --> DownloadImage[Download/Access Image]
    DownloadImage --> LoadPrompt[Load vision-menu-reader.prompt]
    LoadPrompt --> PrepareMultimodal[Prepare Multimodal Input]
    
    PrepareMultimodal --> AIVisionCall[Google AI Vision Call]
    AIVisionCall --> ExtractText[Extract Text Content]
    ExtractText --> ParseMenuItems[Parse Menu Items]
    ParseMenuItems --> StructureData[Structure Menu Data]
    StructureData --> LogVisionSuccess[Log Vision Success]
    LogVisionSuccess --> End([Return Structured Data])
    
    ValidateURL -->|Invalid URL| LogURLError[Log URL Error]
    DownloadImage -->|Download Failed| LogDownloadError[Log Download Error]
    AIVisionCall -->|Vision Error| LogVisionError[Log Vision Error]
    ParseMenuItems -->|Parse Error| LogParseError[Log Parse Error]
    
    LogURLError --> ErrorResponse[Return Error Response]
    LogDownloadError --> ErrorResponse
    LogVisionError --> ErrorResponse
    LogParseError --> ErrorResponse
    ErrorResponse --> End
    
    style Start fill:#e1f5fe
    style End fill:#e8f5e8
    style AIVisionCall fill:#fff3e0
    style LogVisionSuccess fill:#e8f5e8
    style LogURLError fill:#ffebee
    style LogDownloadError fill:#ffebee
    style LogVisionError fill:#ffebee
    style LogParseError fill:#ffebee
```

#### Menu Item Generator Flow

```mermaid
flowchart TD
    Start([Generate Menu Item]) --> ValidateTheme[Validate Theme & Category]
    ValidateTheme --> LoadPrompt[Load menu-item-generator.prompt]
    LoadPrompt --> BuildContext[Build Generation Context]
    BuildContext --> AIGenerate[AI Generation Call]
    
    AIGenerate --> ParseStructured[Parse Structured Output]
    ParseStructured --> ValidateMenuItem[Validate Menu Item]
    ValidateMenuItem --> EnhanceMetadata[Enhance with Metadata]
    EnhanceMetadata --> LogGenSuccess[Log Generation Success]
    LogGenSuccess --> End([Return Menu Item])
    
    ValidateTheme -->|Invalid| LogThemeError[Log Theme Error]
    AIGenerate -->|Generation Failed| LogGenError[Log Generation Error]
    ParseStructured -->|Parse Failed| LogStructError[Log Structure Error]
    ValidateMenuItem -->|Invalid Item| LogItemError[Log Item Error]
    
    LogThemeError --> ErrorResponse[Return Error Response]
    LogGenError --> ErrorResponse
    LogStructError --> ErrorResponse
    LogItemError --> ErrorResponse
    ErrorResponse --> End
    
    style Start fill:#e1f5fe
    style End fill:#e8f5e8
    style AIGenerate fill:#fff3e0
    style LogGenSuccess fill:#e8f5e8
```

### 2. Workflow Flows

These flows provide development and operational workflow assistance.

#### Code Review Flow

```mermaid
flowchart TD
    Start([Code Review Request]) --> ValidateCode[Validate Code Input]
    ValidateCode --> DetectLanguage[Detect Programming Language]
    DetectLanguage --> LoadStandards[Load Coding Standards]
    LoadStandards --> AnalyzeCode[Analyze Code Quality]
    
    AnalyzeCode --> CheckCompliance[Check Compliance]
    CheckCompliance --> GenerateReport[Generate Review Report]
    GenerateReport --> CalculateScore[Calculate Quality Score]
    CalculateScore --> FormatOutput[Format Review Output]
    FormatOutput --> LogReviewSuccess[Log Review Success]
    LogReviewSuccess --> End([Return Code Review])
    
    ValidateCode -->|Invalid Code| LogCodeError[Log Code Error]
    DetectLanguage -->|Unknown Language| LogLangError[Log Language Error]
    AnalyzeCode -->|Analysis Failed| LogAnalysisError[Log Analysis Error]
    
    LogCodeError --> ErrorResponse[Return Error Response]
    LogLangError --> ErrorResponse
    LogAnalysisError --> ErrorResponse
    ErrorResponse --> End
    
    style Start fill:#e1f5fe
    style End fill:#e8f5e8
    style AnalyzeCode fill:#fff3e0
    style LogReviewSuccess fill:#e8f5e8
```

**Code Review Flow Implementation:**
```go
func (w *WorkflowFlowManager) codeReviewFlow(ctx context.Context, input *CodeReviewInput) (*CodeReviewOutput, error) {
    logger.FromContext(ctx).Info("Code review flow started",
        "language", input.Language,
        "framework", input.Framework,
        "code_length", len(input.Code),
    )
    
    // Validate input
    if err := validateCodeInput(input); err != nil {
        logger.FromContext(ctx).Error("Code review input validation failed", "error", err)
        return nil, fmt.Errorf("invalid input: %w", err)
    }
    
    // Build review prompt
    prompt := buildCodeReviewPrompt(input)
    
    // Execute AI review with timeout
    ctxTimeout, cancel := context.WithTimeout(ctx, 2*time.Minute)
    defer cancel()
    
    resp, err := genkit.Generate(ctxTimeout, w.genkit,
        ai.WithMessages(ai.NewUserMessage(ai.NewTextPart(prompt))),
    )
    
    if err != nil {
        if ctxTimeout.Err() == context.DeadlineExceeded {
            logger.FromContext(ctx).Warn("Code review timeout")
            return &CodeReviewOutput{
                Output: CodeReviewResult{
                    Score:      5,
                    Issues:     []string{"Review timed out - code may be too complex"},
                    Suggestions: []string{"Consider breaking down into smaller functions"},
                    Compliance: "Unable to complete review due to timeout",
                },
            }, nil
        }
        logger.FromContext(ctx).Error("Code review failed", "error", err)
        return nil, fmt.Errorf("review failed: %w", err)
    }
    
    // Parse structured response
    result, err := parseCodeReviewResponse(resp.Text())
    if err != nil {
        logger.FromContext(ctx).Warn("Failed to parse structured response", "error", err)
        // Fallback to text response
        result = &CodeReviewResult{
            Score:      7,
            Issues:     []string{},
            Suggestions: []string{resp.Text()},
            Compliance: "Review completed with basic analysis",
        }
    }
    
    logger.FromContext(ctx).Info("Code review completed",
        "score", result.Score,
        "issues_count", len(result.Issues),
        "suggestions_count", len(result.Suggestions),
    )
    
    return &CodeReviewOutput{Output: *result}, nil
}
```

#### Development Workflow Flow

```mermaid
flowchart TD
    Start([Workflow Request]) --> ParseTask[Parse Task Description]
    ParseTask --> IdentifyType[Identify Project Type]
    IdentifyType --> LoadTemplates[Load Workflow Templates]
    LoadTemplates --> GenerateSteps[Generate Action Steps]
    
    GenerateSteps --> CreateChecklist[Create Task Checklist]
    CreateChecklist --> GenerateCommands[Generate CLI Commands]
    GenerateCommands --> AddTestingGuidance[Add Testing Guidance]
    AddTestingGuidance --> FormatWorkflow[Format Workflow Output]
    FormatWorkflow --> LogWorkflowSuccess[Log Workflow Success]
    LogWorkflowSuccess --> End([Return Workflow])
    
    ParseTask -->|Parse Failed| LogParseError[Log Parse Error]
    IdentifyType -->|Unknown Type| LogTypeError[Log Type Error]
    GenerateSteps -->|Generation Failed| LogStepError[Log Step Error]
    
    LogParseError --> ErrorResponse[Return Error Response]
    LogTypeError --> ErrorResponse
    LogStepError --> ErrorResponse
    ErrorResponse --> End
    
    style Start fill:#e1f5fe
    style End fill:#e8f5e8
    style GenerateSteps fill:#fff3e0
    style LogWorkflowSuccess fill:#e8f5e8
```

#### Testing Standards Flow

```mermaid
flowchart TD
    Start([Testing Request]) --> AnalyzeComponent[Analyze Component]
    AnalyzeComponent --> DetermineTestType[Determine Test Type]
    DetermineTestType --> LoadTestTemplates[Load Test Templates]
    LoadTestTemplates --> GenerateTestPlan[Generate Test Plan]
    
    GenerateTestPlan --> CreateTestCases[Create Test Cases]
    CreateTestCases --> GenerateCommands[Generate Test Commands]
    GenerateCommands --> AddCoverage[Add Coverage Requirements]
    AddCoverage --> FormatTestOutput[Format Test Output]
    FormatTestOutput --> LogTestSuccess[Log Test Success]
    LogTestSuccess --> End([Return Test Plan])
    
    AnalyzeComponent -->|Analysis Failed| LogAnalysisError[Log Analysis Error]
    DetermineTestType -->|Unknown Type| LogTestTypeError[Log Test Type Error]
    GenerateTestPlan -->|Generation Failed| LogPlanError[Log Plan Error]
    
    LogAnalysisError --> ErrorResponse[Return Error Response]
    LogTestTypeError --> ErrorResponse
    LogPlanError --> ErrorResponse
    ErrorResponse --> End
    
    style Start fill:#e1f5fe
    style End fill:#e8f5e8
    style GenerateTestPlan fill:#fff3e0
    style LogTestSuccess fill:#e8f5e8
```

### 3. TTS and Advanced Flows

These flows handle multimodal, streaming, and structured generation.

#### Generate Multimodal Flow

```mermaid
flowchart TD
    Start([Multimodal Request]) --> ValidateInputs[Validate Image & Text]
    ValidateInputs --> ProcessImage[Process Image Input]
    ProcessImage --> PreparePrompt[Prepare Multimodal Prompt]
    PreparePrompt --> AIMultimodal[AI Multimodal Call]
    
    AIMultimodal --> ProcessResponse[Process Combined Response]
    ProcessResponse --> FormatMultimodal[Format Multimodal Output]
    FormatMultimodal --> LogMultimodalSuccess[Log Multimodal Success]
    LogMultimodalSuccess --> End([Return Multimodal Result])
    
    ValidateInputs -->|Invalid| LogInputError[Log Input Error]
    ProcessImage -->|Process Failed| LogImageError[Log Image Error]
    AIMultimodal -->|AI Failed| LogAIError[Log AI Error]
    
    LogInputError --> ErrorResponse[Return Error Response]
    LogImageError --> ErrorResponse
    LogAIError --> ErrorResponse
    ErrorResponse --> End
    
    style Start fill:#e1f5fe
    style End fill:#e8f5e8
    style AIMultimodal fill:#fff3e0
    style LogMultimodalSuccess fill:#e8f5e8
```

#### Generate Streaming Flow

```mermaid
flowchart TD
    Start([Streaming Request]) --> SetupStream[Setup Stream Connection]
    SetupStream --> ValidatePrompt[Validate Stream Prompt]
    ValidatePrompt --> InitializeAI[Initialize AI Streaming]
    InitializeAI --> StartStream[Start AI Stream]
    
    StartStream --> StreamLoop{Stream Active?}
    StreamLoop -->|Yes| ReceiveChunk[Receive AI Chunk]
    ReceiveChunk --> ProcessChunk[Process Chunk]
    ProcessChunk --> SendToClient[Send to Client]
    SendToClient --> LogChunk[Log Chunk Sent]
    LogChunk --> StreamLoop
    
    StreamLoop -->|No| CompleteStream[Complete Stream]
    CompleteStream --> LogStreamSuccess[Log Stream Success]
    LogStreamSuccess --> End([Close Stream])
    
    SetupStream -->|Setup Failed| LogSetupError[Log Setup Error]
    InitializeAI -->|Init Failed| LogInitError[Log Init Error]
    ReceiveChunk -->|Receive Failed| LogReceiveError[Log Receive Error]
    
    LogSetupError --> ErrorResponse[Return Error Response]
    LogInitError --> ErrorResponse
    LogReceiveError --> CompleteStream
    ErrorResponse --> End
    
    style Start fill:#e1f5fe
    style End fill:#e8f5e8
    style StartStream fill:#fff3e0
    style LogStreamSuccess fill:#e8f5e8
```

#### Generate Structured Flow

```mermaid
flowchart TD
    Start([Structured Request]) --> ValidateSchema[Validate Output Schema]
    ValidateSchema --> PrepareStructuredPrompt[Prepare Structured Prompt]
    PrepareStructuredPrompt --> AIStructured[AI Structured Call]
    AIStructured --> ParseJSON[Parse JSON Response]
    
    ParseJSON --> ValidateOutput[Validate Against Schema]
    ValidateOutput --> EnrichStructure[Enrich Structure]
    EnrichStructure --> FormatStructured[Format Final Output]
    FormatStructured --> LogStructuredSuccess[Log Structured Success]
    LogStructuredSuccess --> End([Return Structured Data])
    
    ValidateSchema -->|Invalid Schema| LogSchemaError[Log Schema Error]
    AIStructured -->|AI Failed| LogAIError[Log AI Error]
    ParseJSON -->|Parse Failed| LogParseError[Log Parse Error]
    ValidateOutput -->|Validation Failed| LogValidationError[Log Validation Error]
    
    LogSchemaError --> ErrorResponse[Return Error Response]
    LogAIError --> ErrorResponse
    LogParseError --> ErrorResponse
    LogValidationError --> ErrorResponse
    ErrorResponse --> End
    
    style Start fill:#e1f5fe
    style End fill:#e8f5e8
    style AIStructured fill:#fff3e0
    style LogStructuredSuccess fill:#e8f5e8
```

## MCP Flow Diagrams

### 1. MCP Tool Execution Flow

```mermaid
sequenceDiagram
    participant Client as MCP Client
    participant Server as MCP Server
    participant Handler as Tool Handler
    participant AI as AI Service
    participant Logger as Logger System
    
    Note over Client,Logger: Tool Discovery
    Client->>Server: tools/list
    Server->>Logger: Info("Tools list requested")
    Server-->>Client: Available tools
    
    Note over Client,Logger: Tool Execution
    Client->>Server: tools/call {name, args}
    Server->>Logger: Info("Tool execution started", "tool", name)
    Server->>Handler: Execute(ctx, args)
    
    Handler->>Handler: Validate arguments
    Handler->>Logger: Debug("Arguments validated")
    
    Handler->>AI: Process with timeout
    AI->>Logger: Debug("AI processing started")
    
    alt Success Path
        AI-->>Handler: Success result
        Handler->>Logger: Info("Tool completed", "duration", ms)
        Handler-->>Server: Tool result
        Server-->>Client: JSON-RPC success
    else Timeout Path
        AI-->>Handler: Timeout
        Handler->>Logger: Warn("Tool timeout", "tool", name)
        Handler-->>Server: Timeout error
        Server-->>Client: JSON-RPC timeout error
    else Error Path
        AI-->>Handler: Processing error
        Handler->>Logger: Error("Tool failed", "error", err)
        Handler-->>Server: Error result
        Server-->>Client: JSON-RPC error
    end
```

### 2. MCP Prompt Tools Flow

```mermaid
flowchart TD
    Start([MCP Prompt Request]) --> ValidatePromptName[Validate Prompt Name]
    ValidatePromptName --> CheckPromptType{Prompt Tool Type}
    
    CheckPromptType -->|prompts/list| ListPrompts[List Available Prompts]
    CheckPromptType -->|prompts/get| GetPrompt[Get Specific Prompt]
    
    ListPrompts --> ScanPromptDir[Scan Prompt Directory]
    ScanPromptDir --> ParsePromptFiles[Parse .prompt Files]
    ParsePromptFiles --> BuildPromptList[Build Prompt List]
    BuildPromptList --> LogListSuccess[Log List Success]
    LogListSuccess --> ReturnList[Return Prompt List]
    
    GetPrompt --> LookupPrompt[Lookup Prompt in Genkit]
    LookupPrompt --> ValidateArgs[Validate Arguments]
    ValidateArgs --> ExecutePrompt[Execute Prompt]
    ExecutePrompt --> ProcessPromptResult[Process Result]
    ProcessPromptResult --> LogExecSuccess[Log Execution Success]
    LogExecSuccess --> ReturnResult[Return Prompt Result]
    
    ValidatePromptName -->|Invalid| LogNameError[Log Name Error]
    LookupPrompt -->|Not Found| LogNotFoundError[Log Not Found Error]
    ExecutePrompt -->|Timeout| LogTimeoutError[Log Timeout Error]
    ExecutePrompt -->|Error| LogExecError[Log Execution Error]
    
    LogNameError --> ErrorResponse[Return Error Response]
    LogNotFoundError --> ErrorResponse
    LogTimeoutError --> ErrorResponse
    LogExecError --> ErrorResponse
    
    ReturnList --> End([Complete])
    ReturnResult --> End
    ErrorResponse --> End
    
    style Start fill:#e1f5fe
    style End fill:#e8f5e8
    style ExecutePrompt fill:#fff3e0
    style LogListSuccess fill:#e8f5e8
    style LogExecSuccess fill:#e8f5e8
```

### 3. MCP Self-Host Flow

```mermaid
sequenceDiagram
    participant SelfHost as Self-Host Main
    participant Server as MCP Server Process
    participant Client as MCP Client Process
    participant Logger as Logger System
    
    Note over SelfHost,Logger: Server Startup
    SelfHost->>Server: Start MCP server process
    Server->>Logger: Info("MCP server starting")
    Server->>Server: Define tools and resources
    Server->>Logger: Info("Tools registered", "count", count)
    Server-->>SelfHost: Server ready
    
    Note over SelfHost,Logger: Client Connection
    SelfHost->>Client: Start MCP client
    Client->>Logger: Info("MCP client connecting")
    Client->>Server: Connect via stdio
    Server->>Logger: Info("Client connected")
    Server-->>Client: Connection established
    
    Note over SelfHost,Logger: Resource Discovery
    Client->>Server: Get resources
    Server->>Logger: Debug("Resources requested")
    Server-->>Client: Available resources
    Client->>Logger: Info("Resources discovered", "count", count)
    
    Note over SelfHost,Logger: Tool Discovery
    Client->>Server: Get tools
    Server->>Logger: Debug("Tools requested")
    Server-->>Client: Available tools
    Client->>Logger: Info("Tools discovered", "count", count)
    
    Note over SelfHost,Logger: Demo Execution
    Client->>Server: Use resource in generation
    Server->>Logger: Info("Resource accessed")
    Server-->>Client: Resource content
    
    Client->>Server: Call tool
    Server->>Logger: Info("Tool executed")
    Server-->>Client: Tool result
    
    Client->>Logger: Info("Demo completed successfully")
```

## Error Handling Flows

### 1. Timeout Handling Flow

```mermaid
flowchart TD
    Start([AI Operation Start]) --> SetTimeout[Set Context Timeout]
    SetTimeout --> StartOperation[Start AI Operation]
    StartOperation --> WaitForResult{Wait for Result}
    
    WaitForResult -->|Result Received| ProcessResult[Process Result]
    WaitForResult -->|Timeout Reached| HandleTimeout[Handle Timeout]
    
    ProcessResult --> LogSuccess[Log Success]
    LogSuccess --> ReturnResult[Return Result]
    
    HandleTimeout --> LogTimeout[Log Timeout Warning]
    LogTimeout --> CheckFallback{Fallback Available?}
    
    CheckFallback -->|Yes| UseFallback[Use Fallback Response]
    CheckFallback -->|No| ReturnTimeout[Return Timeout Error]
    
    UseFallback --> LogFallback[Log Fallback Used]
    LogFallback --> ReturnFallback[Return Fallback Result]
    
    ReturnResult --> End([Complete])
    ReturnTimeout --> End
    ReturnFallback --> End
    
    style Start fill:#e1f5fe
    style End fill:#e8f5e8
    style HandleTimeout fill:#fff3e0
    style LogTimeout fill:#ffecb3
    style LogFallback fill:#ffecb3
```

### 2. Error Recovery Flow

```mermaid
flowchart TD
    Start([Operation Failed]) --> ClassifyError{Error Type}
    
    ClassifyError -->|Network Error| NetworkRecovery[Network Recovery]
    ClassifyError -->|Rate Limit| RateLimitRecovery[Rate Limit Recovery]
    ClassifyError -->|Auth Error| AuthRecovery[Auth Recovery]
    ClassifyError -->|Unknown Error| GenericRecovery[Generic Recovery]
    
    NetworkRecovery --> RetryWithBackoff[Retry with Exponential Backoff]
    RateLimitRecovery --> WaitAndRetry[Wait and Retry]
    AuthRecovery --> RefreshAuth[Refresh Authentication]
    GenericRecovery --> LogError[Log Error Details]
    
    RetryWithBackoff --> CheckRetryCount{Retry Count < Max?}
    WaitAndRetry --> CheckRetryCount
    RefreshAuth --> CheckRetryCount
    LogError --> CheckRetryCount
    
    CheckRetryCount -->|Yes| RetryOperation[Retry Operation]
    CheckRetryCount -->|No| FinalFailure[Final Failure]
    
    RetryOperation --> OperationResult{Operation Result}
    OperationResult -->|Success| LogRecovery[Log Recovery Success]
    OperationResult -->|Failed| ClassifyError
    
    LogRecovery --> End([Recovery Complete])
    FinalFailure --> LogFinalError[Log Final Error]
    LogFinalError --> End
    
    style Start fill:#ffebee
    style End fill:#e8f5e8
    style LogRecovery fill:#e8f5e8
    style LogFinalError fill:#ffebee
```

## Logging Integration Patterns

### 1. Structured Logging Flow

```go
// Logging pattern used throughout all flows
func executeFlowWithLogging(ctx context.Context, flowName string, operation func() (interface{}, error)) (interface{}, error) {
    startTime := time.Now()
    
    logger.FromContext(ctx).Info("Flow execution started",
        "flow_name", flowName,
        "timestamp", startTime,
    )
    
    defer func() {
        duration := time.Since(startTime)
        logger.FromContext(ctx).Info("Flow execution completed",
            "flow_name", flowName,
            "duration_ms", duration.Milliseconds(),
        )
    }()
    
    result, err := operation()
    if err != nil {
        logger.FromContext(ctx).Error("Flow execution failed",
            "flow_name", flowName,
            "error", err,
            "duration_ms", time.Since(startTime).Milliseconds(),
        )
        return nil, fmt.Errorf("flow %s failed: %w", flowName, err)
    }
    
    logger.FromContext(ctx).Info("Flow execution successful",
        "flow_name", flowName,
        "result_type", reflect.TypeOf(result).String(),
    )
    
    return result, nil
}
```

### 2. Context Propagation Flow

```mermaid
flowchart LR
    HTTPRequest[HTTP Request] --> RequestContext[Request Context]
    RequestContext --> FlowContext[Flow Context]
    FlowContext --> AIContext[AI Context]
    AIContext --> DatabaseContext[Database Context]
    
    RequestContext --> RequestID[Request ID]
    FlowContext --> FlowMetadata[Flow Metadata]
    AIContext --> AIMetadata[AI Metadata]
    DatabaseContext --> DBMetadata[DB Metadata]
    
    RequestID --> Logger1[Logger Instance]
    FlowMetadata --> Logger2[Logger Instance]
    AIMetadata --> Logger3[Logger Instance]
    DBMetadata --> Logger4[Logger Instance]
    
    Logger1 --> StructuredLog[Structured Log Output]
    Logger2 --> StructuredLog
    Logger3 --> StructuredLog
    Logger4 --> StructuredLog
    
    style StructuredLog fill:#e8f5e8
```

This comprehensive flow diagrams documentation provides detailed visual representations of all system processes, error handling patterns, and logging integration throughout the Q-MAW application.
