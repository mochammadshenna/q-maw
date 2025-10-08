# Token Generation System Implementation Plan

## Overview

This document outlines the implementation of a comprehensive token generation system that combines QMAW keys with JWT tokens for enhanced security. The system will support both API key generation and JWT token generation with email-based user authentication.

## Security Architecture

### Token Structure
```
QMAW_KEY: "qmw_{env}_{user_id_8_chars}_{random_12_chars}"
JWT_TOKEN: "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..." (Base64 encoded)
COMBINED_TOKEN: "qmw_dev_12345678_abcdef123456.jwt_signature"
```

### Security Layers
1. **QMAW Key**: Environment-specific prefix with user identification
2. **JWT Token**: Signed payload with user claims and expiration
3. **HMAC Signature**: Additional security layer for token validation
4. **Rate Limiting**: Per-token and per-user rate limits
5. **Token Rotation**: Automatic token refresh and revocation

## Implementation Components

### 1. JWT Token Service
- **File**: `internal/auth/jwt_service.go`
- **Features**:
  - JWT token generation with RS256/HS256 signing
  - Token validation and parsing
  - Claims management (user_id, email, permissions, exp, iat)
  - Token refresh mechanism
  - Blacklist support for revoked tokens

### 2. Token Generator Service
- **File**: `internal/auth/token_generator.go`
- **Features**:
  - Combined QMAW + JWT token generation
  - Email-based user lookup
  - Token format validation
  - Secure random generation
  - Token metadata storage

### 3. User Authentication Service
- **File**: `internal/auth/user_auth_service.go`
- **Features**:
  - Email/password authentication
  - User registration and validation
  - Password hashing (bcrypt)
  - Email verification
  - Account lockout protection

### 4. Enhanced API Key Manager
- **File**: `internal/auth/enhanced_api_key_manager.go`
- **Features**:
  - JWT-enhanced API key validation
  - Token refresh endpoints
  - Multi-format token support
  - Advanced rate limiting
  - Token analytics and monitoring

## API Endpoints

### Authentication Endpoints
```
POST /auth/register          # User registration
POST /auth/login             # User login (email/password)
POST /auth/refresh           # Token refresh
POST /auth/logout            # Token invalidation
POST /auth/verify-email      # Email verification
POST /auth/forgot-password   # Password reset
```

### Token Management Endpoints
```
POST /auth/tokens/generate   # Generate new token
GET  /auth/tokens/list       # List user tokens
PUT  /auth/tokens/refresh    # Refresh existing token
DELETE /auth/tokens/:id      # Revoke token
GET  /auth/tokens/validate   # Validate token
```

### Enhanced API Key Endpoints
```
POST /api-keys/generate      # Generate QMAW+JWT token
POST /api-keys/validate      # Validate combined token
POST /api-keys/refresh       # Refresh JWT component
DELETE /api-keys/:id         # Revoke token
GET  /api-keys/analytics     # Usage analytics
```

## Token Generation Process

### 1. User Registration/Login
```go
// User provides email/password
user := &User{
    Email:    "user@example.com",
    Password: "hashed_password",
}

// Generate QMAW key
qmwKey := generateQMWKey("dev", user.ID, 12)

// Generate JWT token
jwtClaims := &JWTClaims{
    UserID:      user.ID,
    Email:       user.Email,
    Permissions: user.Permissions,
    ExpiresAt:   time.Now().Add(24 * time.Hour),
    IssuedAt:    time.Now(),
}

jwtToken, err := jwtService.GenerateToken(jwtClaims)

// Combine tokens
combinedToken := fmt.Sprintf("%s.%s", qmwKey, jwtToken)
```

### 2. Token Validation
```go
// Parse combined token
parts := strings.Split(token, ".")
if len(parts) != 2 {
    return errors.New("invalid token format")
}

qmwKey := parts[0]
jwtSignature := parts[1]

// Validate QMAW key format
if !validateQMWKey(qmwKey) {
    return errors.New("invalid QMAW key")
}

// Validate JWT token
claims, err := jwtService.ValidateToken(jwtSignature)
if err != nil {
    return fmt.Errorf("invalid JWT: %w", err)
}

// Check token expiration
if claims.ExpiresAt.Before(time.Now()) {
    return errors.New("token expired")
}

// Validate user permissions
if !hasRequiredPermissions(claims.Permissions, requiredPerms) {
    return errors.New("insufficient permissions")
}
```

## Database Schema Updates

### Users Table
```sql
CREATE TABLE users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    email VARCHAR(255) UNIQUE NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    full_name VARCHAR(255),
    is_verified BOOLEAN DEFAULT FALSE,
    is_active BOOLEAN DEFAULT TRUE,
    permissions JSONB DEFAULT '{}',
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW(),
    last_login_at TIMESTAMP
);
```

### Enhanced API Keys Table
```sql
CREATE TABLE api_keys_enhanced (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID REFERENCES users(id),
    qmw_key VARCHAR(255) UNIQUE NOT NULL,
    jwt_signature TEXT,
    token_type VARCHAR(50) DEFAULT 'combined',
    permissions JSONB DEFAULT '{}',
    rate_limit_per_hour INTEGER DEFAULT 1000,
    rate_limit_per_day INTEGER DEFAULT 10000,
    is_active BOOLEAN DEFAULT TRUE,
    expires_at TIMESTAMP,
    last_used_at TIMESTAMP,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);
```

