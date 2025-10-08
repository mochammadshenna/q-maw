# Data Lineage Documentation for Q-MAW

## Overview

This document provides comprehensive data lineage tracking for the Q-MAW (AI-Powered Menu Management System). It maps data flows from source to destination, transformation processes, and dependencies across all system components, with proper logging using `github.com/firebase/genkit/go/core/logger`.

## Data Sources and Destinations

### 1. Primary Data Sources

#### Configuration Data
```
Source: Environment Variables + Config Files
├── GEMINI_API_KEY → AI Service Authentication
├── DATABASE_CONNECTION_STRING → Database Connection
├── SERVER_HOST/PORT → HTTP Server Configuration
├── GENKIT_ENV → Environment Settings
└── MCP Server Configurations → External Tool Integration
```

#### Prompt Templates
```
Source: prompts/*.prompt files
├── menu-assistant.prompt → Menu recommendation flows
├── menu-item-generator.prompt → Menu creation flows
├── vision-menu-reader.prompt → Image analysis flows
└── Custom prompts → Domain-specific flows
```

#### User Input Data
```
Source: HTTP Requests / MCP Calls
├── Flow execution parameters
├── Menu queries and context
├── Image URLs for vision processing
├── Code review requests
└── Tool execution arguments
```

#### External AI Services
```
Source: Google AI APIs
├── Gemini 2.0 Flash responses
├── Text embeddings
├── Vision processing results
└── Streaming generation data
```

### 2. Data Destinations

#### Database Storage
```
Destination: PostgreSQL with pgvector
├── Embeddings table → Vector storage for RAG
├── Chat history → Conversation persistence
├── Menu items → Structured menu data
└── Audit logs → System activity tracking
```

#### File System Storage
```
Destination: Local/Cloud File System
├── Generated audio files → TTS output
├── Cached responses → Performance optimization
├── Log files → System monitoring
└── Temporary processing files → Workflow data
```

#### Client Responses
```
Destination: API Clients
├── HTTP JSON responses → Web/mobile applications
├── MCP tool responses → MCP clients
├── Streaming responses → Real-time interfaces
└── Error responses → Client error handling
```

## Data Flow Diagrams

### 1. Complete Data Lineage Flow

```mermaid
graph TD
    subgraph "Data Sources"
        ENV[Environment Variables]
        PROMPTS[Prompt Files]
        HTTP[HTTP Requests]
        MCP[MCP Requests]
        EXTERNAL[External APIs]
    end
    
    subgraph "Data Ingestion Layer"
        CONFIG[Configuration Loader]
        PARSER[Prompt Parser]
        VALIDATOR[Input Validator]
        AUTH[Authentication]
    end
    
    subgraph "Data Processing Layer"
        FLOW[Flow Processor]
        AI[AI Engine]
        VECTOR[Vector Engine]
        CACHE[Cache Engine]
    end
    
    subgraph "Data Transformation Layer"
        PROMPT_RENDER[Prompt Renderer]
        RESPONSE_FORMAT[Response Formatter]
        EMBEDDING_GEN[Embedding Generator]
        STRUCT_GEN[Structure Generator]
    end
    
    subgraph "Data Storage Layer"
        DB[(PostgreSQL)]
        VECTOR_STORE[(Vector Store)]
        FILE_SYS[File System]
        MEMORY[In-Memory Cache]
    end
    
    subgraph "Data Output Layer"
        HTTP_RESP[HTTP Responses]
        MCP_RESP[MCP Responses]
        STREAM[Streaming Output]
        FILES[Generated Files]
    end
    
    ENV --> CONFIG
    PROMPTS --> PARSER
    HTTP --> VALIDATOR
    MCP --> VALIDATOR
    EXTERNAL --> AI
    
    CONFIG --> FLOW
    PARSER --> PROMPT_RENDER
    VALIDATOR --> FLOW
    
    FLOW --> AI
    AI --> VECTOR
    AI --> CACHE
    
    PROMPT_RENDER --> AI
    AI --> RESPONSE_FORMAT
    AI --> EMBEDDING_GEN
    AI --> STRUCT_GEN
    
    EMBEDDING_GEN --> VECTOR_STORE
    STRUCT_GEN --> DB
    CACHE --> MEMORY
    FILES --> FILE_SYS
    
    RESPONSE_FORMAT --> HTTP_RESP
    RESPONSE_FORMAT --> MCP_RESP
    AI --> STREAM
    STRUCT_GEN --> FILES
```

