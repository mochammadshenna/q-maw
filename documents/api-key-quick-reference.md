# API Key Quick Reference - Q-MAW

## 🔑 **API Key Format**

```
qmw_<environment>_<user_id>_<random_string>

Examples:
- qmw_dev_usr_123_abc123def456
- qmw_prod_usr_456_xyz789uvw012
- qmw_staging_usr_789_mno345pqr678
```

## 🚀 **Quick Start**

### **1. Get Your API Key**

```bash
# Create a user first
curl -X POST http://localhost:9005/api/v1/users \
  -H "Content-Type: application/json" \
  -d '{
    "email": "admin@qmaw.com",
    "name": "Q-MAW Admin",
    "preferences": {}
  }'

# Then create an API key (admin access required)
curl -X POST http://localhost:9005/api/v1/admin/api-keys \
  -H "X-API-Key: qmw_admin_key_here" \
  -H "Content-Type: application/json" \
  -d '{
    "user_id": "your_user_id",
    "key_name": "My App Key",
    "environment": "dev",
    "permissions": {
      "chat_sessions": true,
      "code_review": true,
      "menu_generation": false,
      "hotel_management": false,
      "admin_access": false,
      "read_only": false
    }
  }'
```

### **2. Use Your API Key**

```bash
# Add to all requests
curl -X POST http://localhost:9005/api/v1/agent/chat/send \
  -H "X-API-Key: qmw_dev_usr_123_abc123def456" \
  -H "Content-Type: application/json" \
  -d '{"message": "Hello!"}'
```

## 📋 **API Endpoints**

### **Public Endpoints (No Auth Required)**

- `GET /health` - Health check
- `GET /` - Root endpoint

### **User Management (Authenticated)**

- `GET /api/v1/users/me` - Get current user
- `PUT /api/v1/users/me` - Update current user
- `PUT /api/v1/users/preferences` - Update preferences
- `GET /api/v1/users/api-keys` - Get user's API keys

### **AI Agent (Authenticated + Permissions)**

- `POST /api/v1/agent/chat/start` - Start chat session
- `POST /api/v1/agent/chat/send` - Send message
- `GET /api/v1/agent/chat/history/:chat_id` - Get chat history
- `POST /api/v1/agent/code-review` - Code review
- `POST /api/v1/agent/menu/generate` - Generate menu
- `POST /api/v1/agent/hotel/query` - Hotel query

### **Admin (Admin Access Required)**

- `POST /api/v1/admin/api-keys` - Create API key
- `GET /api/v1/admin/api-keys` - List API keys
- `GET /api/v1/admin/api-keys/:key_id` - Get API key
- `PUT /api/v1/admin/api-keys/:key_id` - Update API key
- `DELETE /api/v1/admin/api-keys/:key_id` - Delete API key
- `GET /api/v1/admin/usage-stats` - Usage statistics

## 🔐 **Permissions**

### **Available Permissions**

- `chat_sessions` - Can create and use chat sessions
- `code_review` - Can use code review functionality
- `menu_generation` - Can generate menus
- `hotel_management` - Can manage hotel data
- `admin_access` - Admin privileges
- `read_only` - Read-only access

### **Permission Examples**

```json
// Basic user
{
  "chat_sessions": true,
  "code_review": false,
  "menu_generation": false,
  "hotel_management": false,
  "admin_access": false,
  "read_only": false
}

// Developer
{
  "chat_sessions": true,
  "code_review": true,
  "menu_generation": false,
  "hotel_management": false,
  "admin_access": false,
  "read_only": false
}

// Hotel manager
{
  "chat_sessions": true,
  "code_review": false,
  "menu_generation": true,
  "hotel_management": true,
  "admin_access": false,
  "read_only": false
}

// Admin
{
  "chat_sessions": true,
  "code_review": true,
  "menu_generation": true,
  "hotel_management": true,
  "admin_access": true,
  "read_only": false
}
```

## 📊 **Rate Limits**

### **Default Limits**

