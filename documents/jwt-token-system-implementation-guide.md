# JWT Token System Implementation Guide

## Overview

Q-MAW now includes a comprehensive JWT (JSON Web Token) authentication system that provides secure token-based authentication with email user management. This system combines the QMAW key concept with JWT tokens for enhanced security.

## ✅ Implementation Status

**FULLY IMPLEMENTED** - JWT Token System is complete with:

- ✅ **JWT Service** (`internal/auth/jwt_service.go`) - Complete JWT token generation and validation
- ✅ **Token Endpoints** - RESTful API endpoints for token operations
- ✅ **User Management** - Automatic user creation and management via email
- ✅ **API Key Integration** - JWT tokens work with existing API key system
- ✅ **Bearer Token Authentication** - Default authentication method
- ✅ **Server Integration** - All endpoints properly integrated

## 🔧 Architecture

### JWT Service Components

1. **JWTService** - Core service for token operations
2. **Token Endpoints** - REST API for token management
3. **User Management** - Automatic user creation via email
4. **API Key Integration** - Seamless integration with existing auth system

### Token Types

- **Access Token** - Short-lived (24 hours) for API access
- **Refresh Token** - Long-lived (7 days) for token renewal
- **Bearer Token** - Default authentication header format

## 🚀 API Endpoints

### 1. Generate Token Pair

**Endpoint:** `POST /auth/token`

**Request:**
```json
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
    "user_id": "550e8400-e29b-41d4-a716-446655440000",
    "email": "user@example.com",
    "generated_at": "2025-10-08T08:47:44+07:00"
  },
  "message": "Token pair generated successfully",
  "timestamp": "2025-10-08T08:47:44+07:00"
}
```

### 2. Refresh Token

**Endpoint:** `POST /auth/refresh`

**Request:**
```json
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
    "user_id": "550e8400-e29b-41d4-a716-446655440000",
    "email": "user@example.com",
    "generated_at": "2025-10-08T08:47:44+07:00"
  },
  "message": "Token refreshed successfully",
  "timestamp": "2025-10-08T08:47:44+07:00"
}
```

### 3. Validate Token

**Endpoint:** `POST /auth/validate`

**Request:**
```json
{
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
}
```

**Response:**
```json
{
  "success": true,
  "data": {
    "user_id": "550e8400-e29b-41d4-a716-446655440000",
    "email": "user@example.com",
    "key_id": "550e8400-e29b-41d4-a716-446655440001",
    "permissions": ["*", "chat_sessions", "code_review", "menu_generation", "hotel_management"],
    "expires_at": "2025-10-09T08:47:44+07:00",
    "issued_at": "2025-10-08T08:47:44+07:00"
  },
  "message": "Token is valid",
  "timestamp": "2025-10-08T08:47:44+07:00"
}
```

### 4. Get Token Info

**Endpoint:** `GET /auth/me`

**Headers:**
```
Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...
```

**Response:**
```json
{
  "success": true,
  "data": {
    "user_id": "550e8400-e29b-41d4-a716-446655440000",
    "email": "user@example.com",
    "permissions": ["*", "chat_sessions", "code_review", "menu_generation", "hotel_management"]
  },
  "message": "Token info retrieved successfully",
  "timestamp": "2025-10-08T08:47:44+07:00"
}
```

## 🔐 Security Features

### JWT Claims Structure

```json
{
  "user_id": "550e8400-e29b-41d4-a716-446655440000",
  "email": "user@example.com",
  "key_id": "550e8400-e29b-41d4-a716-446655440001",
  "permissions": ["*", "chat_sessions", "code_review", "menu_generation", "hotel_management"],
  "iss": "q-maw",
  "sub": "550e8400-e29b-41d4-a716-446655440000",
  "aud": ["q-maw-api"],
  "exp": 1728364664,
  "nbf": 1728278264,
  "iat": 1728278264
}
```

### Security Measures

1. **Secure Key Generation** - 256-bit random secret keys
2. **Token Expiration** - Access tokens expire in 24 hours
3. **Refresh Token Rotation** - New tokens on refresh
4. **Audience Validation** - Tokens are audience-specific
5. **Issuer Validation** - Tokens must be from Q-MAW
6. **Permission-Based Access** - Fine-grained permissions

## 🏗️ User Management

### Automatic User Creation

When a user requests a token with an email:

1. **Check Existing User** - Look up user by email
2. **Create New User** - If not found, create with UUID
3. **Generate API Key** - Create associated API key
4. **Generate Tokens** - Create JWT token pair

### User Permissions

Default permissions for new users:
- **Flows**: `["*"]` (All flows)
- **Chat Sessions**: `true`
- **Code Review**: `true`
- **Menu Generation**: `true`
- **Hotel Management**: `true`
- **Admin Access**: `false`
- **Read Only**: `false`

## 🔄 Integration with Existing Auth

### Bearer Token Priority

The system now supports both authentication methods:

1. **Authorization: Bearer** (Default, Priority)
2. **X-API-Key** (Fallback)

### Configuration