### 2. Request Processing Data Flow

```mermaid
sequenceDiagram
    participant Client
    participant Server
    participant Flow
    participant AI
    participant DB
    participant Logger
    
    Note over Client,Logger: Data Ingestion
    Client->>Server: HTTP Request with payload
    Server->>Logger: Info("Request received", "endpoint", path)
    Server->>Server: Validate input schema
    Server->>Logger: Debug("Input validated", "data", sanitized)
    
    Note over Client,Logger: Data Processing
    Server->>Flow: Execute flow with input
    Flow->>Logger: Info("Flow started", "flow", name, "input_size", size)
    Flow->>AI: Process with AI service
    AI->>Logger: Debug("AI processing", "model", model, "tokens", count)
    
    Note over Client,Logger: Data Transformation
    AI->>AI: Generate response
    AI->>Logger: Info("AI completed", "latency_ms", duration)
    AI-->>Flow: Processed result
    Flow->>Flow: Transform output format
    Flow->>Logger: Debug("Output transformed", "format", type)
    
    Note over Client,Logger: Data Persistence
    Flow->>DB: Store result (optional)
    DB->>Logger: Debug("Data stored", "table", table, "id", id)
    DB-->>Flow: Storage confirmation
    
    Note over Client,Logger: Data Response
    Flow-->>Server: Formatted response
    Server->>Logger: Info("Request completed", "status", 200, "duration_ms", total)
    Server-->>Client: JSON response
```

### 3. MCP Data Flow

```mermaid
flowchart TD
    subgraph "MCP Client Data"
        CLIENT_REQ[Client Request]
        TOOL_ARGS[Tool Arguments]
        AUTH_DATA[Authentication Data]
    end
    
    subgraph "MCP Server Processing"
        VALIDATE[Argument Validation]
        ROUTE[Tool Routing]
        EXECUTE[Tool Execution]
        LOG[Logging & Metrics]
    end
    
    subgraph "AI Processing Pipeline"
        PROMPT_BUILD[Prompt Construction]
        AI_CALL[AI API Call]
        RESULT_PROC[Result Processing]
        TIMEOUT[Timeout Handling]
    end
    
    subgraph "Data Outputs"
        SUCCESS_RESP[Success Response]
        ERROR_RESP[Error Response]
        AUDIT_LOG[Audit Logs]
        METRICS[Performance Metrics]
    end
    
    CLIENT_REQ --> VALIDATE
    TOOL_ARGS --> VALIDATE
    AUTH_DATA --> VALIDATE
    
    VALIDATE --> ROUTE
    ROUTE --> EXECUTE
    EXECUTE --> LOG
    
    EXECUTE --> PROMPT_BUILD
    PROMPT_BUILD --> AI_CALL
    AI_CALL --> RESULT_PROC
    AI_CALL --> TIMEOUT
    
    RESULT_PROC --> SUCCESS_RESP
    TIMEOUT --> ERROR_RESP
    LOG --> AUDIT_LOG
    LOG --> METRICS
```

## Data Transformation Processes

### 1. Prompt Template Processing

```yaml
# Input Data Structure
Prompt File (.prompt):
  metadata:
    title: "Menu Assistant"
    description: "Provides menu recommendations"
  input:
    schema:
      question: string (required)
      context: string (optional)
  template: |
    You are a helpful menu assistant for {{context}}.
    Question: {{question}}
    
# Transformation Process
Step 1: YAML Parsing
  - Extract metadata section
  - Parse input schema
  - Extract template content
  - Log: "Prompt parsed successfully"

Step 2: Schema Validation
  - Validate required fields
  - Type checking for parameters
  - Default value assignment
  - Log: "Schema validated", "fields", fieldCount

Step 3: Template Rendering
  - Replace template variables
  - Escape special characters
  - Build final prompt
  - Log: "Template rendered", "length", promptLength

# Output Data Structure
Rendered Prompt:
  text: "You are a helpful menu assistant for Italian restaurant. Question: What are your best appetizers?"
  metadata:
    original_template: "menu-assistant"
    render_time: "2025-01-05T10:30:00Z"
    input_tokens: 15
```

