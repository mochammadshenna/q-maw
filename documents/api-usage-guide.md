# API Usage Guide for Q-MAW

## Overview

Q-MAW provides a comprehensive REST API for AI-powered menu management in the hospitality industry. This guide covers all available endpoints, request/response formats, and usage examples.

## Base Configuration

### Server Information

- **Base URL**: `http://localhost:9005` (default)
- **Content-Type**: `application/json`
- **Environment**: Configurable via `GENKIT_ENV`

### Authentication

Q-MAW supports multiple authentication methods:

#### Bearer Token Authentication (Default)
- **Authorization Header**: `Authorization: Bearer <token>`
- **JWT Token Generation**: `POST /auth/token`
- **Token Refresh**: `POST /auth/refresh`
- **Token Validation**: `POST /auth/validate`

#### API Key Authentication (Alternative)
- **API Key Header**: `X-API-Key: your-api-key-here`
- **Query Parameter**: `?api_key=your-api-key-here`

#### Environment-Based Configuration
- **Development Mode (`GENKIT_ENV=dev`)**: Optional authentication
- **Production Mode**: Authentication required
- **Bearer Token Priority**: Bearer tokens take precedence over API keys

**Headers:**
```
Authorization: Bearer <jwt-token>
X-API-Key: your-api-key-here
```

## Request/Response Format

### Standard Request Format

All flow endpoints expect requests in the following format:

```json
{
  "input": {
    // Flow-specific input parameters
  }
}
```

### Standard Response Format

All flow endpoints return responses in the following format:

```json
{
  "result": {
    // Flow-specific output
  },
  "execution_time_ms": 1250,
  "flow_name": "menu-assistant"
}
```

### Error Response Format

Error responses follow this format:

```json
{
  "error": "Error message description",
  "code": "ERROR_CODE",
  "timestamp": "2025-01-05T10:30:00Z",
  "request_id": "req_123456789"
}
```

## API Endpoints

### Core Endpoints

#### Health Check

**GET** `/health`

Returns server health status and system information.

**Response:**

```json
{
  "status": "healthy",
  "timestamp": "2025-01-05T10:30:00Z",
  "version": "1.0.0",
  "environment": "development",
  "uptime": "2h 15m 30s"
}
```

**Example:**

```bash
curl http://localhost:9005/health
```

#### API Documentation

**GET** `/api`

Returns comprehensive API documentation including all available flows and endpoints.

**Response:**
```json
{
  "name": "Q-MAW Hybrid API",
  "version": "1.0.0",
  "description": "AI-powered developer management system with hybrid architecture",
  "architecture": {
    "http_server": "REST API + Server-Sent Events",
    "mcp_server": "Model Context Protocol for AI assistants",
    "sse_enabled": true
  },
  "endpoints": {
    "health": "GET /health",
    "api_doc": "GET /api",
    "flows": "POST /{flow-name}",
    "sse": "GET /sse?user_type={type}&channels={channels}",
    "sse_stats": "GET /sse/stats"
  },
  "flows": [
    "chat", "code-review", "development-workflow", "dotprompt-menu-assistant",
    "dotprompt-menu-generator", "dotprompt-vision-reader", "emergency-announcement-tts",
    "generate", "generate-multimodal", "generate-streaming", "generate-structured",
    "guest-voice-request-stt", "guest-welcome-tts", "hotel-announcement-tts",
    "image-optimization", "menu-assistant", "menu-item-generator", "multilingual-tts",
    "new-command-generator", "project-structure-generator", "rag-menu",
    "room-service-tts", "static-menu", "testing-standards", "tool-menu",
    "vanilla", "vision-menu", "vision-menu-reader", "voice-command-processing",
    "vue-project-standards"
  ],
  "ai_agent_endpoints": {
    "users": {
      "create": "POST /ai-agent/users",
      "get": "GET /ai-agent/users/:id",
      "update": "PUT /ai-agent/users/:id",
      "delete": "DELETE /ai-agent/users/:id"
    },
    "sessions": {
      "create": "POST /ai-agent/sessions",
      "get": "GET /ai-agent/sessions/:token",
      "delete": "DELETE /ai-agent/sessions/:token"
    },
    "chats": {
      "create": "POST /ai-agent/chats",
      "get": "GET /ai-agent/chats/:id",
      "delete": "DELETE /ai-agent/chats/:id",
      "list": "GET /ai-agent/chats"
    },
    "messages": {
      "create": "POST /ai-agent/chats/:id/messages",
      "list": "GET /ai-agent/chats/:id/messages"
    },
    "conversation": {
      "new": "POST /ai-agent/conversation",
      "chat": "POST /ai-agent/conversation/:chat_id"
    },
    "context": {
      "get": "GET /ai-agent/context/:user_id",
      "update": "PUT /ai-agent/context/:user_id",
      "delete": "DELETE /ai-agent/context/:user_id/:key"
    },
    "api_keys": {
      "create": "POST /ai-agent/api-keys",
      "list": "GET /ai-agent/api-keys",
      "delete": "DELETE /ai-agent/api-keys/:id"
    }
  }
}
```