### JWT Blacklist Table
```sql
CREATE TABLE jwt_blacklist (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    jwt_signature TEXT NOT NULL,
    user_id UUID REFERENCES users(id),
    revoked_at TIMESTAMP DEFAULT NOW(),
    reason VARCHAR(255)
);
```

## Security Best Practices

### 1. JWT Security
- Use RS256 for asymmetric signing (public/private key pairs)
- Implement token blacklisting for immediate revocation
- Set appropriate expiration times (15-60 minutes for access tokens)
- Use refresh tokens for long-term authentication
- Include jti (JWT ID) for token tracking

### 2. QMAW Key Security
- Use cryptographically secure random generation
- Include environment-specific prefixes
- Implement key rotation policies
- Store hashed versions in database
- Monitor for key abuse patterns

### 3. Rate Limiting
- Per-token rate limits
- Per-user rate limits
- Per-IP rate limits
- Progressive rate limiting (slower after limits exceeded)
- Rate limit headers in responses

### 4. Monitoring and Analytics
- Token usage tracking
- Failed authentication attempts
- Suspicious activity detection
- Performance monitoring
- Security event logging

## Implementation Phases

### Phase 1: Core JWT Service
1. Implement JWT token generation and validation
2. Add RSA key pair generation
3. Create JWT claims structure
4. Implement token blacklisting

### Phase 2: User Authentication
1. Create user registration/login endpoints
2. Implement password hashing
3. Add email verification
4. Create user management system

### Phase 3: Token Generation
1. Implement combined QMAW+JWT token generation
2. Create token validation service
3. Add token refresh mechanism
4. Implement token analytics

### Phase 4: Enhanced Security
1. Add rate limiting
2. Implement monitoring
3. Create security policies
4. Add audit logging

### Phase 5: API Integration
1. Update existing authentication middleware
2. Add new authentication endpoints
3. Update API documentation
4. Create migration tools

## Configuration

### Environment Variables
```bash
# JWT Configuration
JWT_SECRET_KEY=your-secret-key
JWT_PRIVATE_KEY_PATH=/path/to/private.pem
JWT_PUBLIC_KEY_PATH=/path/to/public.pem
JWT_ALGORITHM=RS256
JWT_ACCESS_TOKEN_EXPIRY=15m
JWT_REFRESH_TOKEN_EXPIRY=7d

# Token Configuration
QMW_KEY_LENGTH=12
TOKEN_PREFIX=qmw
TOKEN_SEPARATOR=.

# Security Configuration
BCRYPT_COST=12
MAX_LOGIN_ATTEMPTS=5
LOCKOUT_DURATION=15m
RATE_LIMIT_ENABLED=true
```

### Configuration Structure
```go
type AuthConfig struct {
    JWT JWTConfig `json:"jwt"`
    Token TokenConfig `json:"token"`
    Security SecurityConfig `json:"security"`
}

type JWTConfig struct {
    SecretKey string `json:"secret_key"`
    PrivateKeyPath string `json:"private_key_path"`
    PublicKeyPath string `json:"public_key_path"`
    Algorithm string `json:"algorithm"`
    AccessTokenExpiry time.Duration `json:"access_token_expiry"`
    RefreshTokenExpiry time.Duration `json:"refresh_token_expiry"`
}

type TokenConfig struct {
    QMWKeyLength int `json:"qmw_key_length"`
    TokenPrefix string `json:"token_prefix"`
    TokenSeparator string `json:"token_separator"`
}

type SecurityConfig struct {
    BcryptCost int `json:"bcrypt_cost"`
    MaxLoginAttempts int `json:"max_login_attempts"`
    LockoutDuration time.Duration `json:"lockout_duration"`
    RateLimitEnabled bool `json:"rate_limit_enabled"`
}
```

## Testing Strategy

### Unit Tests
- JWT token generation and validation
- QMAW key generation and validation
- Combined token parsing
- User authentication flows
- Rate limiting logic

### Integration Tests
- End-to-end authentication flows
- Token refresh scenarios
- Rate limiting enforcement
- Database operations
- API endpoint testing

### Security Tests
- Token manipulation attempts
- Brute force attack simulation
- Rate limiting bypass attempts
- JWT signature verification
- Token expiration handling

## Migration Strategy

### From Current API Keys to Enhanced Tokens
1. **Backward Compatibility**: Keep existing API key validation working
2. **Gradual Migration**: Allow both token formats during transition
3. **User Migration**: Provide tools to convert existing API keys
4. **Documentation**: Update all API documentation with new token format
5. **Deprecation**: Set timeline for removing old API key format

### Database Migration
1. Create new tables for enhanced authentication
2. Migrate existing API keys to new format
3. Add indexes for performance
4. Update foreign key constraints
5. Add data validation rules

This comprehensive plan provides a secure, scalable token generation system that combines the best of QMAW keys and JWT tokens while maintaining backward compatibility and following security best practices.
