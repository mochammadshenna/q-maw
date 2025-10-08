package services

import (
	"context"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"q-maw/internal/domain/auth"
	"q-maw/internal/domain/user"
	"q-maw/internal/models"
)

// JWTTokenService implements the JWT token generation and validation business logic
type JWTTokenService struct {
	tokenGenerator TokenGenerator
	tokenValidator TokenValidator
	userService    user.Service
	apiKeyManager  auth.APIKeyManager
	logger         auth.Logger
}

// TokenGenerator defines the interface for token generation
type TokenGenerator interface {
	GenerateAccessToken(ctx context.Context, user *models.User, apiKey *models.APIKey) (string, error)
	GenerateRefreshToken(ctx context.Context, user *models.User, apiKey *models.APIKey) (string, error)
}

// TokenValidator defines the interface for token validation
type TokenValidator interface {
	ValidateToken(ctx context.Context, tokenString string) (*auth.JWTClaims, error)
}

// NewJWTTokenService creates a new JWT token service with dependency injection
func NewJWTTokenService(
	tokenGenerator TokenGenerator,
	tokenValidator TokenValidator,
	userService user.Service,
	apiKeyManager auth.APIKeyManager,
	logger auth.Logger,
) *JWTTokenService {
	return &JWTTokenService{
		tokenGenerator: tokenGenerator,
		tokenValidator: tokenValidator,
		userService:    userService,
		apiKeyManager:  apiKeyManager,
		logger:         logger,
	}
}

// GenerateTokenPair generates both access and refresh tokens for a user
func (s *JWTTokenService) GenerateTokenPair(ctx context.Context, email string, apiKey *models.APIKey, user *models.User) (*auth.TokenResponse, error) {
	if user == nil {
		// Create user if not exists
		var err error
		user, err = s.userService.CreateOrGetUserByEmail(ctx, email)
		if err != nil {
			s.logger.Error(ctx, "Failed to create/get user", "error", err, "email", email)
			return nil, fmt.Errorf("failed to create/get user: %w", err)
		}
	}

	if apiKey == nil {
		// Generate a new API key for this user
		var err error
		apiKey, err = s.apiKeyManager.GenerateAPIKeyForUser(ctx, user.UserID, email)
		if err != nil {
			s.logger.Error(ctx, "Failed to generate API key", "error", err, "user_id", user.UserID)
			return nil, fmt.Errorf("failed to generate API key: %w", err)
		}
	}

	// Generate access token
	accessToken, err := s.tokenGenerator.GenerateAccessToken(ctx, user, apiKey)
	if err != nil {
		s.logger.Error(ctx, "Failed to generate access token", "error", err, "user_id", user.UserID)
		return nil, fmt.Errorf("failed to generate access token: %w", err)
	}

	// Generate refresh token
	refreshToken, err := s.tokenGenerator.GenerateRefreshToken(ctx, user, apiKey)
	if err != nil {
		s.logger.Error(ctx, "Failed to generate refresh token", "error", err, "user_id", user.UserID)
		return nil, fmt.Errorf("failed to generate refresh token: %w", err)
	}

	s.logger.Info(ctx, "Token pair generated successfully", 
		"user_id", user.UserID, 
		"email", email)

	return &auth.TokenResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		TokenType:    "Bearer",
		ExpiresIn:    int64(24 * time.Hour.Seconds()), // 24 hours
		UserID:       user.UserID,
		Email:        user.Email,
		GeneratedAt:  time.Now(),
	}, nil
}

// RefreshToken generates a new token pair using a refresh token
func (s *JWTTokenService) RefreshToken(ctx context.Context, refreshTokenString string) (*auth.TokenResponse, error) {
	claims, err := s.tokenValidator.ValidateToken(ctx, refreshTokenString)
	if err != nil {
		s.logger.Warn(ctx, "Invalid refresh token", "error", err)
		return nil, fmt.Errorf("invalid refresh token: %w", err)
	}

	// Get user and API key from database
	user, err := s.userService.GetUserByID(ctx, claims.UserID)
	if err != nil {
		s.logger.Error(ctx, "Failed to get user", "error", err, "user_id", claims.UserID)
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	apiKey, err := s.apiKeyManager.GetAPIKeyByID(ctx, claims.KeyID)
	if err != nil {
		s.logger.Error(ctx, "Failed to get API key", "error", err, "key_id", claims.KeyID)
		return nil, fmt.Errorf("failed to get API key: %w", err)
	}

	// Generate new token pair
	tokenResponse, err := s.GenerateTokenPair(ctx, user.Email, apiKey, user)
	if err != nil {
		return nil, fmt.Errorf("failed to generate new token pair: %w", err)
	}

	s.logger.Info(ctx, "Token refreshed successfully", 
		"user_id", user.UserID, 
		"email", user.Email)

	return tokenResponse, nil
}

// ValidateToken validates a JWT token and returns the claims
func (s *JWTTokenService) ValidateToken(ctx context.Context, tokenString string) (*auth.JWTClaims, error) {
	claims, err := s.tokenValidator.ValidateToken(ctx, tokenString)
	if err != nil {
		s.logger.Warn(ctx, "Token validation failed", "error", err)
		return nil, fmt.Errorf("token validation failed: %w", err)
	}

	s.logger.Debug(ctx, "Token validated successfully", 
		"user_id", claims.UserID, 
		"email", claims.Email)

	return claims, nil
}
