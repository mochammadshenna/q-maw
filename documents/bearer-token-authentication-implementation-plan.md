# Bearer Token Authentication Implementation Plan

## Overview

This document outlines the implementation plan for adding "Authorization Bearer {{token}}" authentication as the default authentication method in Q-MAW, while maintaining backward compatibility with the existing X-API-Key authentication system.

## Current Authentication Analysis

### Current Implementation
- **Primary Method**: X-API-Key header authentication
- **Fallback Method**: Authorization Bearer token (already partially implemented)
- **Components**:
  - `APIKeyManager` in `internal/auth/api_key_manager.go`
  - `AuthMiddleware` in `internal/middleware/auth.go`
  - Server routes in `internal/server/server.go`
  - MCP server in `cmd/mcp-server/main.go` (no authentication)

### Current Authentication Flow
1. Extract API key from `X-API-Key` header
2. If not found, try `Authorization` header with `Bearer ` prefix
3. Validate API key using `APIKeyManager.ValidateAPIKey()`
4. Check rate limits and permissions
5. Store user context in Gin context

## Implementation Plan

### Phase 1: Authentication Strategy Enhancement

#### 1.1 Update Authentication Middleware
**File**: `internal/middleware/auth.go`

**Changes**:
- Modify `APIKeyAuth()` to prioritize `Authorization: Bearer` over `X-API-Key`
- Add new `BearerTokenAuth()` method for Bearer-only authentication
- Update `OptionalAuth()` to support both methods
- Add configuration flag to control authentication method priority

**Implementation**:
```go
// New method for Bearer token priority
func (m *AuthMiddleware) BearerTokenAuth() gin.HandlerFunc {
    return func(c *gin.Context) {
        // 1. Try Authorization Bearer first
        authHeader := c.GetHeader("Authorization")
        var apiKey string
        
        if strings.HasPrefix(authHeader, "Bearer ") {
            apiKey = strings.TrimPrefix(authHeader, "Bearer ")
        } else {
            // 2. Fallback to X-API-Key
            apiKey = c.GetHeader("X-API-Key")
        }
        
        // Continue with existing validation logic...
    }
}
```

#### 1.2 Update Configuration
**File**: `internal/config/config.go`

**Changes**:
- Add `AuthenticationMethod` field to `Config` struct
- Add environment-specific defaults for authentication method
- Add `BearerTokenConfig` for Bearer-specific settings

**New Configuration Structure**:
```go
type Config struct {
    Environment        string
    Server            ServerConfig
    Genkit            GenkitConfig
    Database          DatabaseConfig
    AI                AIConfig
    Authentication    AuthenticationConfig  // New
}

type AuthenticationConfig struct {
    Method            string  // "bearer", "api_key", "both"
    BearerPriority    bool    // true = Bearer first, false = API key first
    RequireAuth       bool    // true = authentication required
    SkipPaths         []string // paths to skip authentication
}
```

### Phase 2: Server Integration Updates

#### 2.1 Update Server Routes
**File**: `internal/server/server.go`

**Changes**:
- Update `setupRoutes()` to use new authentication middleware
- Add configuration-based authentication method selection
- Update CORS headers to include `Authorization`
- Add authentication method to API documentation

**Implementation**:
```go
func (s *Server) setupRoutes() {
    // Add CORS middleware with Authorization header
    s.Router.Use(func(c *gin.Context) {
        c.Header("Access-Control-Allow-Origin", "*")
        c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
        c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization, X-API-Key")
        // ... existing CORS logic
    })
    
    // Select authentication middleware based on configuration
    authMiddleware := s.selectAuthMiddleware()
    s.Router.Use(authMiddleware)
    
    // ... rest of route setup
}

func (s *Server) selectAuthMiddleware() gin.HandlerFunc {
    switch s.config.Authentication.Method {
    case "bearer":
        return s.authMiddleware.BearerTokenAuth()
    case "api_key":
        return s.authMiddleware.APIKeyAuth()
    case "both":
        return s.authMiddleware.BearerTokenAuth() // Bearer first
    default:
        return s.authMiddleware.BearerTokenAuth() // Default to Bearer
    }
}
```

#### 2.2 Update API Documentation
**File**: `internal/server/server.go`

**Changes**:
- Add authentication method information to API responses
- Update `apiHandler()` to include authentication details
- Add Bearer token examples to documentation

### Phase 3: MCP Server Authentication

#### 3.1 Add Authentication to MCP Server
**File**: `cmd/mcp-server/main.go`

**Changes**:
- Add authentication middleware for MCP tools
- Implement Bearer token validation for MCP requests
- Add authentication context to tool execution