**Example:**
```bash
curl http://localhost:9005/api
```

### Server-Sent Events (SSE)

#### SSE Connection

**GET** `/sse`

Establishes a Server-Sent Events connection for real-time updates.

**Parameters:**
- `user_type` (query): Type of user (guest, staff, manager, admin)
- `channels` (query): Comma-separated list of channels to subscribe to

**Example:**
```bash
curl -N http://localhost:9005/sse?user_type=guest&channels=menu_update,order_status
```

#### SSE Statistics

**GET** `/sse/stats`

Returns statistics about active SSE connections.

**Response:**
```json
{
  "active_connections": 5,
  "total_connections": 127,
  "channels": {
    "menu_update": 2,
    "order_status": 3,
    "notification": 1
  },
  "uptime": "2h 15m 30s"
}
```

### AI Agent Endpoints

The Q-MAW server includes a complete AI Agent API for session management, chat history, and context memory.

#### User Management

**POST** `/ai-agent/users`
Create a new user account.

**GET** `/ai-agent/users/:id`
Retrieve user information by ID.

**PUT** `/ai-agent/users/:id`
Update user information.

**DELETE** `/ai-agent/users/:id`
Delete a user account.

#### Session Management

**POST** `/ai-agent/sessions`
Create a new user session.

**GET** `/ai-agent/sessions/:token`
Retrieve session information by token.

**DELETE** `/ai-agent/sessions/:token`
Invalidate a session.

#### Chat Management

**POST** `/ai-agent/chats`
Create a new chat conversation.

**GET** `/ai-agent/chats/:id`
Retrieve chat information.

**GET** `/ai-agent/chats`
List all chats for a user.

**DELETE** `/ai-agent/chats/:id`
Delete a chat conversation.

#### Message Management

**POST** `/ai-agent/chats/:id/messages`
Send a message in a chat.

**GET** `/ai-agent/chats/:id/messages`
Retrieve chat message history.

#### AI Conversation

**POST** `/ai-agent/conversation`
Start a new AI conversation.

**POST** `/ai-agent/conversation/:chat_id`
Continue an existing conversation.

#### Context Memory

**GET** `/ai-agent/context/:user_id`
Retrieve user's context memory.

**PUT** `/ai-agent/context/:user_id`
Update user's context memory.

**DELETE** `/ai-agent/context/:user_id/:key`
Delete specific context memory entry.

#### API Key Management

**POST** `/ai-agent/api-keys`
Generate a new API key.

**GET** `/ai-agent/api-keys`
List all API keys for a user.

**DELETE** `/ai-agent/api-keys/:id`
Revoke an API key.

### Flow Execution

**POST** `/{flowName}`

Execute a specific AI flow with provided input parameters. All 30 flows are available as direct endpoints.

**Important Note**: Currently, all flows return a basic success response with the input echoed back. The actual AI processing and specific outputs are not yet fully implemented in the current version.

**Parameters:**

- `flowName` (path): Name of the flow to execute

**Request Body:**

```json
{
  "input": {
    // Flow-specific input parameters
  }
}
```

**Response:**

