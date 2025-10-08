# MCP Server Usage Guide for Q-MAW

## Overview

This practical guide provides step-by-step instructions for using the Q-MAW MCP (Model Context Protocol) server, including setup, tool usage, troubleshooting, and integration with various MCP clients. All examples include proper logging with `github.com/firebase/genkit/go/core/logger`.

## Quick Start Guide

### 1. Prerequisites

Before starting the Q-MAW MCP server, ensure you have:

- **Go 1.21+** installed
- **Gemini API Key** from Google AI Studio
- **Node.js** (for MCP Inspector testing)
- **Git** for cloning the repository

### 2. Environment Setup

```bash
# Clone the Q-MAW repository
git clone <repository-url>
cd q-maw

# Set up environment variables
export GEMINI_API_KEY="your_gemini_api_key_here"
export GENKIT_ENV="development"
export GENKIT_TELEMETRY="false"
export GENKIT_DEVELOPER_UI="false"

# Optional: Database configuration
export DATABASE_CONNECTION_STRING="postgresql://user:pass@localhost/qmaw"
export DATABASE_AUTO_INDEX="true"

# Verify environment
echo "Environment configured:"
echo "  GEMINI_API_KEY: ${GEMINI_API_KEY:0:10}..."
echo "  GENKIT_ENV: $GENKIT_ENV"
```

### 3. Starting the MCP Server

```bash
# Method 1: Direct Go run
go run ./cmd/mcp-server

# Method 2: Using the startup script
chmod +x run-mcp-server.sh
./run-mcp-server.sh

# Method 3: Using Makefile
make mcp-server
```

**Expected Output:**

```
INFO[2025-01-05T10:30:00Z] Starting Q-MAW MCP Server version=1.0.0 protocol=MCP transport=stdio
INFO[2025-01-05T10:30:00Z] Configuration loaded environment=development prompt_dir=./prompts model=googleai/gemini-2.0-flash
INFO[2025-01-05T10:30:00Z] AI models initialized model=googleai/gemini-2.0-flash embedder=googleai/text-embedding-004
INFO[2025-01-05T10:30:00Z] Database initialized successfully
INFO[2025-01-05T10:30:00Z] Q-MAW MCP Server ready registered_tools=11 tool_names=[code-review menu-generate text-encode hospitality-analyze workflow-assist prompts/list prompts/get]
INFO[2025-01-05T10:30:00Z] Ready for MCP client connections
INFO[2025-01-05T10:30:00Z] Connect with MCP clients like Claude Desktop or VS Code
```

## Available Tools

### 1. AI-Powered Tools

#### Code Review Tool (`code-review`)

**Purpose:** Performs comprehensive code review with hospitality industry standards.

**Input Parameters:**

```json
{
  "code": "function calculateTotal(price, tax) { return price + tax; }",
  "language": "javascript",
  "framework": "node",
  "standards": "hospitality industry best practices"
}
```

**Example Usage with MCP Inspector:**

```json
{
  "method": "tools/call",
  "params": {
    "name": "code-review",
    "arguments": {
      "code": "function processPayment(amount, method) {\n  if (amount > 0) {\n    return { success: true, amount: amount };\n  }\n  return { success: false };\n}",
      "language": "javascript",
      "framework": "express",
      "standards": "clean code and hospitality security"
    }
  }
}
```

**Expected Response:**

```json
{
  "output": {
    "score": 7,
    "issues": [
      "Missing input validation for payment method",
      "No error handling for payment processing",
      "Lacks logging for audit trail"
    ],
    "suggestions": [
      "Add payment method validation",
      "Implement proper error handling",
      "Add security logging for PCI compliance"
    ],
    "compliance": "Partially compliant with hospitality standards",
    "improvements": [
      "Implement payment method whitelist",
      "Add transaction logging",
      "Include error codes for debugging"
    ]
  }
}
```

#### Menu Generation Tool (`menu-generate`)

**Purpose:** Generates creative menu items for hospitality businesses.

**Input Parameters:**

```json
{
  "theme": "Mediterranean",
  "category": "appetizer",
  "dietary": ["vegetarian", "gluten-free"],
  "price_range": "premium"
}
```

**Example Usage:**

```json
{
  "method": "tools/call",
  "params": {
    "name": "menu-generate",
    "arguments": {
      "theme": "Italian",
      "category": "main course",
      "dietary": ["vegetarian"],
      "price_range": "mid-range"
    }
  }
}
```

**Expected Response:**