### 2. AI Response Processing

```go
// Input from AI Service
type AIResponse struct {
    Text     string                 `json:"text"`
    Metadata map[string]interface{} `json:"metadata"`
    Usage    TokenUsage             `json:"usage"`
    Latency  time.Duration          `json:"latency"`
}

// Transformation Pipeline
func processAIResponse(ctx context.Context, response *AIResponse) (*ProcessedResponse, error) {
    logger.FromContext(ctx).Debug("Processing AI response",
        "text_length", len(response.Text),
        "latency_ms", response.Latency.Milliseconds(),
    )
    
    // Step 1: Content Validation
    if err := validateContent(response.Text); err != nil {
        logger.FromContext(ctx).Warn("Content validation failed", "error", err)
        return nil, fmt.Errorf("invalid content: %w", err)
    }
    
    // Step 2: Structure Extraction
    structured, err := extractStructure(response.Text)
    if err != nil {
        logger.FromContext(ctx).Debug("No structure found, using plain text")
        structured = map[string]interface{}{"text": response.Text}
    }
    
    // Step 3: Metadata Enhancement
    metadata := enhanceMetadata(response.Metadata, response.Usage)
    
    // Step 4: Response Formatting
    processed := &ProcessedResponse{
        Content:   structured,
        Metadata:  metadata,
        Timestamp: time.Now(),
        Source:    "ai-processing",
    }
    
    logger.FromContext(ctx).Info("AI response processed successfully",
        "output_type", reflect.TypeOf(structured).String(),
        "metadata_fields", len(metadata),
    )
    
    return processed, nil
}

// Output Structure
type ProcessedResponse struct {
    Content   interface{}            `json:"content"`
    Metadata  map[string]interface{} `json:"metadata"`
    Timestamp time.Time              `json:"timestamp"`
    Source    string                 `json:"source"`
}
```

### 3. Vector Embedding Pipeline

```mermaid
flowchart LR
    subgraph "Input Data"
        TEXT[Text Content]
        METADATA[Content Metadata]
        CONTEXT[Context Information]
    end
    
    subgraph "Preprocessing"
        CLEAN[Text Cleaning]
        CHUNK[Text Chunking]
        NORMALIZE[Normalization]
    end
    
    subgraph "Embedding Generation"
        EMBED_API[Embedding API Call]
        VECTOR_GEN[Vector Generation]
        QUALITY_CHECK[Quality Validation]
    end
    
    subgraph "Storage Processing"
        VECTOR_PREP[Vector Preparation]
        INDEX_UPDATE[Index Update]
        METADATA_STORE[Metadata Storage]
    end
    
    subgraph "Output Data"
        VECTOR_DB[(Vector Database)]
        SEARCH_INDEX[Search Index]
        AUDIT_LOG[Processing Logs]
    end
    
    TEXT --> CLEAN
    METADATA --> NORMALIZE
    CONTEXT --> NORMALIZE
    
    CLEAN --> CHUNK
    CHUNK --> EMBED_API
    NORMALIZE --> EMBED_API
    
    EMBED_API --> VECTOR_GEN
    VECTOR_GEN --> QUALITY_CHECK
    
    QUALITY_CHECK --> VECTOR_PREP
    VECTOR_PREP --> INDEX_UPDATE
    VECTOR_PREP --> METADATA_STORE
    
    INDEX_UPDATE --> VECTOR_DB
    METADATA_STORE --> VECTOR_DB
    INDEX_UPDATE --> SEARCH_INDEX
    VECTOR_GEN --> AUDIT_LOG
```

## Data Quality and Validation

### 1. Input Validation Pipeline

