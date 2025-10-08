# Component Architecture Diagrams for Q-MAW

## Overview

This document provides comprehensive architectural diagrams and component interaction patterns for the Q-MAW (AI-Powered Menu Management System). All diagrams represent the current implementation with proper logging using `github.com/firebase/genkit/go/core/logger`.

## Current Implementation Status

**✅ FULLY IMPLEMENTED WITH AI AGENT PATTERN** - All components are operational with proper integration between layers, including complete AI Agent Pattern with session management, chat history, and context memory.

## System Overview Diagram

### High-Level System Architecture

```mermaid
graph TB
    subgraph "Client Layer"
        WC[Web Clients]
        MA[Mobile Apps]
        MC[MCP Clients]
        AC[API Clients]
    end
    
    subgraph "API Gateway Layer"
        HS[HTTP Server<br/>Gin Framework]
        MS[MCP Server<br/>stdio/tcp]
        HC[Health Checks]
    end
    
    subgraph "Business Logic Layer"
        AF[AI Flows]
        PM[Prompt Management]
        TE[Tool Execution]
        WF[Workflows]
    end
    
    subgraph "Integration Layer"
        GF[Genkit Framework]
        GA[Google AI]
        VS[Vector Stores]
        MK[MCP SDK]
    end
    
    subgraph "Data Layer"
        PG[PostgreSQL]
        VD[Vector DB]
        FS[File System]
        CH[Cache]
        LG[Logs]
    end
    
    WC --> HS
    MA --> HS
    MC --> MS
    AC --> HS
    
    HS --> AF
    MS --> TE
    HC --> AF
    
    AF --> GF
    PM --> GF
    TE --> MK
    WF --> GF
    
    GF --> GA
    GF --> VS
    MK --> GA
    
    AF --> PG
    VS --> VD
    GF --> FS
    HS --> CH
    AF --> LG
```

## Component Interaction Diagrams

### 1. Application Startup Flow

```mermaid
sequenceDiagram
    participant Main as cmd/main.go
    participant Config as internal/config
    participant Genkit as Genkit Framework
    participant DB as Database
    participant Server as HTTP Server
    participant Logger as Logger
    
    Main->>Config: Load()
    Config-->>Main: Configuration
    
    Main->>Logger: Info("Loading configuration")
    
    Main->>Genkit: Init(ctx, plugins...)
    Genkit-->>Main: Genkit instance
    
    Main->>DB: New(config, genkit)
    DB->>DB: SetupDatabase(ctx)
    DB->>Logger: Info("Database initialized")
    DB-->>Main: Database instance
    
    Main->>Main: setupFlows(genkit)
    Main->>Logger: Info("Flows registered")
    
    Main->>Server: New(config, genkit)
    Server->>Server: setupRoutes()
    Server->>Logger: Info("Server configured")
    Server-->>Main: Server instance
    
    Main->>Server: Start()
    Server->>Logger: Info("Server started")
    Server-->>Main: Running server
```

### 2. MCP Server Initialization

```mermaid
sequenceDiagram
    participant Main as cmd/mcp-server/main.go
    participant Config as Configuration
    participant Genkit as Genkit Framework
    participant Tools as MCP Tools
    participant MCP as MCP Server
    participant Logger as Logger
    
    Main->>Config: Load()
    Config-->>Main: Configuration
    
    Main->>Genkit: Init(ctx, plugins...)
    Genkit-->>Main: Genkit instance
    
    Main->>Tools: setupMCPTools(genkit, db)
    Tools->>Tools: Define AI tools
    Tools->>Logger: Info("MCP tools registered")
    Tools-->>Main: Tools registered
    
    Main->>Tools: setupMCPPromptTools(genkit, config)
    Tools->>Tools: Define prompt tools
    Tools->>Logger: Info("Prompt tools registered")
    Tools-->>Main: Prompt tools registered
    
    Main->>MCP: NewMCPServer(genkit, options)
    MCP-->>Main: MCP Server instance
    
    Main->>Logger: Info("Starting MCP server", "tools", tools)
    Main->>MCP: ServeStdio()
    MCP-->>Main: Server running
```

