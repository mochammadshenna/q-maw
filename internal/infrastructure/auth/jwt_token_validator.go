package auth

import (
	"context"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"q-maw/internal/domain/auth"
)

// JWTTokenValidator implements the TokenValidator interface
type JWTTokenValidator struct {
	secretKey string
	logger    auth.Logger
}

// NewJWTTokenValidator creates a new JWT token validator
func NewJWTTokenValidator(secretKey string, logger auth.Logger) *JWTTokenValidator {
	return &JWTTokenValidator{
		secretKey: secretKey,
		logger:    logger,
	}
}

// ValidateToken validates a JWT token and returns the claims
func (v *JWTTokenValidator) ValidateToken(ctx context.Context, tokenString string) (*auth.JWTClaims, error) {
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		// Validate signing method
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(v.secretKey), nil
	})

	if err != nil {
		v.logger.Warn(ctx, "Failed to parse token", "error", err)
		return nil, fmt.Errorf("failed to parse token: %w", err)
	}

	if !token.Valid {
		v.logger.Warn(ctx, "Invalid token", "token", tokenString[:min(len(tokenString), 20)]+"...")
		return nil, fmt.Errorf("invalid token")
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		v.logger.Warn(ctx, "Invalid token claims")
		return nil, fmt.Errorf("invalid token claims")
	}

	// Extract claims
	jwtClaims := &auth.JWTClaims{
		UserID:      getStringFromClaims(claims, "user_id"),
		Email:       getStringFromClaims(claims, "email"),
		KeyID:       getStringFromClaims(claims, "key_id"),
		Permissions: getStringSliceFromClaims(claims, "permissions"),
	}

	// Validate required fields
	if jwtClaims.UserID == "" {
		return nil, fmt.Errorf("missing user_id in token claims")
	}
	if jwtClaims.Email == "" {
		return nil, fmt.Errorf("missing email in token claims")
	}
	if jwtClaims.KeyID == "" {
		return nil, fmt.Errorf("missing key_id in token claims")
	}

	v.logger.Debug(ctx, "Token validated successfully", 
		"user_id", jwtClaims.UserID, 
		"email", jwtClaims.Email)

	return jwtClaims, nil
}

// getStringFromClaims safely extracts a string value from JWT claims
func getStringFromClaims(claims jwt.MapClaims, key string) string {
	if value, exists := claims[key]; exists {
		if str, ok := value.(string); ok {
			return str
		}
	}
	return ""
}

// getStringSliceFromClaims safely extracts a string slice from JWT claims
func getStringSliceFromClaims(claims jwt.MapClaims, key string) []string {
	if value, exists := claims[key]; exists {
		if slice, ok := value.([]interface{}); ok {
			result := make([]string, 0, len(slice))
			for _, item := range slice {
				if str, ok := item.(string); ok {
					result = append(result, str)
				}
			}
			return result
		}
	}
	return []string{}
}

// min returns the minimum of two integers
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