```go
// Validation Chain
type ValidationChain struct {
    validators []Validator
    logger     *logger.Logger
}

func (vc *ValidationChain) Validate(ctx context.Context, data interface{}) error {
    for i, validator := range vc.validators {
        start := time.Now()
        
        if err := validator.Validate(ctx, data); err != nil {
            logger.FromContext(ctx).Error("Validation failed",
                "validator", validator.Name(),
                "step", i+1,
                "error", err,
                "data_type", reflect.TypeOf(data).String(),
            )
            return fmt.Errorf("validation step %d failed: %w", i+1, err)
        }
        
        duration := time.Since(start)
        logger.FromContext(ctx).Debug("Validation step completed",
            "validator", validator.Name(),
            "step", i+1,
            "duration_ms", duration.Milliseconds(),
        )
    }
    
    logger.FromContext(ctx).Info("All validations passed",
        "total_steps", len(vc.validators),
        "data_type", reflect.TypeOf(data).String(),
    )
    
    return nil
}

// Specific Validators
type SchemaValidator struct {
    schema map[string]interface{}
}

func (sv *SchemaValidator) Validate(ctx context.Context, data interface{}) error {
    // JSON Schema validation logic
    if err := jsonschema.Validate(sv.schema, data); err != nil {
        return fmt.Errorf("schema validation failed: %w", err)
    }
    
    logger.FromContext(ctx).Debug("Schema validation passed",
        "schema_fields", len(sv.schema),
    )
    
    return nil
}

type ContentValidator struct {
    maxLength int
    allowedTypes []string
}

func (cv *ContentValidator) Validate(ctx context.Context, data interface{}) error {
    // Content-specific validation
    content, ok := data.(string)
    if !ok {
        return fmt.Errorf("expected string content, got %T", data)
    }
    
    if len(content) > cv.maxLength {
        logger.FromContext(ctx).Warn("Content length exceeded",
            "length", len(content),
            "max_length", cv.maxLength,
        )
        return fmt.Errorf("content too long: %d > %d", len(content), cv.maxLength)
    }
    
    return nil
}
```

### 2. Data Sanitization

```go
type DataSanitizer struct {
    rules map[string]SanitizationRule
}

func (ds *DataSanitizer) Sanitize(ctx context.Context, data map[string]interface{}) map[string]interface{} {
    sanitized := make(map[string]interface{})
    
    for key, value := range data {
        if rule, exists := ds.rules[key]; exists {
            sanitizedValue := rule.Apply(value)
            sanitized[key] = sanitizedValue
            
            logger.FromContext(ctx).Debug("Field sanitized",
                "field", key,
                "rule", rule.Name(),
                "original_type", reflect.TypeOf(value).String(),
                "sanitized_type", reflect.TypeOf(sanitizedValue).String(),
            )
        } else {
            sanitized[key] = value
        }
    }
    
    logger.FromContext(ctx).Info("Data sanitization completed",
        "original_fields", len(data),
        "sanitized_fields", len(sanitized),
        "rules_applied", len(ds.rules),
    )
    
    return sanitized
}

// Example Sanitization Rules
type EmailSanitizationRule struct{}

func (e *EmailSanitizationRule) Apply(value interface{}) interface{} {
    if email, ok := value.(string); ok {
        // Email sanitization logic
        return strings.ToLower(strings.TrimSpace(email))
    }
    return value
}

func (e *EmailSanitizationRule) Name() string {
    return "email_sanitization"
}
```

## Data Retention and Lifecycle

### 1. Data Retention Policies

```yaml
# Data Retention Configuration
retention_policies:
  audit_logs:
    retention_period: "90 days"
    archive_after: "30 days"
    cleanup_schedule: "daily"
    
  chat_history:
    retention_period: "1 year"
    archive_after: "6 months"
    cleanup_schedule: "weekly"
    
  generated_files:
    retention_period: "30 days"
    archive_after: "7 days"
    cleanup_schedule: "daily"
    
  cache_data:
    retention_period: "24 hours"
    archive_after: "never"
    cleanup_schedule: "hourly"
    
  vector_embeddings:
    retention_period: "indefinite"
    archive_after: "1 year"
    cleanup_schedule: "monthly"
```