- **Hourly**: 1,000 requests per hour
- **Daily**: 10,000 requests per day

### **Rate Limit Headers**

```http
X-RateLimit-Limit: 1000
X-RateLimit-Remaining: 999
X-RateLimit-Reset: 1640995200
```

### **Rate Limit Exceeded Response**

```json
{
  "error": "Rate limit exceeded",
  "code": "RATE_LIMIT_EXCEEDED",
  "retry_after": 3600
}
```

## 🔍 **Error Codes**

### **Authentication Errors**

- `MISSING_API_KEY` - No API key provided
- `INVALID_API_KEY` - Invalid or expired API key
- `RATE_LIMIT_EXCEEDED` - Rate limit exceeded

### **Permission Errors**

- `PERMISSION_CHECK_FAILED` - Permission check failed
- `INVALID_PERMISSIONS` - Invalid permissions
- `ADMIN_ACCESS_REQUIRED` - Admin access required
- `CHAT_SESSION_ACCESS_REQUIRED` - Chat session access required
- `CODE_REVIEW_ACCESS_REQUIRED` - Code review access required
- `MENU_GENERATION_ACCESS_REQUIRED` - Menu generation access required
- `HOTEL_MANAGEMENT_ACCESS_REQUIRED` - Hotel management access required

## 🛠️ **SDK Examples**

### **JavaScript/Node.js**

```javascript
const QMAWClient = {
  baseURL: 'http://localhost:9005',
  apiKey: 'qmw_dev_usr_123_abc123def456',
  
  async request(endpoint, options = {}) {
    const response = await fetch(`${this.baseURL}${endpoint}`, {
      ...options,
      headers: {
        'X-API-Key': this.apiKey,
        'Content-Type': 'application/json',
        ...options.headers,
      },
    });
    
    if (!response.ok) {
      const error = await response.json();
      throw new Error(error.error || 'Request failed');
    }
    
    return response.json();
  },
  
  async sendMessage(message, chatId) {
    return this.request('/api/v1/agent/chat/send', {
      method: 'POST',
      body: JSON.stringify({ message, chat_id: chatId }),
    });
  },
  
  async codeReview(code, language) {
    return this.request('/api/v1/agent/code-review', {
      method: 'POST',
      body: JSON.stringify({ code, language }),
    });
  }
};

// Usage
try {
  const response = await QMAWClient.sendMessage('Hello!', 'chat_123');
  console.log(response);
} catch (error) {
  console.error('Error:', error.message);
}
```

### **Python**

```python
import requests
import json

class QMAWClient:
    def __init__(self, base_url, api_key):
        self.base_url = base_url
        self.api_key = api_key
        self.headers = {
            'X-API-Key': api_key,
            'Content-Type': 'application/json'
        }
    
    def request(self, endpoint, method='GET', data=None):
        url = f"{self.base_url}{endpoint}"
        response = requests.request(method, url, headers=self.headers, json=data)
        
        if not response.ok:
            error = response.json()
            raise Exception(error.get('error', 'Request failed'))
        
        return response.json()
    
    def send_message(self, message, chat_id):
        return self.request('/api/v1/agent/chat/send', 'POST', {
            'message': message,
            'chat_id': chat_id
        })
    
    def code_review(self, code, language):
        return self.request('/api/v1/agent/code-review', 'POST', {
            'code': code,
            'language': language
        })

# Usage
client = QMAWClient('http://localhost:9005', 'qmw_dev_usr_123_abc123def456')

try:
    response = client.send_message('Hello!', 'chat_123')
    print(response)
except Exception as e:
    print(f'Error: {e}')
```

### **Go**