### 3. Flow Execution Architecture

```mermaid
graph TD
    subgraph "Flow Execution Pipeline"
        Request[HTTP Request] --> Validation[Input Validation]
        Validation --> FlowLookup[Flow Lookup]
        FlowLookup --> ContextSetup[Context Setup]
        ContextSetup --> FlowExecution[Flow Execution]
        FlowExecution --> ResponseFormat[Response Formatting]
        ResponseFormat --> Response[HTTP Response]
    end
    
    subgraph "Flow Types"
        PromptFlow[Prompt-Based Flow]
        ToolFlow[Tool-Based Flow]
        StreamFlow[Streaming Flow]
        MultiModal[Multi-Modal Flow]
    end
    
    subgraph "AI Processing"
        GenkitCore[Genkit Core]
        GoogleAI[Google AI API]
        VectorSearch[Vector Search]
        PromptEngine[Prompt Engine]
    end
    
    subgraph "Data Sources"
        PromptFiles[.prompt files]
        Database[(Database)]
        VectorStore[(Vector Store)]
        FileSystem[File System]
    end
    
    FlowExecution --> PromptFlow
    FlowExecution --> ToolFlow
    FlowExecution --> StreamFlow
    FlowExecution --> MultiModal
    
    PromptFlow --> GenkitCore
    ToolFlow --> GenkitCore
    StreamFlow --> GenkitCore
    MultiModal --> GenkitCore
    
    GenkitCore --> GoogleAI
    GenkitCore --> VectorSearch
    GenkitCore --> PromptEngine
    
    PromptEngine --> PromptFiles
    VectorSearch --> VectorStore
    GenkitCore --> Database
    PromptFiles --> FileSystem
```

### 4. MCP Tool Execution Flow

```mermaid
sequenceDiagram
    participant Client as MCP Client
    participant Server as MCP Server
    participant Tool as Tool Handler
    participant AI as AI Service
    participant DB as Database
    participant Logger as Logger
    
    Client->>Server: tools/call request
    Server->>Logger: Info("Tool execution requested", "tool", toolName)
    
    Server->>Tool: Execute(ctx, input)
    Tool->>Tool: Validate input
    Tool->>Logger: Debug("Tool input validated")
    
    Tool->>AI: Generate/Process
    AI->>AI: Process with timeout
    AI-->>Tool: Result
    
    Tool->>DB: Store result (optional)
    DB->>Logger: Debug("Result stored")
    DB-->>Tool: Success
    
    Tool->>Logger: Info("Tool execution completed", "duration", duration)
    Tool-->>Server: Tool result
    
    Server-->>Client: JSON-RPC response
```

## Component Detailed Diagrams

### 1. Configuration Management

```mermaid
classDiagram
    class Config {
        +Server ServerConfig
        +AI AIConfig
        +Genkit GenkitConfig
        +Database DatabaseConfig
        +MCP MCPConfig
        +Load() *Config
        +Validate() error
    }
    
    class ServerConfig {
        +Host string
        +Port string
        +ReadTimeout time.Duration
        +WriteTimeout time.Duration
    }
    
    class AIConfig {
        +ModelName string
        +EmbedderName string
        +Temperature float32
        +MaxTokens int
    }
    
    class GenkitConfig {
        +Environment string
        +DeveloperUI bool
        +PromptDir string
        +Telemetry bool
    }
    
    class DatabaseConfig {
        +ConnectionString string
        +MaxConnections int
        +AutoIndex bool
        +RetryAttempts int
    }
    
    Config --> ServerConfig
    Config --> AIConfig
    Config --> GenkitConfig
    Config --> DatabaseConfig
```

### 2. Flow Management Architecture