```json
{
  "result": {
    "input": {
      // Echo of input parameters
    },
    "message": "Flow 'menu-assistant' executed successfully",
    "status": "completed"
  },
  "execution_time_ms": 0,
  "flow_name": "menu-assistant"
}
```

### Available Flows

Q-MAW provides **38 AI-powered flows** for comprehensive hospitality management:

#### Complete Flow List

| Flow Name | Endpoint | Description |
|-----------|----------|-------------|
| `chat` | `POST /chat` | General AI chat and conversation |
| `code-review` | `POST /code-review` | Comprehensive code review with hospitality standards |
| `development-workflow` | `POST /development-workflow` | Development guidance and workflow management |
| `dotprompt-menu-assistant` | `POST /dotprompt-menu-assistant` | Advanced menu assistant with dotprompt |
| `dotprompt-menu-generator` | `POST /dotprompt-menu-generator` | Advanced menu generation with dotprompt |
| `dotprompt-vision-reader` | `POST /dotprompt-vision-reader` | Advanced vision processing with dotprompt |
| `emergency-announcement-tts` | `POST /emergency-announcement-tts` | Emergency announcement text-to-speech |
| `generate` | `POST /generate` | General content generation |
| `generate-multimodal` | `POST /generate-multimodal` | Multimodal content generation (text + images) |
| `generate-streaming` | `POST /generate-streaming` | Real-time streaming text generation |
| `generate-structured` | `POST /generate-structured` | Structured JSON output generation |
| `guest-voice-request-stt` | `POST /guest-voice-request-stt` | Guest voice request speech-to-text |
| `guest-welcome-tts` | `POST /guest-welcome-tts` | Guest welcome text-to-speech |
| `hotel-announcement-tts` | `POST /hotel-announcement-tts` | Hotel announcement text-to-speech |
| `image-optimization` | `POST /image-optimization` | Image optimization and processing |
| `menu-assistant` | `POST /menu-assistant` | Intelligent menu recommendations |
| `menu-item-generator` | `POST /menu-item-generator` | Creative menu item generation |
| `multilingual-tts` | `POST /multilingual-tts` | Multilingual text-to-speech |
| `new-command-generator` | `POST /new-command-generator` | Command generation for development |
| `project-structure-generator` | `POST /project-structure-generator` | Project structure generation |
| `rag-menu` | `POST /rag-menu` | RAG-powered menu assistance |
| `room-service-tts` | `POST /room-service-tts` | Room service text-to-speech |
| `static-menu` | `POST /static-menu` | Static menu management |
| `testing-standards` | `POST /testing-standards` | Testing strategies and standards |
| `tool-menu` | `POST /tool-menu` | Tool-based menu management |
| `vanilla` | `POST /vanilla` | Simple text generation |
| `vision-menu` | `POST /vision-menu` | Vision-based menu processing |
| `vision-menu-reader` | `POST /vision-menu-reader` | Menu image analysis and reading |
| `voice-command-processing` | `POST /voice-command-processing` | Voice command processing |
| `vue-project-standards` | `POST /vue-project-standards` | Vue.js project standards |
| `weather-assistant` | `POST /weather-assistant` | Weather information and recommendations |
| `hotel-details` | `POST /hotel-details` | Get detailed hotel information |
| `hotel-search` | `POST /hotel-search` | Search and filter hotels |
| `image-analysis` | `POST /image-analysis` | Analyze images for menu or hotel content |

#### Featured Flow Examples

#### 1. Menu Assistant Flow

**POST** `/menu-assistant`

Provides intelligent menu recommendations and assistance.

**Request:**

```json
{
  "input": {
    "question": "What vegetarian options do you recommend?",
    "context": "Italian restaurant, dinner service"
  }
}
```

**Response:**

```json
{
  "result": {
    "input": {
      "question": "What vegetarian options do you recommend?",
      "context": "Italian restaurant, dinner service"
    },
    "message": "Flow 'menu-assistant' executed successfully",
    "status": "completed"
  },
  "execution_time_ms": 0,
  "flow_name": "menu-assistant"
}
```

**Example:**

```bash
curl -X POST http://localhost:9005/menu-assistant \
  -H "Content-Type: application/json" \
  -d '{
    "input": {
      "question": "What are your signature dishes?",
      "context": "Fine dining hotel restaurant"
    }
  }'
```

