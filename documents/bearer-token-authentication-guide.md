# Bearer Token Authentication Guide

## Overview

Q-MAW now supports **Authorization Bearer {{token}}** authentication as the default authentication method, while maintaining backward compatibility with the existing X-API-Key authentication system.

## Authentication Methods

### 1. Bearer Token Authentication (Default)
```bash
Authorization: Bearer qmw_dev_12345678_abcdef
```

### 2. X-API-Key Authentication (Legacy)
```bash
X-API-Key: qmw_dev_12345678_abcdef
```

## Configuration

### Environment Variables

```bash
# Authentication method: "bearer", "api_key", "both"
AUTH_METHOD=bearer

# Bearer token priority (when method is "both")
AUTH_BEARER_PRIORITY=true

# Require authentication for all endpoints
AUTH_REQUIRE_AUTH=true

# Skip authentication for these paths (comma-separated)
AUTH_SKIP_PATHS="/health,/api,/sse/stats"
```

### Environment-Specific Defaults

#### Development Environment
- **Method**: `both` (supports both Bearer and API key)
- **Bearer Priority**: `true` (Bearer token checked first)
- **Require Auth**: `false` (authentication optional)
- **Skip Paths**: `/health`, `/api`, `/sse/stats`, `/`

#### Staging Environment
- **Method**: `bearer` (Bearer token only)
- **Bearer Priority**: `true`
- **Require Auth**: `true` (authentication required)
- **Skip Paths**: `/health`, `/api`, `/sse/stats`

#### Production Environment
- **Method**: `bearer` (Bearer token only)
- **Bearer Priority**: `true`
- **Require Auth**: `true` (authentication required)
- **Skip Paths**: `/health`, `/api`, `/sse/stats`

## API Usage Examples

### 1. Bearer Token Authentication

#### cURL Example
```bash
curl -X POST http://localhost:9005/weather-assistant \
  -H "Authorization: Bearer qmw_dev_12345678_abcdef" \
  -H "Content-Type: application/json" \
  -d '{"input": {"location": "New York", "question": "What is the weather today?"}}'
```

#### JavaScript Example
```javascript
const response = await fetch('http://localhost:9005/weather-assistant', {
  method: 'POST',
  headers: {
    'Authorization': 'Bearer qmw_dev_12345678_abcdef',
    'Content-Type': 'application/json'
  },
  body: JSON.stringify({
    input: {
      location: 'New York',
      question: 'What is the weather today?'
    }
  })
});
```

#### Python Example
```python
import requests

headers = {
    'Authorization': 'Bearer qmw_dev_12345678_abcdef',
    'Content-Type': 'application/json'
}

data = {
    'input': {
        'location': 'New York',
        'question': 'What is the weather today?'
    }
}

response = requests.post(
    'http://localhost:9005/weather-assistant',
    headers=headers,
    json=data
)
```

### 2. X-API-Key Authentication (Legacy)

#### cURL Example
```bash
curl -X POST http://localhost:9005/weather-assistant \
  -H "X-API-Key: qmw_dev_12345678_abcdef" \
  -H "Content-Type: application/json" \
  -d '{"input": {"location": "New York", "question": "What is the weather today?"}}'
```

## Authentication Flow

### 1. Bearer Token Priority (Default)
1. Check `Authorization: Bearer <token>` header
2. If not found, fallback to `X-API-Key: <token>` header
3. Validate token using API key manager
4. Check rate limits and permissions
5. Store user context in request

### 2. API Key Priority (Legacy)
1. Check `X-API-Key: <token>` header
2. If not found, fallback to `Authorization: Bearer <token>` header
3. Validate token using API key manager
4. Check rate limits and permissions
5. Store user context in request

## Token Format

### Current Token Format
```
qmw_{environment}_{user_id_8_chars}_{random_12_chars}
```

### Examples
- **Development**: `qmw_dev_12345678_abcdef123456`
- **Staging**: `qmw_staging_87654321_fedcba654321`
- **Production**: `qmw_prod_11223344_a1b2c3d4e5f6`

## Error Responses

### Missing Authentication Token
```json
{
  "error": "Authorization Bearer token or X-API-Key required",
  "code": "MISSING_AUTH_TOKEN",
  "timestamp": "2024-01-15T10:30:00Z"
}
```