### 2. Data Lifecycle Management

```go
type DataLifecycleManager struct {
    policies map[string]RetentionPolicy
    scheduler *cron.Cron
    db       *Database
}

func (dlm *DataLifecycleManager) Start(ctx context.Context) error {
    logger.FromContext(ctx).Info("Starting data lifecycle manager",
        "policies", len(dlm.policies),
    )
    
    for name, policy := range dlm.policies {
        schedule := policy.CleanupSchedule()
        
        _, err := dlm.scheduler.AddFunc(schedule, func() {
            cleanupCtx := context.Background()
            if err := dlm.executeCleanup(cleanupCtx, name, policy); err != nil {
                logger.FromContext(cleanupCtx).Error("Cleanup failed",
                    "policy", name,
                    "error", err,
                )
            }
        })
        
        if err != nil {
            return fmt.Errorf("failed to schedule cleanup for %s: %w", name, err)
        }
        
        logger.FromContext(ctx).Info("Cleanup scheduled",
            "policy", name,
            "schedule", schedule,
        )
    }
    
    dlm.scheduler.Start()
    return nil
}

func (dlm *DataLifecycleManager) executeCleanup(ctx context.Context, policyName string, policy RetentionPolicy) error {
    logger.FromContext(ctx).Info("Starting cleanup",
        "policy", policyName,
        "retention_period", policy.RetentionPeriod(),
    )
    
    cutoffTime := time.Now().Add(-policy.RetentionPeriod())
    
    count, err := dlm.db.CleanupOldData(ctx, policy.TableName(), cutoffTime)
    if err != nil {
        return fmt.Errorf("cleanup failed: %w", err)
    }
    
    logger.FromContext(ctx).Info("Cleanup completed",
        "policy", policyName,
        "records_removed", count,
        "cutoff_time", cutoffTime,
    )
    
    return nil
}
```

## Data Security and Privacy

### 1. Data Encryption

```go
type DataEncryption struct {
    key []byte
}

func (de *DataEncryption) EncryptSensitiveData(ctx context.Context, data map[string]interface{}) (map[string]interface{}, error) {
    sensitiveFields := []string{"email", "phone", "personal_info"}
    encrypted := make(map[string]interface{})
    
    for key, value := range data {
        if contains(sensitiveFields, key) {
            encryptedValue, err := de.encrypt(value)
            if err != nil {
                logger.FromContext(ctx).Error("Encryption failed",
                    "field", key,
                    "error", err,
                )
                return nil, fmt.Errorf("failed to encrypt %s: %w", key, err)
            }
            encrypted[key] = encryptedValue
            
            logger.FromContext(ctx).Debug("Field encrypted",
                "field", key,
                "original_length", len(fmt.Sprintf("%v", value)),
                "encrypted_length", len(encryptedValue),
            )
        } else {
            encrypted[key] = value
        }
    }
    
    return encrypted, nil
}
```

### 2. Data Anonymization

```go
type DataAnonymizer struct {
    rules map[string]AnonymizationRule
}

func (da *DataAnonymizer) AnonymizeForLogging(ctx context.Context, data interface{}) interface{} {
    switch v := data.(type) {
    case map[string]interface{}:
        anonymized := make(map[string]interface{})
        for key, value := range v {
            if rule, exists := da.rules[key]; exists {
                anonymized[key] = rule.Anonymize(value)
                logger.FromContext(ctx).Debug("Field anonymized for logging",
                    "field", key,
                    "rule", rule.Name(),
                )
            } else {
                anonymized[key] = value
            }
        }
        return anonymized
    case string:
        if len(v) > 100 {
            return v[:100] + "...[truncated]"
        }
        return v
    default:
        return data
    }
}

// Anonymization Rules
type EmailAnonymizationRule struct{}

func (e *EmailAnonymizationRule) Anonymize(value interface{}) interface{} {
    if email, ok := value.(string); ok {
        parts := strings.Split(email, "@")
        if len(parts) == 2 {
            return fmt.Sprintf("%s***@%s", parts[0][:1], parts[1])
        }
    }
    return "***@***.***"
}

func (e *EmailAnonymizationRule) Name() string {
    return "email_anonymization"
}
```

