package auth

import (
	"context"
	"time"

	"q-maw/internal/models"
	"github.com/gin-gonic/gin"
)

// TokenGenerator defines the interface for generating JWT tokens
type TokenGenerator interface {
	GenerateAccessToken(ctx context.Context, user *models.User, apiKey *models.APIKey) (string, error)
	GenerateRefreshToken(ctx context.Context, user *models.User, apiKey *models.APIKey) (string, error)
	GenerateTokenPair(ctx context.Context, email string, apiKey *models.APIKey, user *models.User) (*TokenResponse, error)
}

// TokenValidator defines the interface for validating JWT tokens
type TokenValidator interface {
	ValidateToken(ctx context.Context, tokenString string) (*JWTClaims, error)
	RefreshToken(ctx context.Context, refreshTokenString string) (*TokenResponse, error)
}

// UserManager defines the interface for user management operations
type UserManager interface {
	CreateOrGetUserByEmail(ctx context.Context, email string) (*models.User, error)
	GetUserByID(ctx context.Context, userID string) (*models.User, error)
	GetUserByEmail(ctx context.Context, email string) (*models.User, error)
	CreateUser(ctx context.Context, user *models.User) error
}

// APIKeyManager defines the interface for API key management
type APIKeyManager interface {
	GenerateAPIKeyForUser(ctx context.Context, userID, email string) (*models.APIKey, error)
	GetAPIKeyByID(ctx context.Context, keyID string) (*models.APIKey, error)
	ValidateAPIKey(ctx context.Context, apiKey string) (*models.APIKey, *models.User, error)
	CreateAPIKey(ctx context.Context, apiKey *models.APIKey) error
}

// AuthenticationStrategy defines the interface for authentication strategies
type AuthenticationStrategy interface {
	Authenticate(ctx context.Context, token string) (*UserContext, error)
	GetPriority() int
	GetName() string
}

// AuthenticationMiddleware defines the interface for authentication middleware
type AuthenticationMiddleware interface {
	BearerTokenAuth() gin.HandlerFunc
	APIKeyAuth() gin.HandlerFunc
	OptionalAuth() gin.HandlerFunc
	CreateAIAgentAuthMiddleware() gin.HandlerFunc
}

// Logger defines the interface for structured logging
type Logger interface {
	Info(ctx context.Context, msg string, fields ...interface{})
	Warn(ctx context.Context, msg string, fields ...interface{})
	Error(ctx context.Context, msg string, fields ...interface{})
	Debug(ctx context.Context, msg string, fields ...interface{})
}

// JWTClaims represents the claims in a JWT token
type JWTClaims struct {
	UserID      string   `json:"user_id"`
	Email       string   `json:"email"`
	KeyID       string   `json:"key_id"`
	Permissions []string `json:"permissions"`
}

// TokenResponse represents the response for token generation
type TokenResponse struct {
	AccessToken  string    `json:"access_token"`
	RefreshToken string    `json:"refresh_token"`
	TokenType    string    `json:"token_type"`
	ExpiresIn    int64     `json:"expires_in"`
	UserID       string    `json:"user_id"`
	Email        string    `json:"email"`
	GeneratedAt  time.Time `json:"generated_at"`
}

// UserContext represents the authenticated user context
type UserContext struct {
	UserID      string
	Email       string
	KeyID       string
	Permissions []string
	ExpiresAt   time.Time
}