```mermaid
classDiagram
    class FlowManager {
        <<interface>>
        +SetupFlows()
        +GetFlow(name) Flow
        +ListFlows() []Flow
    }
    
    class PromptBasedFlowManager {
        -genkit *genkit.Genkit
        +SetupPromptBasedFlows()
        +menuAssistantFlow()
        +visionMenuReaderFlow()
        +menuItemGeneratorFlow()
    }
    
    class WorkflowFlowManager {
        -genkit *genkit.Genkit
        +SetupWorkflowFlows()
        +codeReviewFlow()
        +developmentWorkflowFlow()
        +testingStandardsFlow()
    }
    
    class TTSFlowManager {
        -genkit *genkit.Genkit
        +SetupTTSFlows()
        +generateMultimodalFlow()
        +generateStreamingFlow()
        +generateStructuredFlow()
    }
    
    FlowManager <|-- PromptBasedFlowManager
    FlowManager <|-- WorkflowFlowManager
    FlowManager <|-- TTSFlowManager
```

### 3. MCP Integration Architecture

```mermaid
classDiagram
    class MCPClient {
        -config MCPServerConfig
        -connection Connection
        -tools map[string]*ToolInfo
        +Connect(ctx) error
        +Disconnect(ctx) error
        +GetTools(ctx) []ToolInfo
        +ExecuteTool(ctx, name, args) interface{}
    }
    
    class MCPManager {
        -clients map[string]*MCPClient
        -genkit *genkit.Genkit
        +Start(ctx, configs) error
        +Stop(ctx) error
        +GetAllTools(ctx) map[string]*ToolInfo
        +ExecuteToolOnServer(ctx, server, tool, args) interface{}
    }
    
    class ToolInfo {
        +Name string
        +Description string
        +InputSchema map[string]interface{}
        +Server string
        +LastUsed time.Time
    }
    
    MCPManager --> MCPClient
    MCPClient --> ToolInfo
```

### 4. Database Layer Architecture

```mermaid
classDiagram
    class Database {
        -db *sql.DB
        -genkit *genkit.Genkit
        -config *DatabaseConfig
        +New(config, genkit) *Database
        +SetupDatabase(ctx) error
        +Close() error
        +Ping(ctx) error
        +IndexExistingRows(ctx) error
    }
    
    class VectorStore {
        <<interface>>
        +Store(ctx, vectors) error
        +Search(ctx, query, limit) []Result
        +Delete(ctx, id) error
    }
    
    class LocalVectorStore {
        -embedder ai.Embedder
        -storage map[string][]float32
        +Init() error
        +DefineRetriever(genkit, name, config) Retriever
    }
    
    class PostgreSQLVectorStore {
        -db *sql.DB
        -tableName string
        +CreateTable(ctx) error
        +InsertVector(ctx, id, vector) error
        +SearchSimilar(ctx, vector, limit) []Result
    }
    
    Database --> VectorStore
    VectorStore <|-- LocalVectorStore
    VectorStore <|-- PostgreSQLVectorStore
```

## Data Flow Diagrams

### 1. Request Processing Flow

```mermaid
flowchart TD
    Start([HTTP Request]) --> Auth{Authentication<br/>Required?}
    Auth -->|No| Parse[Parse Request Body]
    Auth -->|Yes| ValidateAuth[Validate Auth Token]
    ValidateAuth --> Parse
    
    Parse --> Validate[Validate Input Schema]
    Validate --> FlowRoute{Route to Flow Type}
    
    FlowRoute -->|Prompt| PromptFlow[Execute Prompt Flow]
    FlowRoute -->|Tool| ToolFlow[Execute Tool Flow]
    FlowRoute -->|Stream| StreamFlow[Execute Stream Flow]
    FlowRoute -->|Vanilla| VanillaFlow[Execute Vanilla Flow]
    
    PromptFlow --> AIProcess[AI Processing]
    ToolFlow --> AIProcess
    StreamFlow --> AIStream[AI Streaming]
    VanillaFlow --> AIProcess
    
    AIProcess --> FormatResponse[Format Response]
    AIStream --> StreamResponse[Stream Response]
    
    FormatResponse --> Log[Log Execution]
    StreamResponse --> Log
    
    Log --> End([HTTP Response])
    
    style Start fill:#e1f5fe
    style End fill:#e8f5e8
    style AIProcess fill:#fff3e0
    style AIStream fill:#fff3e0
```