#### 2. Menu Item Generator Flow

**POST** `/menu-item-generator`

Generates creative menu items based on theme and requirements.

**Request:**

```json
{
  "input": {
    "theme": "Mediterranean",
    "category": "appetizer",
    "dietary_restrictions": ["gluten-free"],
    "price_range": "premium"
  }
}
```

**Response:**

```json
{
  "result": {
    "input": {
      "theme": "Mediterranean",
      "category": "appetizer",
      "dietary_restrictions": ["gluten-free"],
      "price_range": "premium"
    },
    "message": "Flow 'menu-item-generator' executed successfully",
    "status": "completed"
  },
  "execution_time_ms": 0,
  "flow_name": "menu-item-generator"
}
```

#### 3. Vision Menu Reader Flow

**POST** `/vision-menu-reader`

Analyzes menu images and extracts structured information.

**Request:**

```json
{
  "input": {
    "imageUrl": "https://example.com/menu-image.jpg",
    "question": "Extract all menu items with prices"
  }
}
```

**Response:**

```json
{
  "result": {
    "extractedText": "APPETIZERS\nCaesar Salad - $12\nBruschetta - $8\nMAIN COURSES\nGrilled Salmon - $28\nBeef Tenderloin - $35",
    "answer": "I found 4 menu items: Caesar Salad ($12), Bruschetta ($8), Grilled Salmon ($28), and Beef Tenderloin ($35)"
  }
}
```

#### 4. Code Review Flow

**POST** `/code-review`

Performs comprehensive code review with hospitality industry standards.

**Request:**

```json
{
  "input": {
    "code": "function calculateMenuPrice(basePrice, tax) { return basePrice + tax; }",
    "language": "javascript",
    "framework": "node",
    "standards": "hospitality industry best practices"
  }
}
```

**Response:**

```json
{
  "result": {
    "output": {
      "score": 7,
      "issues": [
        "Missing input validation for price parameters",
        "No error handling for invalid tax rates"
      ],
      "suggestions": [
        "Add parameter validation to ensure positive numbers",
        "Consider currency formatting for hospitality applications",
        "Add JSDoc documentation for API clarity"
      ],
      "compliance": "Partially compliant with hospitality standards",
      "improvements": [
        "Implement proper price validation",
        "Add currency handling",
        "Include tax calculation validation"
      ]
    }
  }
}
```

#### 5. Development Workflow Flow

**POST** `/flow/development-workflow`

Provides guidance for development tasks and project workflows.

**Request:**

```json
{
  "input": {
    "task": "implement user authentication",
    "projectType": "hospitality management system",
    "currentStep": "planning"
  }
}
```

**Response:**

```json
{
  "result": {
    "output": {
      "nextSteps": [
        "Design user roles (guest, staff, manager, admin)",
        "Choose authentication method (JWT, OAuth)",
        "Implement secure password policies",
        "Add session management for guest services"
      ],
      "checklist": [
        "Define user permissions matrix",
        "Set up secure password hashing",
        "Implement role-based access control",
        "Add audit logging for security compliance"
      ],
      "commands": [
        "go mod init auth-service",
        "go get github.com/golang-jwt/jwt/v5",
        "go get golang.org/x/crypto/bcrypt"
      ],
      "testing": "Implement unit tests for authentication logic and integration tests for login flows"
    }
  }
}
```

#### 6. Testing Standards Flow

**POST** `/flow/testing-standards`

Generates testing strategies and standards for hospitality applications.

**Request:**

```json
{
  "input": {
    "component": "menu-management-api",
    "testType": "integration",
    "framework": "go"
  }
}
```

**Response:**

```json
{
  "result": {
    "output": {
      "testPlan": "Comprehensive integration testing for menu management API endpoints",
      "testCases": [
        "Test menu item creation with valid data",
        "Test menu item retrieval by ID",
        "Test menu filtering by dietary restrictions",
        "Test error handling for invalid menu data"
      ],
      "commands": [
        "go test -v ./tests/integration/",
        "go test -cover ./internal/api/",
        "go test -race ./..."
      ],
      "coverage": "Aim for 80%+ code coverage with focus on business logic"
    }
  }
}
```

