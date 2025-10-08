# Naming Conventions & SOLID Principles Refactoring Plan

## Overview

This document outlines the comprehensive refactoring plan to standardize naming conventions and apply SOLID principles across the Q-MAW codebase.

## 🎯 Objectives

1. **Standardize Naming Conventions** - Apply consistent naming patterns across all files
2. **Apply SOLID Principles** - Refactor code to follow Single Responsibility, Open/Closed, Liskov Substitution, Interface Segregation, and Dependency Inversion
3. **Improve Code Readability** - Make code self-documenting with clear, descriptive names
4. **Enhance Maintainability** - Create more modular and testable code

## 📋 Current Issues Identified

### 1. **Naming Inconsistencies**

#### Function Names
- ❌ `generateSecureKey()` - Should be `GenerateSecureKey()` (exported)
- ❌ `generateUserID()` - Should be `GenerateUserID()` (exported)  
- ❌ `generateKeyID()` - Should be `GenerateKeyID()` (exported)
- ❌ `getEnv()` - Should be `GetEnvironmentVariable()` (more descriptive)
- ❌ `getDefaultPort()` - Should be `GetDefaultPort()` (exported)

#### Struct Field Names
- ❌ `secretKey` - Should be `SecretKey` (exported field)
- ❌ `tokenExpiry` - Should be `TokenExpiry` (exported field)
- ❌ `refreshExpiry` - Should be `RefreshExpiry` (exported field)

#### Interface Names
- ❌ Missing clear interface segregation
- ❌ Large interfaces violating Interface Segregation Principle

### 2. **SOLID Principle Violations**

#### Single Responsibility Principle (SRP)
- ❌ `JWTService` handles both token generation AND user creation
- ❌ `Config` struct handles all configuration types
- ❌ `Server` struct handles routing, middleware, and business logic

#### Open/Closed Principle (OCP)
- ❌ Hard-coded authentication methods
- ❌ Tightly coupled components

#### Interface Segregation Principle (ISP)
- ❌ Large interfaces with multiple responsibilities
- ❌ Clients forced to depend on unused methods

#### Dependency Inversion Principle (DIP)
- ❌ Direct dependencies on concrete implementations
- ❌ Missing abstractions for external dependencies

## 🔧 Refactoring Plan

### Phase 1: Naming Convention Standardization

#### 1.1 Function Naming
```go
// ❌ Current
func generateSecureKey() string
func getEnv(key, defaultValue string) string
func createOrGetUser(email string) (*models.User, error)

// ✅ Refactored
func GenerateSecureKey() string
func GetEnvironmentVariable(key, defaultValue string) string
func CreateOrGetUserByEmail(email string) (*models.User, error)
```

#### 1.2 Struct Field Naming
```go
// ❌ Current
type JWTService struct {
    secretKey    string
    tokenExpiry  time.Duration
    refreshExpiry time.Duration
}

// ✅ Refactored
type JWTService struct {
    SecretKey     string
    TokenExpiry   time.Duration
    RefreshExpiry time.Duration
}
```

#### 1.3 Interface Naming
```go
// ❌ Current
type AuthMiddleware struct {
    apiKeyManager *auth.APIKeyManager
}

// ✅ Refactored
type AuthenticationMiddleware interface {
    BearerTokenAuth() gin.HandlerFunc
    APIKeyAuth() gin.HandlerFunc
    OptionalAuth() gin.HandlerFunc
}
```

### Phase 2: SOLID Principles Implementation

#### 2.1 Single Responsibility Principle (SRP)

**Split JWTService:**
```go
// ✅ Separate concerns
type TokenGenerator interface {
    GenerateAccessToken(user *models.User, apiKey *models.APIKey) (string, error)
    GenerateRefreshToken(user *models.User, apiKey *models.APIKey) (string, error)
}

type TokenValidator interface {
    ValidateToken(tokenString string) (*JWTClaims, error)
}

type UserManager interface {
    CreateOrGetUserByEmail(email string) (*models.User, error)
    GetUserByID(userID string) (*models.User, error)
}

type APIKeyManager interface {
    GenerateAPIKeyForUser(userID, email string) (*models.APIKey, error)
    ValidateAPIKey(keyID string) (*models.APIKey, error)
}
```

**Split Config struct:**
```go
// ✅ Separate configuration concerns
type ServerConfiguration interface {
    GetHost() string
    GetPort() string
    GetReadTimeout() time.Duration
    GetWriteTimeout() time.Duration
}

type DatabaseConfiguration interface {
    GetURL() string
    GetMaxConnections() int
    GetConnectionTimeout() time.Duration
}

type AIConfiguration interface {
    GetDefaultProvider() string
    GetModelName() string
    GetTemperature() float32
}
```

#### 2.2 Open/Closed Principle (OCP)

**Authentication Strategy Pattern:**
```go
// ✅ Extensible authentication
type AuthenticationStrategy interface {
    Authenticate(ctx context.Context, token string) (*UserContext, error)
    GetPriority() int
}

type BearerTokenStrategy struct {
    jwtService JWTValidator
}

type APIKeyStrategy struct {
    apiKeyManager APIKeyValidator
}

type AuthenticationManager struct {
    strategies []AuthenticationStrategy
}
```

#### 2.3 Interface Segregation Principle (ISP)