### 2. MCP Communication Flow

```mermaid
sequenceDiagram
    participant C as MCP Client
    participant S as MCP Server
    participant H as Tool Handler
    participant AI as AI Service
    participant L as Logger
    
    Note over C,S: Initialization
    C->>S: Initialize connection
    S->>L: Info("MCP client connected")
    S-->>C: Capabilities & tools list
    
    Note over C,S: Tool Discovery
    C->>S: tools/list
    S->>H: Get available tools
    H-->>S: Tools metadata
    S->>L: Debug("Tools list requested")
    S-->>C: Tools list response
    
    Note over C,S: Tool Execution
    C->>S: tools/call {name, args}
    S->>L: Info("Tool execution", "tool", name)
    S->>H: Execute tool
    
    H->>H: Validate arguments
    H->>AI: Process with AI
    
    alt Success
        AI-->>H: Result
        H->>L: Info("Tool completed", "duration", ms)
        H-->>S: Success result
        S-->>C: Success response
    else Timeout
        AI-->>H: Timeout error
        H->>L: Warn("Tool timeout", "tool", name)
        H-->>S: Timeout error
        S-->>C: Error response
    else Error
        AI-->>H: Processing error
        H->>L: Error("Tool failed", "error", err)
        H-->>S: Error result
        S-->>C: Error response
    end
```

### 3. Prompt Processing Pipeline

```mermaid
flowchart LR
    subgraph "Prompt Loading"
        PromptFile[.prompt File] --> Parser[YAML Parser]
        Parser --> Metadata[Extract Metadata]
        Parser --> Template[Extract Template]
    end
    
    subgraph "Prompt Execution"
        Request[Flow Request] --> InputMap[Map Input Args]
        InputMap --> Render[Render Template]
        Metadata --> Render
        Template --> Render
    end
    
    subgraph "AI Processing"
        Render --> AICall[AI API Call]
        AICall --> Response[AI Response]
        Response --> Format[Format Output]
    end
    
    subgraph "Response"
        Format --> Cache[Cache Result]
        Cache --> Return[Return to Client]
    end
    
    style PromptFile fill:#e3f2fd
    style AICall fill:#fff3e0
    style Return fill:#e8f5e8
```

## Component Dependencies

### 1. Dependency Graph

```mermaid
graph TD
    subgraph "External Dependencies"
        Genkit[firebase/genkit/go]
        GoogleAI[googlegenai plugin]
        Gin[gin-gonic/gin]
        PGX[jackc/pgx]
    end
    
    subgraph "Internal Components"
        Main[cmd/main.go]
        Server[internal/server]
        Config[internal/config]
        Flows[internal/flows]
        Database[internal/database]
        MCP[internal/mcp]
        Types[internal/types]
    end
    
    Main --> Config
    Main --> Server
    Main --> Flows
    Main --> Database
    
    Server --> Gin
    Server --> Types
    Server --> Flows
    
    Flows --> Genkit
    Flows --> GoogleAI
    Flows --> Types
    
    Database --> PGX
    Database --> Genkit
    
    MCP --> Genkit
    MCP --> Types
    
    Config --> Types
```

### 2. Layer Dependencies