#### 7. Generate Multimodal Flow

**POST** `/flow/generate-multimodal`

Generates content combining text and images for hospitality marketing.

**Request:**

```json
{
  "input": {
    "imageUrl": "https://example.com/dish-image.jpg",
    "prompt": "Create a marketing description for this dish"
  }
}
```

#### 8. Generate Streaming Flow

**POST** `/flow/generate-streaming`

Provides real-time streaming text generation for interactive experiences.

**Request:**

```json
{
  "input": {
    "prompt": "Describe the ambiance of a luxury hotel restaurant"
  }
}
```

#### 9. Generate Structured Flow

**POST** `/flow/generate-structured`

Generates structured JSON output for menu items and hospitality data.

**Request:**

```json
{
  "input": {
    "prompt": "Create a menu item for a seafood special"
  }
}
```

**Response:**

```json
{
  "result": {
    "output": {
      "title": "Pan-Seared Atlantic Salmon",
      "description": "Fresh Atlantic salmon with lemon herb butter, served with roasted vegetables and wild rice pilaf",
      "price": 32.00,
      "category": "main_course",
      "available": true,
      "preparation_time": 25,
      "allergens": ["fish"],
      "dietary_tags": ["gluten_free", "dairy_free_option"]
    }
  }
}
```

### Vanilla Endpoint

**POST** `/vanilla`

Simple text generation endpoint for quick queries.

**Request:**

```json
{
  "input": {
    "question": "What makes a great hotel restaurant?"
  }
}
```

**Response:**

```json
{
  "result": {
    "input": {
      "question": "What makes a great hotel restaurant?"
    },
    "message": "Flow 'vanilla' executed successfully",
    "status": "completed"
  },
  "execution_time_ms": 0,
  "flow_name": "vanilla"
}
```

## Error Handling

### Standard Error Response

```json
{
  "error": "Error message description",
  "code": "ERROR_CODE",
  "timestamp": "2025-01-05T10:30:00Z",
  "request_id": "req_123456789"
}
```

### Common Error Codes

- **400 Bad Request**: Invalid input parameters
- **404 Not Found**: Flow or endpoint not found
- **500 Internal Server Error**: Server processing error
- **503 Service Unavailable**: AI service temporarily unavailable

### Example Error Response

```json
{
  "error": "Invalid flow name provided",
  "code": "INVALID_FLOW",
  "timestamp": "2025-01-05T10:30:00Z",
  "details": {
    "available_flows": [
      "menu-assistant",
      "menu-item-generator",
      "vision-menu-reader"
    ]
  }
}
```

## Rate Limiting

Current implementation does not include rate limiting. For production use, implement appropriate rate limiting based on:

- API key or user authentication
- Endpoint-specific limits
- AI service quota management

## Performance Considerations

### Response Times

- Simple flows: < 500ms
- AI-powered flows: 1-5 seconds
- Vision processing: 2-8 seconds
- Complex generation: 5-15 seconds

### Optimization Tips

1. Use caching for frequently requested menu items
2. Implement request batching for multiple operations
3. Use streaming endpoints for real-time user interactions
4. Monitor AI service quotas and implement fallbacks

## SDK and Integration Examples

## JWT Token Authentication Endpoints

### Generate Token Pair
```http
POST /auth/token
Content-Type: application/json

{
  "email": "user@example.com"
}
```

**Response:**
```json
{
  "success": true,
  "data": {
    "access_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "refresh_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "token_type": "Bearer",
    "expires_in": 86400,
    "user_id": "user-uuid",
    "email": "user@example.com",
    "generated_at": "2024-01-01T00:00:00Z"
  },
  "message": "Token pair generated successfully"
}
```

### Refresh Token
```http
POST /auth/refresh
Content-Type: application/json

{
  "refresh_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
}
```

**Response:**
```json
{
  "success": true,
  "data": {
    "access_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "refresh_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "token_type": "Bearer",
    "expires_in": 86400,
    "user_id": "user-uuid",
    "email": "user@example.com"
  },
  "message": "Token refreshed successfully"
}
```

