# AI Agent API Usage Guide

## Overview

The Q-MAW AI Agent API provides a complete AI agent pattern with session management, user tracking, chat history, conversation memory, user preferences, context awareness, and API key authentication.

## Architecture

The AI Agent system consists of:

- **User Management**: Create, read, update, delete users
- **Session Management**: Track user sessions with tokens
- **Chat Management**: Manage conversation threads
- **Message Management**: Store and retrieve chat messages
- **Context Memory**: Long-term memory and user preferences
- **API Key Authentication**: Secure API access
- **AI Conversation**: Context-aware AI responses

## Authentication

All AI Agent endpoints require API key authentication via the `X-API-Key` header:

```bash
curl -H "X-API-Key: your-api-key-here" \
     -H "Content-Type: application/json" \
     http://localhost:9005/ai-agent/users
```

## API Endpoints

### User Management

#### Create User
```bash
POST /ai-agent/users
Content-Type: application/json
X-API-Key: your-api-key

{
  "username": "john_doe",
  "email": "john@example.com",
  "password": "secure_password",
  "preferences": {
    "theme": "dark",
    "language": "en"
  }
}
```

#### Get User
```bash
GET /ai-agent/users/{user_id}
X-API-Key: your-api-key
```

#### Update User
```bash
PUT /ai-agent/users/{user_id}
Content-Type: application/json
X-API-Key: your-api-key

{
  "username": "john_doe_updated",
  "email": "john.updated@example.com",
  "preferences": {
    "theme": "light",
    "language": "es"
  }
}
```

#### Delete User
```bash
DELETE /ai-agent/users/{user_id}
X-API-Key: your-api-key
```

### Session Management

#### Create Session
```bash
POST /ai-agent/sessions
Content-Type: application/json
X-API-Key: your-api-key

{
  "user_id": "user-uuid",
  "expires_in_hours": 24
}
```

#### Get Session
```bash
GET /ai-agent/sessions/{token}
X-API-Key: your-api-key
```

#### Delete Session
```bash
DELETE /ai-agent/sessions/{token}
X-API-Key: your-api-key
```

### Chat Management

#### Create Chat
```bash
POST /ai-agent/chats
Content-Type: application/json
X-API-Key: your-api-key

{
  "title": "My Conversation"
}
```

#### List Chats
```bash
GET /ai-agent/chats
X-API-Key: your-api-key
```

#### Get Chat
```bash
GET /ai-agent/chats/{chat_id}
X-API-Key: your-api-key
```

#### Delete Chat
```bash
DELETE /ai-agent/chats/{chat_id}
X-API-Key: your-api-key
```

### Message Management

#### Create Message
```bash
POST /ai-agent/chats/{chat_id}/messages
Content-Type: application/json
X-API-Key: your-api-key

{
  "content": "Hello, how are you?",
  "sender": "user"
}
```

#### List Messages
```bash
GET /ai-agent/chats/{chat_id}/messages
X-API-Key: your-api-key
```

### AI Conversation

#### New Conversation (without specific chat)
```bash
POST /ai-agent/conversation
Content-Type: application/json
X-API-Key: your-api-key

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

#### Conversation with Chat
```bash
POST /ai-agent/conversation/{chat_id}
Content-Type: application/json
X-API-Key: your-api-key

{
  "message": "Can you help me with this problem?",
  "context": {
    "previous_topic": "programming"
  }
}
```

### Context Memory

#### Get Context
```bash
GET /ai-agent/context/{user_id}
X-API-Key: your-api-key
```

#### Update Context
```bash
PUT /ai-agent/context/{user_id}
Content-Type: application/json
X-API-Key: your-api-key

{
  "key": "favorite_food",
  "value": "pizza"
}
```

#### Delete Context
```bash
DELETE /ai-agent/context/{user_id}/{key}
X-API-Key: your-api-key
```

### API Key Management

#### Create API Key
```bash
POST /ai-agent/api-keys
Content-Type: application/json
X-API-Key: your-api-key

{
  "name": "My App Key",
  "expires_in_days": 30
}
```

#### List API Keys
```bash
GET /ai-agent/api-keys
X-API-Key: your-api-key
```

#### Delete API Key
```bash
DELETE /ai-agent/api-keys/{api_key_id}
X-API-Key: your-api-key
```

## Response Format

All API responses follow this format:

```json
{
  "data": { ... },
  "message": "Success message",
  "timestamp": "2024-01-01T00:00:00Z"
}
```

Error responses:

```json
{
  "error": "Error description",
  "code": "ERROR_CODE",
  "timestamp": "2024-01-01T00:00:00Z"
}
```

## AI Agent Features

### 1. Session Management
- **Purpose**: Track user sessions and maintain state
- **Features**: Token-based authentication, session expiration, user context
- **Use Cases**: Web applications, mobile apps, API clients

### 2. User Tracking
- **Purpose**: Identify and manage users
- **Features**: User profiles, preferences, authentication
- **Use Cases**: Multi-user applications, personalization

### 3. Chat History
- **Purpose**: Store and retrieve conversation history
- **Features**: Threaded conversations, message persistence, search
- **Use Cases**: Chat applications, support systems, documentation

### 4. Conversation Memory
- **Purpose**: AI remembers previous interactions
- **Features**: Context building, memory persistence, conversation continuity
- **Use Cases**: Long conversations, complex problem solving, personal assistants

### 5. User Preferences
- **Purpose**: Store user-specific settings and preferences
- **Features**: Customizable behavior, personalization, settings persistence
- **Use Cases**: Personalized experiences, user customization

### 6. Context Awareness
- **Purpose**: AI understands and uses context from previous interactions
- **Features**: Context building, memory integration, intelligent responses
- **Use Cases**: Smart assistants, contextual help, intelligent automation

## Example Usage

### Complete AI Agent Workflow

1. **Create User**
```bash
curl -X POST http://localhost:9005/ai-agent/users \
  -H "X-API-Key: your-api-key" \
  -H "Content-Type: application/json" \
  -d '{
    "username": "alice",
    "email": "alice@example.com",
    "password": "password123",
    "preferences": {
      "theme": "dark",
      "language": "en"
    }
  }'
