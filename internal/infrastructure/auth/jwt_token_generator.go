package auth

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"q-maw/internal/domain/auth"
	"q-maw/internal/models"
)

// JWTTokenGenerator implements the TokenGenerator interface
type JWTTokenGenerator struct {
	secretKey     string
	issuer        string
	tokenExpiry   time.Duration
	refreshExpiry time.Duration
	logger        auth.Logger
}

// NewJWTTokenGenerator creates a new JWT token generator
func NewJWTTokenGenerator(logger auth.Logger) *JWTTokenGenerator {
	return &JWTTokenGenerator{
		secretKey:     GenerateSecureKey(),
		issuer:        "q-maw",
		tokenExpiry:   24 * time.Hour,     // 24 hours
		refreshExpiry: 7 * 24 * time.Hour, // 7 days
		logger:        logger,
	}
}

// GenerateAccessToken creates a short-lived access token
func (g *JWTTokenGenerator) GenerateAccessToken(ctx context.Context, user *models.User, apiKey *models.APIKey) (string, error) {
	now := time.Now()
	
	// Convert permissions to string slice
	permissions := g.convertPermissionsToStringSlice(apiKey.Permissions)

	claims := &auth.JWTClaims{
		UserID:      user.UserID,
		Email:       user.Email,
		KeyID:       apiKey.KeyID,
		Permissions: permissions,
	}

	// Create JWT token with standard claims
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id":     claims.UserID,
		"email":       claims.Email,
		"key_id":      claims.KeyID,
		"permissions": claims.Permissions,
		"iss":         g.issuer,
		"sub":         user.UserID,
		"aud":         []string{"q-maw-api"},
		"exp":         now.Add(g.tokenExpiry).Unix(),
		"nbf":         now.Unix(),
		"iat":         now.Unix(),
	})

	signedToken, err := token.SignedString([]byte(g.secretKey))
	if err != nil {
		g.logger.Error(ctx, "Failed to sign access token", "error", err, "user_id", user.UserID)
		return "", fmt.Errorf("failed to sign access token: %w", err)
	}

	g.logger.Debug(ctx, "Access token generated", "user_id", user.UserID, "expires_in", g.tokenExpiry)
	return signedToken, nil
}

// GenerateRefreshToken creates a long-lived refresh token
func (g *JWTTokenGenerator) GenerateRefreshToken(ctx context.Context, user *models.User, apiKey *models.APIKey) (string, error) {
	now := time.Now()
	
	// Convert permissions to string slice
	permissions := g.convertPermissionsToStringSlice(apiKey.Permissions)

	claims := &auth.JWTClaims{
		UserID:      user.UserID,
		Email:       user.Email,
		KeyID:       apiKey.KeyID,
		Permissions: permissions,
	}

	// Create JWT token with standard claims
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id":     claims.UserID,
		"email":       claims.Email,
		"key_id":      claims.KeyID,
		"permissions": claims.Permissions,
		"iss":         g.issuer,
		"sub":         user.UserID,
		"aud":         []string{"q-maw-refresh"},
		"exp":         now.Add(g.refreshExpiry).Unix(),
		"nbf":         now.Unix(),
		"iat":         now.Unix(),
	})

	signedToken, err := token.SignedString([]byte(g.secretKey))
	if err != nil {
		g.logger.Error(ctx, "Failed to sign refresh token", "error", err, "user_id", user.UserID)
		return "", fmt.Errorf("failed to sign refresh token: %w", err)
	}

	g.logger.Debug(ctx, "Refresh token generated", "user_id", user.UserID, "expires_in", g.refreshExpiry)
	return signedToken, nil
}

// convertPermissionsToStringSlice converts APIKeyPermissions to string slice
func (g *JWTTokenGenerator) convertPermissionsToStringSlice(permissions *models.APIKeyPermissions) []string {
	if permissions == nil {
		return []string{}
	}

	result := make([]string, 0)
	
	// Add flow permissions
	result = append(result, permissions.Flows...)
	
	// Add boolean permissions
	if permissions.ChatSessions {
		result = append(result, "chat_sessions")
	}
	if permissions.CodeReview {
		result = append(result, "code_review")
	}
	if permissions.MenuGeneration {
		result = append(result, "menu_generation")
	}
	if permissions.HotelManagement {
		result = append(result, "hotel_management")
	}
	if permissions.AdminAccess {
		result = append(result, "admin_access")
	}
	if permissions.ReadOnly {
		result = append(result, "read_only")
	}

	return result
}

// GenerateSecureKey generates a secure random key for JWT signing
func GenerateSecureKey() string {
	bytes := make([]byte, 32) // 256 bits
	rand.Read(bytes)
	return hex.EncodeToString(bytes)
}