## Monitoring and Observability

### 1. Data Flow Monitoring

```go
type DataFlowMonitor struct {
    metrics map[string]*DataFlowMetrics
    logger  *logger.Logger
}

type DataFlowMetrics struct {
    ProcessedCount   int64
    ErrorCount       int64
    AverageLatency   time.Duration
    ThroughputPerSec float64
    LastProcessed    time.Time
}

func (dfm *DataFlowMonitor) RecordDataFlow(ctx context.Context, flowName string, duration time.Duration, err error) {
    metrics, exists := dfm.metrics[flowName]
    if !exists {
        metrics = &DataFlowMetrics{}
        dfm.metrics[flowName] = metrics
    }
    
    metrics.ProcessedCount++
    metrics.LastProcessed = time.Now()
    
    if err != nil {
        metrics.ErrorCount++
        logger.FromContext(ctx).Error("Data flow error recorded",
            "flow", flowName,
            "error", err,
            "total_errors", metrics.ErrorCount,
        )
    } else {
        // Update latency (simple moving average)
        if metrics.AverageLatency == 0 {
            metrics.AverageLatency = duration
        } else {
            metrics.AverageLatency = (metrics.AverageLatency + duration) / 2
        }
        
        logger.FromContext(ctx).Debug("Data flow metrics updated",
            "flow", flowName,
            "duration_ms", duration.Milliseconds(),
            "processed_count", metrics.ProcessedCount,
            "avg_latency_ms", metrics.AverageLatency.Milliseconds(),
        )
    }
    
    // Calculate throughput (simplified)
    if metrics.ProcessedCount > 0 {
        totalTime := time.Since(time.Now().Add(-time.Hour)) // Last hour
        metrics.ThroughputPerSec = float64(metrics.ProcessedCount) / totalTime.Seconds()
    }
}

func (dfm *DataFlowMonitor) GetMetrics(ctx context.Context) map[string]*DataFlowMetrics {
    logger.FromContext(ctx).Info("Data flow metrics requested",
        "active_flows", len(dfm.metrics),
    )
    
    return dfm.metrics
}
```

### 2. Data Quality Monitoring

```go
type DataQualityMonitor struct {
    qualityChecks map[string]QualityCheck
    alerts        chan QualityAlert
}

type QualityCheck interface {
    Name() string
    Check(ctx context.Context, data interface{}) QualityResult
}

type QualityResult struct {
    Passed     bool
    Score      float64
    Issues     []string
    Timestamp  time.Time
}

type QualityAlert struct {
    CheckName string
    Severity  string
    Message   string
    Data      interface{}
    Timestamp time.Time
}

func (dqm *DataQualityMonitor) RunQualityChecks(ctx context.Context, data interface{}, dataType string) {
    logger.FromContext(ctx).Debug("Starting data quality checks",
        "data_type", dataType,
        "checks_count", len(dqm.qualityChecks),
    )
    
    for name, check := range dqm.qualityChecks {
        result := check.Check(ctx, data)
        
        if !result.Passed {
            alert := QualityAlert{
                CheckName: name,
                Severity:  "warning",
                Message:   fmt.Sprintf("Quality check failed: %s", strings.Join(result.Issues, ", ")),
                Data:      data,
                Timestamp: time.Now(),
            }
            
            select {
            case dqm.alerts <- alert:
                logger.FromContext(ctx).Warn("Data quality alert generated",
                    "check", name,
                    "score", result.Score,
                    "issues", len(result.Issues),
                )
            default:
                logger.FromContext(ctx).Error("Alert channel full, dropping quality alert",
                    "check", name,
                )
            }
        } else {
            logger.FromContext(ctx).Debug("Data quality check passed",
                "check", name,
                "score", result.Score,
            )
        }
    }
}
```

This comprehensive data lineage documentation provides complete visibility into data flows, transformations, quality controls, and monitoring across the Q-MAW system, ensuring data integrity and traceability throughout the application lifecycle.