```mermaid
graph TB
    subgraph "Presentation Layer"
        HTTP[HTTP Handlers]
        MCP_Server[MCP Server]
    end
    
    subgraph "Business Layer"
        Flows_Layer[Flow Management]
        Tools_Layer[Tool Execution]
        Prompt_Layer[Prompt Processing]
    end
    
    subgraph "Service Layer"
        AI_Service[AI Services]
        Vector_Service[Vector Services]
        Cache_Service[Cache Services]
    end
    
    subgraph "Data Layer"
        Database_Layer[Database Access]
        File_Layer[File System]
        Config_Layer[Configuration]
    end
    
    HTTP --> Flows_Layer
    MCP_Server --> Tools_Layer
    
    Flows_Layer --> AI_Service
    Tools_Layer --> AI_Service
    Prompt_Layer --> AI_Service
    
    AI_Service --> Vector_Service
    Vector_Service --> Database_Layer
    Cache_Service --> Database_Layer
    
    Database_Layer --> File_Layer
    File_Layer --> Config_Layer
```

## Deployment Architecture

### 1. Container Architecture

```mermaid
graph TB
    subgraph "Container Orchestration"
        LB[Load Balancer]
        
        subgraph "Application Containers"
            App1[Q-MAW Instance 1]
            App2[Q-MAW Instance 2]
            App3[Q-MAW Instance 3]
        end
        
        subgraph "MCP Containers"
            MCP1[MCP Server 1]
            MCP2[MCP Server 2]
        end
        
        subgraph "Data Services"
            PG[PostgreSQL]
            Redis[Redis Cache]
            Files[File Storage]
        end
    end
    
    LB --> App1
    LB --> App2
    LB --> App3
    
    App1 --> MCP1
    App2 --> MCP2
    App3 --> MCP1
    
    App1 --> PG
    App2 --> PG
    App3 --> PG
    
    App1 --> Redis
    App2 --> Redis
    App3 --> Redis
    
    MCP1 --> Files
    MCP2 --> Files
```

### 2. Network Architecture

```mermaid
graph LR
    subgraph "External"
        Internet[Internet]
        AI_APIs[AI APIs<br/>Google AI]
    end
    
    subgraph "DMZ"
        ALB[Application<br/>Load Balancer]
        WAF[Web Application<br/>Firewall]
    end
    
    subgraph "Application Tier"
        App[Q-MAW<br/>Applications]
        MCP[MCP<br/>Servers]
    end
    
    subgraph "Data Tier"
        DB[(Database)]
        Cache[(Cache)]
        Storage[(File Storage)]
    end
    
    Internet --> WAF
    WAF --> ALB
    ALB --> App
    
    App --> MCP
    App --> AI_APIs
    App --> DB
    App --> Cache
    App --> Storage
```

## Performance Monitoring

### 1. Metrics Collection Points

```mermaid
graph TD
    subgraph "Application Metrics"
        RequestMetrics[Request/Response Times]
        FlowMetrics[Flow Execution Times]
        ErrorMetrics[Error Rates]
        ThroughputMetrics[Throughput]
    end
    
    subgraph "Infrastructure Metrics"
        CPUMetrics[CPU Usage]
        MemoryMetrics[Memory Usage]
        DiskMetrics[Disk I/O]
        NetworkMetrics[Network I/O]
    end
    
    subgraph "AI Service Metrics"
        AILatency[AI API Latency]
        AIQuota[API Quota Usage]
        AIErrors[AI API Errors]
        ModelPerformance[Model Performance]
    end
    
    subgraph "Database Metrics"
        QueryTime[Query Response Time]
        ConnectionPool[Connection Pool Usage]
        VectorSearch[Vector Search Performance]
        IndexUsage[Index Usage]
    end
    
    subgraph "Monitoring Stack"
        Prometheus[Prometheus]
        Grafana[Grafana]
        AlertManager[Alert Manager]
        Logs[Centralized Logs]
    end
    
    RequestMetrics --> Prometheus
    FlowMetrics --> Prometheus
    CPUMetrics --> Prometheus
    AILatency --> Prometheus
    QueryTime --> Prometheus
    
    Prometheus --> Grafana
    Prometheus --> AlertManager
    AlertManager --> Logs
```

This comprehensive component architecture documentation provides detailed insights into the Q-MAW system structure, interactions, and deployment patterns, all reflecting the current implementation with proper logging integration.