### Invalid Token
```json
{
  "error": "Invalid token",
  "code": "INVALID_TOKEN",
  "timestamp": "2024-01-15T10:30:00Z"
}
```

### Rate Limit Exceeded
```json
{
  "error": "Rate limit exceeded",
  "code": "RATE_LIMIT_EXCEEDED",
  "timestamp": "2024-01-15T10:30:00Z"
}
```

## API Documentation

### Authentication Information
When you call the `/api` endpoint, you'll receive authentication configuration:

```json
{
  "authentication": {
    "method": "bearer",
    "bearer_priority": true,
    "require_auth": true,
    "skip_paths": ["/health", "/api", "/sse/stats"],
    "examples": {
      "bearer_token": "Authorization: Bearer qmw_dev_12345678_abcdef",
      "api_key": "X-API-Key: qmw_dev_12345678_abcdef"
    }
  }
}
```

## Migration Guide

### From X-API-Key to Bearer Token

#### Step 1: Update Client Code
Replace X-API-Key headers with Authorization Bearer headers:

```javascript
// Before
headers: {
  'X-API-Key': 'qmw_dev_12345678_abcdef'
}

// After
headers: {
  'Authorization': 'Bearer qmw_dev_12345678_abcdef'
}
```

#### Step 2: Test Both Methods
During transition, both methods are supported:

```javascript
// Both methods work during transition
headers: {
  'Authorization': 'Bearer qmw_dev_12345678_abcdef',
  'X-API-Key': 'qmw_dev_12345678_abcdef'  // Fallback
}
```

#### Step 3: Remove Legacy Code
Once Bearer tokens are working, remove X-API-Key headers:

```javascript
// Final implementation
headers: {
  'Authorization': 'Bearer qmw_dev_12345678_abcdef'
}
```

## Security Considerations

### Bearer Token Security
- Tokens are validated using the same API key manager
- Rate limiting applies to both authentication methods
- Token expiration and revocation work the same way
- User permissions and context are preserved

### CORS Configuration
The server now includes proper CORS headers for Bearer tokens:

```http
Access-Control-Allow-Headers: Content-Type, Authorization, X-API-Key
Access-Control-Allow-Credentials: true
```

## Testing

### Test Bearer Token Authentication
```bash
# Test with Bearer token
curl -X POST http://localhost:9005/weather-assistant \
  -H "Authorization: Bearer qmw_dev_12345678_abcdef" \
  -H "Content-Type: application/json" \
  -d '{"input": {"location": "New York", "question": "What is the weather today?"}}'

# Test with X-API-Key (should still work)
curl -X POST http://localhost:9005/weather-assistant \
  -H "X-API-Key: qmw_dev_12345678_abcdef" \
  -H "Content-Type: application/json" \
  -d '{"input": {"location": "New York", "question": "What is the weather today?"}}'
```

### Test API Documentation
```bash
curl http://localhost:9005/api | jq '.authentication'
```

## Troubleshooting

### Common Issues

#### 1. "Missing Auth Token" Error
- Ensure you're including either `Authorization: Bearer <token>` or `X-API-Key: <token>` header
- Check that the header name is correct (case-sensitive)

#### 2. "Invalid Token" Error
- Verify the token format: `qmw_{env}_{user_id}_{random}`
- Check that the token hasn't expired
- Ensure the token is active in the database

#### 3. CORS Issues
- Make sure your client includes `Authorization` in the allowed headers
- Check that `Access-Control-Allow-Credentials: true` is set

### Debug Mode
Enable debug logging to see authentication details:

```bash
export LOG_LEVEL=debug
make run
```

## Best Practices

### 1. Use Bearer Tokens for New Integrations
- Bearer tokens are the recommended authentication method
- They follow standard OAuth 2.0 Bearer token format
- Better compatibility with modern HTTP clients

### 2. Gradual Migration
- Start using Bearer tokens for new features
- Gradually migrate existing X-API-Key usage
- Keep both methods during transition period

### 3. Token Management
- Store tokens securely (environment variables, secret managers)
- Implement token rotation for enhanced security
- Monitor token usage and rate limits

### 4. Error Handling
- Always check for authentication errors in your client code
- Implement retry logic for rate limit errors
- Handle token expiration gracefully

This implementation provides a smooth transition from X-API-Key to Bearer token authentication while maintaining full backward compatibility.