**Implementation**:
```go
// Add authentication wrapper for MCP tools
func withAuth(fn func(ctx *ai.ToolContext, input interface{}) (interface{}, error)) func(ctx *ai.ToolContext, input interface{}) (interface{}, error) {
    return func(ctx *ai.ToolContext, input interface{}) (interface{}, error) {
        // Extract and validate Bearer token from context
        // Add user context to tool execution
        return fn(ctx, input)
    }
}
```

### Phase 4: Testing and Validation

#### 4.1 Unit Tests
**Files**: `tests/auth_test.go`, `tests/middleware_test.go`

**Test Cases**:
- Bearer token validation
- X-API-Key fallback functionality
- Authentication method priority
- Rate limiting with Bearer tokens
- Permission checking with Bearer tokens

#### 4.2 Integration Tests
**Files**: `tests/integration_test.go`

**Test Cases**:
- End-to-end authentication flow
- API endpoint access with Bearer tokens
- MCP tool execution with authentication
- Cross-authentication method compatibility

### Phase 5: Documentation Updates

#### 5.1 API Documentation
**Files**: `documents/api-usage-guide.md`, `documents/authentication-guide.md`

**Updates**:
- Add Bearer token authentication examples
- Update API endpoint documentation
- Add authentication method comparison
- Include migration guide from X-API-Key to Bearer

#### 5.2 Configuration Documentation
**Files**: `documents/configuration-guide.md`

**Updates**:
- Document new authentication configuration options
- Add environment-specific authentication settings
- Include troubleshooting guide

## Implementation Steps

### Step 1: Configuration Updates
1. Add `AuthenticationConfig` to `internal/config/config.go`
2. Add environment-specific authentication defaults
3. Update configuration loading logic

### Step 2: Middleware Updates
1. Update `internal/middleware/auth.go` with Bearer priority
2. Add new `BearerTokenAuth()` method
3. Update existing methods for compatibility

### Step 3: Server Integration
1. Update `internal/server/server.go` with new authentication
2. Add configuration-based middleware selection
3. Update CORS and API documentation

### Step 4: MCP Server Updates
1. Add authentication to `cmd/mcp-server/main.go`
2. Implement Bearer token validation for MCP tools
3. Add authentication context to tool execution

### Step 5: Testing
1. Create comprehensive test suite
2. Test all authentication scenarios
3. Validate backward compatibility

### Step 6: Documentation
1. Update all relevant documentation
2. Add migration guides
3. Include examples and troubleshooting

## Configuration Examples

### Environment Variables
```bash
# Authentication method: "bearer", "api_key", "both"
AUTH_METHOD=bearer

# Bearer token priority (when method is "both")
AUTH_BEARER_PRIORITY=true

# Require authentication for all endpoints
AUTH_REQUIRE_AUTH=true

# Skip authentication for these paths
AUTH_SKIP_PATHS="/health,/api,/sse/stats"
```

### Configuration File
```json
{
  "authentication": {
    "method": "bearer",
    "bearer_priority": true,
    "require_auth": true,
    "skip_paths": ["/health", "/api", "/sse/stats"]
  }
}
```

## Migration Strategy

### Phase 1: Backward Compatibility
- Keep existing X-API-Key authentication working
- Add Bearer token support alongside existing system
- No breaking changes to existing clients

### Phase 2: Bearer Token Priority
- Make Bearer token the default authentication method
- Maintain X-API-Key as fallback option
- Update documentation and examples

### Phase 3: Full Migration (Optional)
- Deprecate X-API-Key authentication
- Provide migration tools and guides
- Set sunset date for X-API-Key support

## Security Considerations

### Bearer Token Security
- Implement proper token validation
- Add token expiration handling
- Include rate limiting for Bearer tokens
- Add token revocation capabilities

### Backward Compatibility
- Ensure existing X-API-Key clients continue working
- Provide clear migration path
- Maintain security standards for both methods

## Success Criteria

1. **Functionality**: Bearer token authentication works as primary method
2. **Compatibility**: X-API-Key authentication continues to work
3. **Performance**: No significant performance impact
4. **Security**: Both authentication methods maintain security standards
5. **Documentation**: Complete documentation and examples provided
6. **Testing**: Comprehensive test coverage for all scenarios

## Timeline

- **Week 1**: Configuration and middleware updates
- **Week 2**: Server integration and MCP updates
- **Week 3**: Testing and validation
- **Week 4**: Documentation and final integration

## Questions for Clarification

1. **Token Format**: Should Bearer tokens use the same format as current API keys (`qmw_*`) or a different format?

2. **Token Expiration**: Should Bearer tokens have different expiration policies than API keys?

3. **Rate Limiting**: Should Bearer tokens and API keys share the same rate limits or have separate limits?

4. **MCP Authentication**: Should MCP server authentication be required or optional?

5. **Migration Timeline**: What is the preferred timeline for deprecating X-API-Key authentication (if any)?

This implementation plan provides a comprehensive approach to adding Bearer token authentication while maintaining backward compatibility and ensuring a smooth transition for existing clients.