```go
// Authentication configuration
Authentication: AuthenticationConfig{
    Method:         "bearer",        // Default method
    BearerPriority: true,            // Bearer first
    RequireAuth:    false,           // Optional in dev
    SkipPaths:      []string{"/health", "/api", "/sse/stats"},
}
```

## 📝 Usage Examples

### 1. Generate Token

```bash
curl -X POST http://localhost:9005/auth/token \
  -H "Content-Type: application/json" \
  -d '{"email": "user@example.com"}'
```

### 2. Use Token for API Access

```bash
curl -X POST http://localhost:9005/weather-assistant \
  -H "Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..." \
  -H "Content-Type: application/json" \
  -d '{"location": "New York"}'
```

### 3. Refresh Token

```bash
curl -X POST http://localhost:9005/auth/refresh \
  -H "Content-Type: application/json" \
  -d '{"refresh_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."}'
```

### 4. Validate Token

```bash
curl -X POST http://localhost:9005/auth/validate \
  -H "Content-Type: application/json" \
  -d '{"token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."}'
```

## 🛠️ Technical Implementation

### JWT Service

```go
// JWTService handles JWT token generation and validation
type JWTService struct {
    db            *database.Database
    secretKey     string
    issuer        string
    tokenExpiry   time.Duration    // 24 hours
    refreshExpiry time.Duration    // 7 days
}
```

### Token Generation Process

1. **User Lookup/Creation** - Find or create user by email
2. **API Key Generation** - Create associated API key
3. **Claims Creation** - Build JWT claims with user data
4. **Token Signing** - Sign with HMAC-SHA256
5. **Response** - Return token pair with metadata

### Database Integration

- **Users Table** - UUID-based user management
- **API Keys Table** - Permission-based API key storage
- **Automatic Creation** - Users and keys created on demand

## 🔧 Configuration Options

### Environment Variables

```bash
# Authentication method
AUTH_METHOD=bearer                    # bearer, api_key, both

# Bearer token priority
AUTH_BEARER_PRIORITY=true            # true, false

# Require authentication
AUTH_REQUIRE_AUTH=false              # true, false

# Skip authentication paths
AUTH_SKIP_PATHS=/health,/api,/sse/stats
```

### Environment-Specific Defaults

- **Development**: Optional auth, both methods
- **Staging**: Required auth, bearer priority
- **Production**: Required auth, bearer priority

## 🚨 Error Handling

### Common Error Responses

```json
{
  "error": "Invalid request format",
  "code": "INVALID_REQUEST",
  "timestamp": "2025-10-08T08:47:44+07:00"
}
```

```json
{
  "error": "Invalid token",
  "code": "INVALID_TOKEN",
  "timestamp": "2025-10-08T08:47:44+07:00"
}
```

```json
{
  "error": "Failed to generate token",
  "code": "TOKEN_GENERATION_FAILED",
  "timestamp": "2025-10-08T08:47:44+07:00"
}
```

## 📊 Monitoring and Logging

### Logging Events

- Token generation requests
- Token validation attempts
- User creation events
- API key generation
- Authentication failures

### Metrics

- Token generation rate
- Authentication success rate
- User creation rate
- Token validation rate

## 🔮 Future Enhancements

### Planned Features

1. **Token Revocation** - Blacklist invalid tokens
2. **Rate Limiting** - Per-user token generation limits
3. **Token Scopes** - Fine-grained permission scopes
4. **Multi-Factor Authentication** - Additional security layers
5. **Token Analytics** - Usage tracking and analytics

## ✅ Testing

### Manual Testing

1. **Generate Token** - Test token creation
2. **Validate Token** - Test token validation
3. **Refresh Token** - Test token refresh
4. **API Access** - Test authenticated API calls
5. **Error Handling** - Test error scenarios

### Test Commands

```bash
# Test token generation
curl -X POST http://localhost:9005/auth/token \
  -H "Content-Type: application/json" \
  -d '{"email": "test@example.com"}'

# Test token validation
curl -X POST http://localhost:9005/auth/validate \
  -H "Content-Type: application/json" \
  -d '{"token": "YOUR_TOKEN_HERE"}'

# Test API access with token
curl -X POST http://localhost:9005/weather-assistant \
  -H "Authorization: Bearer YOUR_TOKEN_HERE" \
  -H "Content-Type: application/json" \
  -d '{"location": "New York"}'
```

## 📚 Related Documentation

- [Bearer Token Authentication Guide](bearer-token-authentication-guide.md)
- [API Usage Guide](api-usage-guide.md)
- [Authentication Implementation Plan](bearer-token-authentication-implementation-plan.md)
- [Token Generation System Plan](token-generation-system-plan.md)

## 🎯 Summary

The JWT Token System provides a comprehensive, secure authentication solution for Q-MAW with:

- **Email-based user management**
- **JWT token generation and validation**
- **Bearer token authentication**
- **Automatic user creation**
- **Permission-based access control**
- **Seamless integration with existing systems**

The system is production-ready and provides a solid foundation for secure API access in the Q-MAW platform.