### Validate Token
```http
POST /auth/validate
Content-Type: application/json

{
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
}
```

**Response:**
```json
{
  "success": true,
  "data": {
    "user_id": "user-uuid",
    "email": "user@example.com",
    "key_id": "key-uuid",
    "permissions": ["chat_sessions", "code_review"],
    "expires_at": "2024-01-02T00:00:00Z",
    "issued_at": "2024-01-01T00:00:00Z"
  },
  "message": "Token is valid"
}
```

### Get Current User Info
```http
GET /auth/me
Authorization: Bearer <token>
```

**Response:**
```json
{
  "success": true,
  "data": {
    "user_id": "user-uuid",
    "email": "user@example.com",
    "permissions": ["chat_sessions", "code_review"]
  },
  "message": "Token info retrieved successfully"
}
```

## AI Agent API Endpoints

### User Management
```http
POST /ai-agent/users
Authorization: Bearer <token>
Content-Type: application/json

{
  "email": "user@example.com",
  "name": "John Doe",
  "preferences": {
    "dietary_restrictions": ["vegetarian"],
    "language": "en"
  }
}
```

### Session Management
```http
POST /ai-agent/sessions
Authorization: Bearer <token>
Content-Type: application/json

{
  "user_id": "user-uuid",
  "session_type": "chat"
}
```

### Chat Management
```http
POST /ai-agent/chats
Authorization: Bearer <token>
Content-Type: application/json

{
  "session_id": "session-uuid",
  "title": "My Conversation"
}
```

### Message Management
```http
POST /ai-agent/chats/{chat_id}/messages
Authorization: Bearer <token>
Content-Type: application/json

{
  "content": "Hello, how are you?",
  "sender": "user"
}
```

### AI Conversation
```http
POST /ai-agent/conversation
Authorization: Bearer <token>
Content-Type: application/json

{
  "message": "What's the weather like today?",
  "context": {
    "location": "New York",
    "preferences": {
      "temperature_unit": "fahrenheit"
    }
  }
}
```

## Client Examples

### Go Client Example

```go
package main

import (
    "bytes"
    "encoding/json"
    "fmt"
    "net/http"
    
    "github.com/firebase/genkit/go/core/logger"
)

type QMAWClient struct {
    BaseURL     string
    Client      *http.Client
    BearerToken string
    APIKey      string
}

func (c *QMAWClient) ExecuteFlow(ctx context.Context, flowName string, input interface{}) (map[string]interface{}, error) {
    reqBody, err := json.Marshal(map[string]interface{}{
        "input": input,
    })
    if err != nil {
        return nil, fmt.Errorf("failed to marshal request: %w", err)
    }

    url := fmt.Sprintf("%s/%s", c.BaseURL, flowName)
    req, err := http.NewRequest("POST", url, bytes.NewBuffer(reqBody))
    if err != nil {
        return nil, fmt.Errorf("failed to create request: %w", err)
    }
    
    req.Header.Set("Content-Type", "application/json")
    
    // Add authentication
    if c.BearerToken != "" {
        req.Header.Set("Authorization", "Bearer "+c.BearerToken)
    } else if c.APIKey != "" {
        req.Header.Set("X-API-Key", c.APIKey)
    }
    
    resp, err := c.Client.Do(req)
    if err != nil {
        logger.FromContext(ctx).Error("API request failed", "error", err, "flow", flowName)
        return nil, fmt.Errorf("API request failed: %w", err)
    }
    defer resp.Body.Close()

    var result map[string]interface{}
    if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
        return nil, fmt.Errorf("failed to decode response: %w", err)
    }

    logger.FromContext(ctx).Info("Flow executed successfully", "flow", flowName, "status", resp.StatusCode)
    return result, nil
}
```

### JavaScript/Node.js Client Example