```json
{
  "title": "Eggplant Parmigiana Torre",
  "description": "Layers of grilled eggplant, fresh mozzarella, and basil marinara, baked to golden perfection and served with garlic focaccia",
  "category": "main course",
  "price": 24.50,
  "available": true,
  "dietary_info": {
    "vegetarian": true,
    "gluten_free": false,
    "vegan": false
  },
  "allergens": ["dairy", "gluten"],
  "prep_time": 25
}
```

#### Text Encoding Tool (`text-encode`)

**Purpose:** Encodes text for various formats and use cases.

**Input Parameters:**

```json
{
  "text": "Hello, World!",
  "format": "base64",
  "encoding": "utf-8"
}
```

**Supported Formats:**

- `base64` - Base64 encoding
- `url` - URL encoding
- `html` - HTML entity encoding
- `json` - JSON string encoding
- `hex` - Hexadecimal encoding

**Example Usage:**

```json
{
  "method": "tools/call",
  "params": {
    "name": "text-encode",
    "arguments": {
      "text": "Welcome to Q-MAW Hotel!",
      "format": "base64"
    }
  }
}
```

#### Hospitality Analysis Tool (`hospitality-analyze`)

**Purpose:** Analyzes hospitality business scenarios and provides recommendations.

**Input Parameters:**

```json
{
  "scenario": "Guest complained about slow room service during peak hours",
  "scenario_type": "guest_service",
  "business_type": "hotel",
  "context": "5-star luxury hotel with 200 rooms"
}
```

**Scenario Types:**

- `guest_service` - Guest experience and service issues
- `operations` - Operational efficiency and processes
- `revenue` - Revenue management and pricing
- `staff` - Staff management and training

**Example Usage:**

```json
{
  "method": "tools/call",
  "params": {
    "name": "hospitality-analyze",
    "arguments": {
      "scenario": "Restaurant receiving complaints about long wait times for food during dinner rush",
      "scenario_type": "operations",
      "business_type": "restaurant",
      "context": "Fine dining restaurant, 80 seats, full kitchen"
    }
  }
}
```

#### Workflow Assistance Tool (`workflow-assist`)

**Purpose:** Provides development workflow assistance and best practices.

**Input Parameters:**

```json
{
  "task_type": "development",
  "project_type": "web app",
  "current_step": "planning",
  "context": "Building a hotel booking system"
}
```

**Task Types:**

- `development` - Software development tasks
- `deployment` - Deployment and DevOps
- `testing` - Testing strategies and implementation
- `design` - System and UI design

**Example Usage:**

```json
{
  "method": "tools/call",
  "params": {
    "name": "workflow-assist",
    "arguments": {
      "task_type": "development",
      "project_type": "api",
      "current_step": "implementation",
      "context": "REST API for hotel management system"
    }
  }
}
```

### 2. MCP-Compliant Prompt Tools

#### List Prompts Tool (`prompts/list`)

**Purpose:** Lists all available prompts following MCP specification.

**Input Parameters:** None required

**Example Usage:**

```json
{
  "method": "tools/call",
  "params": {
    "name": "prompts/list",
    "arguments": {}
  }
}
```

**Expected Response:**

```json
{
  "prompts": [
    {
      "name": "menu-assistant",
      "title": "menu-assistant",
      "description": "Genkit prompt: menu-assistant",
      "arguments": [
        {
          "name": "question",
          "description": "Prompt parameter: question",
          "required": true
        },
        {
          "name": "context",
          "description": "Prompt parameter: context",
          "required": true
        }
      ]
    },
    {
      "name": "vision-menu-reader",
      "title": "vision-menu-reader",
      "description": "Genkit prompt: vision-menu-reader",
      "arguments": [
        {
          "name": "imageUrl",
          "description": "Prompt parameter: imageUrl",
          "required": true
        },
        {
          "name": "question",
          "description": "Prompt parameter: question",
          "required": true
        }
      ]
    }
  ]
}
```

#### Get Prompt Tool (`prompts/get`)

**Purpose:** Executes a specific prompt with provided arguments.

**Input Parameters:**

```json
{
  "name": "menu-assistant",
  "arguments": {
    "question": "What are your best appetizers?",
    "context": "Italian restaurant"
  }
}
```

**Example Usage:**

```json
{
  "method": "tools/call",
  "params": {
    "name": "prompts/get",
    "arguments": {
      "name": "menu-assistant",
      "arguments": {
        "question": "What vegetarian options do you recommend?",
        "context": "Fine dining hotel restaurant"
      }
    }
  }
}
```

**Expected Response:**

```json
{
  "name": "menu-assistant",
  "content": "For vegetarian options in a fine dining setting, I recommend our signature Roasted Vegetable Wellington with wild mushroom duxelles, our Pan-Seared Halloumi with pomegranate reduction, and our Truffle Risotto with seasonal vegetables. Each dish is crafted to provide a sophisticated dining experience that rivals any meat-based entrée.",
  "arguments": {
    "question": "What vegetarian options do you recommend?",
    "context": "Fine dining hotel restaurant"
  },
  "metadata": {
    "latency_ms": 1250,
    "timestamp": "2025-01-05T10:30:00Z"
  }
}
```