```

2. **Create API Key for User**
```bash
curl -X POST http://localhost:9005/ai-agent/api-keys \
  -H "X-API-Key: your-api-key" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Alice App Key",
    "expires_in_days": 30
  }'
```

3. **Create Chat**
```bash
curl -X POST http://localhost:9005/ai-agent/chats \
  -H "X-API-Key: alice-api-key" \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Programming Help"
  }'
```

4. **Start Conversation**
```bash
curl -X POST http://localhost:9005/ai-agent/conversation/chat-id \
  -H "X-API-Key: alice-api-key" \
  -H "Content-Type: application/json" \
  -d '{
    "message": "I need help with Go programming",
    "context": {
      "experience_level": "beginner",
      "project_type": "web_api"
    }
  }'
```

5. **Continue Conversation**
```bash
curl -X POST http://localhost:9005/ai-agent/conversation/chat-id \
  -H "X-API-Key: alice-api-key" \
  -H "Content-Type: application/json" \
  -d '{
    "message": "How do I handle errors in Go?",
    "context": {
      "previous_topic": "go_programming"
    }
  }'
```

6. **Update Context Memory**
```bash
curl -X PUT http://localhost:9005/ai-agent/context/user-id \
  -H "X-API-Key: alice-api-key" \
  -H "Content-Type: application/json" \
  -d '{
    "key": "learning_go",
    "value": "true"
  }'
```

## Error Handling

Common error codes:

- `MISSING_API_KEY`: API key not provided
- `INVALID_API_KEY`: Invalid or expired API key
- `INVALID_REQUEST`: Invalid request format
- `USER_NOT_FOUND`: User not found
- `CHAT_NOT_FOUND`: Chat not found
- `SESSION_NOT_FOUND`: Session not found
- `CONVERSATION_FAILED`: AI conversation failed

## Best Practices

1. **API Key Security**: Store API keys securely, rotate regularly
2. **Context Management**: Use context to provide better AI responses
3. **Session Management**: Implement proper session cleanup
4. **Error Handling**: Handle all error responses gracefully
5. **Rate Limiting**: Implement rate limiting for production use
6. **Logging**: Log all API interactions for debugging

## Integration Examples

### JavaScript/Node.js
```javascript
const axios = require('axios');

const apiClient = axios.create({
  baseURL: 'http://localhost:9005/ai-agent',
  headers: {
    'X-API-Key': 'your-api-key',
    'Content-Type': 'application/json'
  }
});

// Create user
const user = await apiClient.post('/users', {
  username: 'john_doe',
  email: 'john@example.com',
  password: 'password123'
});

// Start conversation
const response = await apiClient.post('/conversation', {
  message: 'Hello, how are you?',
  context: { location: 'New York' }
});
```

### Python
```python
import requests

headers = {
    'X-API-Key': 'your-api-key',
    'Content-Type': 'application/json'
}

# Create user
response = requests.post(
    'http://localhost:9005/ai-agent/users',
    headers=headers,
    json={
        'username': 'jane_doe',
        'email': 'jane@example.com',
        'password': 'password123'
    }
)

# Start conversation
response = requests.post(
    'http://localhost:9005/ai-agent/conversation',
    headers=headers,
    json={
        'message': 'Hello, how are you?',
        'context': {'location': 'San Francisco'}
    }
)
```

## Database Schema

The AI Agent system uses the following database tables:

- `users`: User accounts and profiles
- `sessions`: User session management
- `chats`: Conversation threads
- `messages`: Individual chat messages
- `context_memory`: Long-term context and preferences
- `api_keys`: API key management

See `migrations/001_ai_agent_schema.sql` for the complete schema.

## Development vs Production

### Development Mode
- API keys are optional for basic endpoints
- Detailed error messages
- Debug logging enabled

### Production Mode
- API keys required for all AI agent endpoints
- Sanitized error messages
- Performance logging

## Monitoring and Analytics

The AI Agent API provides:

- Request/response logging
- Performance metrics
- Error tracking
- User activity monitoring
- Conversation analytics

Access monitoring data via the `/sse/stats` endpoint for real-time metrics.