```javascript
class QMAWClient {
    constructor(baseURL = 'http://localhost:9005', bearerToken = null, apiKey = null) {
        this.baseURL = baseURL;
        this.bearerToken = bearerToken;
        this.apiKey = apiKey;
    }

    async executeFlow(flowName, input) {
        const headers = {
            'Content-Type': 'application/json',
        };
        
        // Add authentication
        if (this.bearerToken) {
            headers['Authorization'] = `Bearer ${this.bearerToken}`;
        } else if (this.apiKey) {
            headers['X-API-Key'] = this.apiKey;
        }
        
        const response = await fetch(`${this.baseURL}/${flowName}`, {
            method: 'POST',
            headers: headers,
            body: JSON.stringify({ input }),
        });

        if (!response.ok) {
            throw new Error(`Flow execution failed: ${response.statusText}`);
        }

        return await response.json();
    }

    async getMenuRecommendation(question, context = '') {
        return this.executeFlow('menu-assistant', { question, context });
    }

    async generateMenuItem(theme, category, options = {}) {
        return this.executeFlow('menu-item-generator', {
            theme,
            category,
            ...options
        });
    }
}

// Usage example
const client = new QMAWClient();
const recommendation = await client.getMenuRecommendation(
    'What wine pairs well with salmon?',
    'Fine dining restaurant'
);
```

### Python Client Example

```python
import requests
import json
from typing import Dict, Any

class QMAWClient:
    def __init__(self, base_url: str = "http://localhost:9005"):
        self.base_url = base_url
        self.session = requests.Session()
        self.session.headers.update({"Content-Type": "application/json"})

    def execute_flow(self, flow_name: str, input_data: Dict[str, Any]) -> Dict[str, Any]:
        """Execute a Q-MAW flow with the given input."""
        url = f"{self.base_url}/{flow_name}"
        payload = {"input": input_data}
        
        response = self.session.post(url, json=payload)
        response.raise_for_status()
        
        return response.json()

    def get_menu_recommendation(self, question: str, context: str = "") -> Dict[str, Any]:
        """Get menu recommendations from the assistant."""
        return self.execute_flow("menu-assistant", {
            "question": question,
            "context": context
        })

    def analyze_menu_image(self, image_url: str, question: str = "Extract menu items") -> Dict[str, Any]:
        """Analyze a menu image using vision processing."""
        return self.execute_flow("vision-menu-reader", {
            "imageUrl": image_url,
            "question": question
        })

# Usage example
client = QMAWClient()
result = client.get_menu_recommendation(
    "What are your best appetizers?",
    "Upscale hotel restaurant"
)
print(result['result']['answer'])
```

## Monitoring and Logging

The API uses structured logging with `github.com/firebase/genkit/go/core/logger`. Log levels include:

- **Info**: Successful operations, flow executions
- **Warn**: Non-critical issues, fallback usage
- **Error**: Failed operations, system errors
- **Debug**: Detailed execution information (development only)

### Log Format Example

```json
{
  "level": "info",
  "timestamp": "2025-01-05T10:30:00Z",
  "message": "Flow execution completed",
  "flow_name": "menu-assistant",
  "duration_ms": 1250,
  "remote_addr": "127.0.0.1:54321"
}
```

## Production Deployment

### Environment Variables

```bash
# Server Configuration
GENKIT_ENV=prod
GENKIT_TELEMETRY=false
GENKIT_DEVELOPER_UI=false
SERVER_HOST=0.0.0.0
SERVER_PORT=9005

# AI Configuration
GEMINI_API_KEY=your_api_key_here
AI_MODEL_NAME=googleai/gemini-2.0-flash
AI_EMBEDDER_NAME=googleai/text-embedding-004

# Database Configuration (optional)
DATABASE_CONNECTION_STRING=postgresql://user:pass@localhost/qmaw
DATABASE_AUTO_INDEX=true
```

### Health Monitoring

Monitor these endpoints for production health:

- **GET** `/health` - Overall system health
- **GET** `/api/flows` - Available flows and their status
- Monitor response times and error rates
- Set up alerts for API availability

### Security Considerations

1. **Input Validation**: All endpoints validate input parameters
2. **Rate Limiting**: Implement per-client rate limiting
3. **Authentication**: Add API key or JWT authentication
4. **HTTPS**: Use TLS encryption in production
5. **CORS**: Configure appropriate CORS policies
6. **Logging**: Implement comprehensive audit logging

This API provides a robust foundation for hospitality industry applications with AI-powered menu management, vision processing, and intelligent assistance capabilities.