**Small, Focused Interfaces:**
```go
// ✅ Segregated interfaces
type UserRepository interface {
    Create(ctx context.Context, user *models.User) error
    GetByID(ctx context.Context, userID string) (*models.User, error)
    GetByEmail(ctx context.Context, email string) (*models.User, error)
}

type UserCache interface {
    Get(ctx context.Context, key string) (*models.User, error)
    Set(ctx context.Context, key string, user *models.User, ttl time.Duration) error
    Delete(ctx context.Context, key string) error
}

type UserValidator interface {
    ValidateEmail(email string) error
    ValidateUserData(user *models.User) error
}
```

#### 2.4 Dependency Inversion Principle (DIP)

**Dependency Injection:**
```go
// ✅ Depend on abstractions
type TokenService struct {
    generator  TokenGenerator
    validator  TokenValidator
    userMgr    UserManager
    apiKeyMgr  APIKeyManager
    logger     Logger
}

func NewTokenService(
    generator TokenGenerator,
    validator TokenValidator,
    userMgr UserManager,
    apiKeyMgr APIKeyManager,
    logger Logger,
) *TokenService {
    return &TokenService{
        generator: generator,
        validator: validator,
        userMgr:   userMgr,
        apiKeyMgr: apiKeyMgr,
        logger:    logger,
    }
}
```

### Phase 3: File Structure Reorganization

#### 3.1 Domain-Driven Structure
```
internal/
├── domain/
│   ├── user/
│   │   ├── entity.go          # User entity
│   │   ├── repository.go      # User repository interface
│   │   ├── service.go         # User service interface
│   │   └── validator.go       # User validation
│   ├── auth/
│   │   ├── token.go           # Token entity
│   │   ├── strategy.go        # Auth strategy interface
│   │   └── service.go         # Auth service interface
│   └── menu/
│       ├── entity.go          # Menu entity
│       ├── repository.go      # Menu repository
│       └── service.go         # Menu service
├── infrastructure/
│   ├── database/
│   │   ├── user_repository.go
│   │   ├── menu_repository.go
│   │   └── migrations/
│   ├── cache/
│   │   └── redis_cache.go
│   └── external/
│       └── api_clients.go
├── application/
│   ├── services/
│   │   ├── user_service.go
│   │   ├── auth_service.go
│   │   └── menu_service.go
│   └── handlers/
│       ├── user_handler.go
│       ├── auth_handler.go
│       └── menu_handler.go
└── interfaces/
    ├── http/
    │   ├── middleware/
    │   └── handlers/
    └── cli/
        └── commands/
```

### Phase 4: Implementation Steps

#### Step 1: Create Domain Interfaces
1. Define `UserRepository`, `TokenGenerator`, `TokenValidator` interfaces
2. Create `AuthenticationStrategy` interface
3. Define `Logger` interface for dependency inversion

#### Step 2: Refactor Existing Services
1. Split `JWTService` into focused services
2. Extract user management logic
3. Create separate API key management service

#### Step 3: Implement Dependency Injection
1. Create constructor functions for all services
2. Implement dependency injection container
3. Update server initialization to use DI

#### Step 4: Standardize Naming
1. Rename all functions to follow Go conventions
2. Export necessary types and functions
3. Update all imports and references

#### Step 5: Add Comprehensive Testing
1. Create unit tests for all interfaces
2. Implement integration tests
3. Add test coverage reporting

## 📊 Expected Benefits

### 1. **Improved Maintainability**
- Clear separation of concerns
- Easier to modify individual components
- Reduced coupling between modules

### 2. **Enhanced Testability**
- Smaller, focused units to test
- Easy to mock dependencies
- Better test coverage

### 3. **Better Code Readability**
- Self-documenting code with clear names
- Consistent naming patterns
- Reduced cognitive load

### 4. **Increased Flexibility**
- Easy to add new authentication methods
- Simple to swap implementations
- Configurable behavior

### 5. **SOLID Compliance**
- Single Responsibility: Each class has one reason to change
- Open/Closed: Open for extension, closed for modification
- Liskov Substitution: Subtypes are substitutable for base types
- Interface Segregation: No client forced to depend on unused methods
- Dependency Inversion: Depend on abstractions, not concretions

## 🚀 Implementation Timeline

### Week 1: Foundation
- Create domain interfaces
- Define naming conventions
- Set up dependency injection framework

### Week 2: Core Services
- Refactor JWT service
- Split configuration management
- Implement user management

### Week 3: Infrastructure
- Reorganize file structure
- Update database layer
- Implement caching layer

### Week 4: Integration & Testing
- Update HTTP handlers
- Add comprehensive tests
- Performance optimization

## 📝 Success Metrics

1. **Code Quality**
   - Cyclomatic complexity < 10 per function
   - Test coverage > 80%
   - Zero linting errors

2. **SOLID Compliance**
   - All classes follow SRP
   - Interfaces are segregated
   - Dependencies are inverted

3. **Maintainability**
   - Clear separation of concerns
   - Consistent naming conventions
   - Self-documenting code

4. **Performance**
   - No performance regression
   - Improved test execution time
   - Better memory usage

This refactoring plan will transform the Q-MAW codebase into a highly maintainable, testable, and scalable application following industry best practices and SOLID principles.