## Client Integration

### 1. Claude Desktop Integration

**Configuration File:** `~/.config/claude-desktop/claude_desktop_config.json`

```json
{
  "mcpServers": {
    "q-maw": {
      "command": "go",
      "args": ["run", "./cmd/mcp-server"],
      "cwd": "/path/to/q-maw",
      "env": {
        "GEMINI_API_KEY": "your_api_key_here",
        "GENKIT_ENV": "production",
        "GENKIT_TELEMETRY": "false",
        "GENKIT_DEVELOPER_UI": "false"
      }
    }
  }
}
```

**Usage in Claude Desktop:**

1. Start Claude Desktop
2. The Q-MAW tools will appear in the tool selector
3. Ask Claude to use specific tools:
   - "Please review this JavaScript code using the code-review tool"
   - "Generate a Mediterranean appetizer using the menu-generate tool"
   - "List available prompts using the prompts/list tool"

### 2. VS Code MCP Extension

**Configuration File:** `.vscode/settings.json`

```json
{
  "mcp.servers": [
    {
      "name": "q-maw",
      "command": "go",
      "args": ["run", "./cmd/mcp-server"],
      "cwd": "${workspaceFolder}",
      "env": {
        "GEMINI_API_KEY": "your_api_key_here",
        "GENKIT_ENV": "development"
      }
    }
  ]
}
```

### 3. MCP Inspector Testing

**Start MCP Inspector:**

```bash
# Terminal 1: Start Q-MAW MCP Server
cd /path/to/q-maw
export GEMINI_API_KEY="your_api_key_here"
npx @modelcontextprotocol/inspector go run ./cmd/mcp-server
```

**Access Inspector:** Open <http://localhost:5173> in your browser

**Test Tool Execution:**

1. Select a tool from the dropdown (e.g., "code-review")
2. Fill in the parameters
3. Click "Execute Tool"
4. View the response and logs

## Common Usage Patterns

### 1. Code Review Workflow

```bash
# Step 1: Start MCP server
export GEMINI_API_KEY="your_key"
go run ./cmd/mcp-server &

# Step 2: Use MCP Inspector to test
npx @modelcontextprotocol/inspector go run ./cmd/mcp-server
```

**In MCP Inspector:**

```json
{
  "method": "tools/call",
  "params": {
    "name": "code-review",
    "arguments": {
      "code": "const express = require('express');\nconst app = express();\napp.get('/', (req, res) => res.send('Hello'));\napp.listen(3000);",
      "language": "javascript",
      "framework": "express",
      "standards": "hospitality industry security"
    }
  }
}
```

### 2. Menu Development Workflow

```json
{
  "method": "tools/call",
  "params": {
    "name": "menu-generate",
    "arguments": {
      "theme": "Asian Fusion",
      "category": "appetizer",
      "dietary": ["gluten-free"],
      "price_range": "premium"
    }
  }
}
```

### 3. Prompt-Based Content Generation

```json
{
  "method": "tools/call",
  "params": {
    "name": "prompts/get",
    "arguments": {
      "name": "menu-assistant",
      "arguments": {
        "question": "Create a wine pairing for grilled salmon",
        "context": "Upscale hotel restaurant with extensive wine cellar"
      }
    }
  }
}
```

## Performance Optimization

### 1. Timeout Configuration

All tools include timeout handling to prevent long-running requests:

- **Code Review:** 2 minutes
- **Menu Generation:** 1 minute  
- **Text Encoding:** 30 seconds
- **Hospitality Analysis:** 90 seconds
- **Workflow Assistance:** 45 seconds
- **Prompt Execution:** 5 minutes

### 2. Concurrent Request Handling

The MCP server handles multiple concurrent requests efficiently:

```go
// Server automatically handles concurrent tool executions
// Each tool execution runs in its own goroutine with proper context
func handleToolExecution(ctx context.Context, toolName string, input interface{}) {
    logger.FromContext(ctx).Info("Tool execution started",
        "tool_name", toolName,
        "concurrent_requests", getCurrentRequestCount(),
    )
    
    // Tool execution with timeout and error handling
    result, err := executeTool(ctx, toolName, input)
    
    logger.FromContext(ctx).Info("Tool execution completed",
        "tool_name", toolName,
        "success", err == nil,
    )
}
```

### 3. Caching and Optimization