```go
package main

import (
    "bytes"
    "encoding/json"
    "fmt"
    "net/http"
)

type QMAWClient struct {
    BaseURL string
    APIKey  string
}

func NewQMAWClient(baseURL, apiKey string) *QMAWClient {
    return &QMAWClient{
        BaseURL: baseURL,
        APIKey:  apiKey,
    }
}

func (c *QMAWClient) Request(endpoint, method string, data interface{}) (map[string]interface{}, error) {
    url := c.BaseURL + endpoint
    
    var body []byte
    var err error
    if data != nil {
        body, err = json.Marshal(data)
        if err != nil {
            return nil, err
        }
    }
    
    req, err := http.NewRequest(method, url, bytes.NewBuffer(body))
    if err != nil {
        return nil, err
    }
    
    req.Header.Set("X-API-Key", c.APIKey)
    req.Header.Set("Content-Type", "application/json")
    
    client := &http.Client{}
    resp, err := client.Do(req)
    if err != nil {
        return nil, err
    }
    defer resp.Body.Close()
    
    var result map[string]interface{}
    if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
        return nil, err
    }
    
    if resp.StatusCode >= 400 {
        return nil, fmt.Errorf("request failed: %v", result["error"])
    }
    
    return result, nil
}

func (c *QMAWClient) SendMessage(message, chatID string) (map[string]interface{}, error) {
    return c.Request("/api/v1/agent/chat/send", "POST", map[string]interface{}{
        "message":  message,
        "chat_id": chatID,
    })
}

func (c *QMAWClient) CodeReview(code, language string) (map[string]interface{}, error) {
    return c.Request("/api/v1/agent/code-review", "POST", map[string]interface{}{
        "code":     code,
        "language": language,
    })
}

// Usage
func main() {
    client := NewQMAWClient("http://localhost:9005", "qmw_dev_usr_123_abc123def456")
    
    response, err := client.SendMessage("Hello!", "chat_123")
    if err != nil {
        fmt.Printf("Error: %v\n", err)
        return
    }
    
    fmt.Printf("Response: %+v\n", response)
}
```

## 🔧 **Environment Variables**

```bash
# .env
QMAW_API_KEY_SECRET=your-secret-key-here
QMAW_TOKEN_EXPIRY=24h
QMAW_RATE_LIMIT_ENABLED=true
QMAW_DEFAULT_RATE_LIMIT_PER_HOUR=1000
QMAW_DEFAULT_RATE_LIMIT_PER_DAY=10000
```

## 📈 **Monitoring & Analytics**

### **Usage Statistics**

```bash
# Get usage stats for your API key
curl -X GET http://localhost:9005/api/v1/admin/usage-stats \
  -H "X-API-Key: qmw_admin_key_here" \
  -H "Content-Type: application/json"
```

### **Response Headers**

```http
X-RateLimit-Limit: 1000
X-RateLimit-Remaining: 999
X-RateLimit-Reset: 1640995200
X-Request-ID: req_123456789
X-Response-Time: 150ms
```

## 🚨 **Troubleshooting**

### **Common Issues**

#### **1. "API key required"**

- Make sure you're including the `X-API-Key` header
- Check that the header name is exactly `X-API-Key`

#### **2. "Invalid API key"**

- Verify the API key format: `qmw_<env>_<user>_<random>`
- Check if the API key is active
- Check if the API key has expired

#### **3. "Rate limit exceeded"**

- Wait for the rate limit to reset
- Check your usage patterns
- Consider upgrading your rate limits

#### **4. "Permission required"**

- Check if your API key has the required permissions
- Contact admin to update your permissions

### **Debug Mode**

```bash
# Enable debug logging
export QMAW_LOG_LEVEL=debug

# Check server logs
tail -f logs/qmaw.log
```

## 🎯 **Best Practices**

### **1. Security**

- Keep your API keys secure
- Don't commit API keys to version control
- Use environment variables for API keys
- Rotate API keys regularly

### **2. Performance**

- Implement proper error handling
- Use connection pooling
- Cache responses when appropriate
- Monitor rate limits

### **3. Development**

- Use different API keys for different environments
- Test with different permission levels
- Monitor usage and performance
- Keep API keys organized by purpose

This quick reference guide will help you get started with Q-MAW API key authentication quickly! 🚀