- **Prompt Caching:** Parsed prompts are cached in memory
- **Model Initialization:** AI models are initialized once at startup
- **Database Connections:** Connection pooling for database operations
- **Resource Management:** Efficient memory management for large responses

## Troubleshooting

### 1. Common Issues

#### Server Won't Start

**Problem:** `panic: GEMINI_API_KEY environment variable is required`

**Solution:**

```bash
export GEMINI_API_KEY="your_actual_api_key_here"
go run ./cmd/mcp-server
```

#### Database Connection Issues

**Problem:** `Warning: Failed to initialize database`

**Solutions:**

```bash
# Option 1: Run without database
unset DATABASE_CONNECTION_STRING
go run ./cmd/mcp-server

# Option 2: Fix database connection
export DATABASE_CONNECTION_STRING="postgresql://user:pass@localhost/qmaw"
# Ensure PostgreSQL is running and database exists
```

#### Tool Execution Timeouts

**Problem:** `Tool execution timeout`

**Solutions:**

1. **Simplify Input:** Reduce code length or complexity
2. **Check Network:** Ensure stable internet connection for AI API calls
3. **Retry:** Some timeouts are temporary due to AI service load

#### MCP Inspector Connection Issues

**Problem:** MCP Inspector shows "Connection failed"

**Solutions:**

```bash
# Ensure server is running
ps aux | grep "mcp-server"

# Check for port conflicts
lsof -i :5173

# Restart with fresh environment
pkill -f "mcp-server"
export GEMINI_API_KEY="your_key"
npx @modelcontextprotocol/inspector go run ./cmd/mcp-server
```

### 2. Debug Mode

Enable debug logging for troubleshooting:

```bash
export GENKIT_ENV="development"
export LOG_LEVEL="debug"
go run ./cmd/mcp-server
```

**Debug Output Example:**

```
DEBUG[2025-01-05T10:30:01Z] Tool execution started tool_name=code-review timeout_seconds=120
DEBUG[2025-01-05T10:30:01Z] Input validation passed code_length=156 language=javascript
DEBUG[2025-01-05T10:30:01Z] Executing AI code review prompt_length=1024
DEBUG[2025-01-05T10:30:03Z] AI response received response_length=512 latency_ms=1890
INFO[2025-01-05T10:30:03Z] Code review completed score=8 issues_count=2 suggestions_count=3
```

### 3. Health Monitoring

Monitor server health with these commands:

```bash
# Check if server process is running
pgrep -f "mcp-server"

# Monitor resource usage
top -p $(pgrep -f "mcp-server")

# Check log output
tail -f /var/log/q-maw-mcp.log
```

## Advanced Usage

### 1. Custom Environment Configuration

```bash
# Production environment
export GENKIT_ENV="production"
export GENKIT_TELEMETRY="false"
export GENKIT_DEVELOPER_UI="false"
export LOG_LEVEL="info"
export DATABASE_CONNECTION_STRING="postgresql://prod_user:prod_pass@prod_db:5432/qmaw_prod"

# Development environment
export GENKIT_ENV="development"
export GENKIT_TELEMETRY="true"
export GENKIT_DEVELOPER_UI="true"
export LOG_LEVEL="debug"
export DATABASE_CONNECTION_STRING="postgresql://dev_user:dev_pass@localhost:5432/qmaw_dev"
```

### 2. Batch Tool Execution

For testing multiple tools programmatically:

```javascript
// batch-test.js
const tools = [
  {
    name: "text-encode",
    arguments: { text: "Hello World", format: "base64" }
  },
  {
    name: "menu-generate", 
    arguments: { theme: "Italian", category: "dessert" }
  },
  {
    name: "prompts/list",
    arguments: {}
  }
];

tools.forEach(async (tool) => {
  const response = await mcpClient.callTool(tool.name, tool.arguments);
  console.log(`${tool.name}:`, response);
});
```

### 3. Integration with CI/CD

```yaml
# .github/workflows/mcp-test.yml
name: MCP Server Tests
on: [push, pull_request]

jobs:
  test-mcp-server:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v3
      - uses: actions/setup-go@v3
        with:
          go-version: '1.21'
      - name: Test MCP Server
        env:
          GEMINI_API_KEY: ${{ secrets.GEMINI_API_KEY }}
        run: |
          # Start MCP server in background
          go run ./cmd/mcp-server &
          MCP_PID=$!
          
          # Wait for server to start
          sleep 5
          
          # Run MCP tests
          npm install @modelcontextprotocol/inspector
          npx mcp-test ./test-scenarios.json
          
          # Cleanup
          kill $MCP_PID
```

This comprehensive usage guide provides practical examples and troubleshooting steps for effectively using the Q-MAW MCP server in various scenarios and environments.
