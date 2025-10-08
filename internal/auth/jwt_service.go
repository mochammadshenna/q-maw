package auth

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"time"

	"q-maw/internal/database"
	"q-maw/internal/models"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

// JWTService handles JWT token generation and validation
type JWTService struct {
	db            *database.Database
	secretKey     string
	issuer        string
	tokenExpiry   time.Duration
	refreshExpiry time.Duration
}

// JWTClaims represents the claims in the JWT token
type JWTClaims struct {
	UserID      string   `json:"user_id"`
	Email       string   `json:"email"`
	KeyID       string   `json:"key_id"`
	Permissions []string `json:"permissions"`
	jwt.RegisteredClaims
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

// NewJWTService creates a new JWT service instance
func NewJWTService(db *database.Database) *JWTService {
	// Generate a secure secret key if not provided
	secretKey := generateSecureKey()

	return &JWTService{
		db:            db,
		secretKey:     secretKey,
		issuer:        "q-maw",
		tokenExpiry:   24 * time.Hour,     // 24 hours
		refreshExpiry: 7 * 24 * time.Hour, // 7 days
	}
}

// generateSecureKey generates a secure random key for JWT signing
func generateSecureKey() string {
	bytes := make([]byte, 32) // 256 bits
	rand.Read(bytes)
	return hex.EncodeToString(bytes)
}

// GenerateTokenPair generates both access and refresh tokens for a user
func (j *JWTService) GenerateTokenPair(email string, apiKey *models.APIKey, user *models.User) (*TokenResponse, error) {
	if user == nil {
		// Create user if not exists
		var err error
		user, err = j.createOrGetUser(email)
		if err != nil {
			return nil, fmt.Errorf("failed to create/get user: %w", err)
		}
	}

	if apiKey == nil {
		// Generate a new API key for this user
		var err error
		apiKey, err = j.generateAPIKey(user.UserID, email)
		if err != nil {
			return nil, fmt.Errorf("failed to generate API key: %w", err)
		}
	}

	// Generate access token
	accessToken, err := j.generateAccessToken(user, apiKey)
	if err != nil {
		return nil, fmt.Errorf("failed to generate access token: %w", err)
	}

	// Generate refresh token
	refreshToken, err := j.generateRefreshToken(user, apiKey)
	if err != nil {
		return nil, fmt.Errorf("failed to generate refresh token: %w", err)
	}

	return &TokenResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		TokenType:    "Bearer",
		ExpiresIn:    int64(j.tokenExpiry.Seconds()),
		UserID:       user.UserID,
		Email:        user.Email,
		GeneratedAt:  time.Now(),
	}, nil
}

// generateAccessToken creates a short-lived access token
func (j *JWTService) generateAccessToken(user *models.User, apiKey *models.APIKey) (string, error) {
	now := time.Now()

	// Convert permissions to string slice
	permissions := []string{}
	if apiKey.Permissions != nil {
		permissions = append(permissions, apiKey.Permissions.Flows...)
		if apiKey.Permissions.ChatSessions {
			permissions = append(permissions, "chat_sessions")
		}
		if apiKey.Permissions.CodeReview {
			permissions = append(permissions, "code_review")
		}
		if apiKey.Permissions.MenuGeneration {
			permissions = append(permissions, "menu_generation")
		}
		if apiKey.Permissions.HotelManagement {
			permissions = append(permissions, "hotel_management")
		}
		if apiKey.Permissions.AdminAccess {
			permissions = append(permissions, "admin_access")
		}
		if apiKey.Permissions.ReadOnly {
			permissions = append(permissions, "read_only")
		}
	}

	claims := &JWTClaims{
		UserID:      user.UserID,
		Email:       user.Email,
		KeyID:       apiKey.KeyID,
		Permissions: permissions,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    j.issuer,
			Subject:   user.UserID,
			Audience:  []string{"q-maw-api"},
			ExpiresAt: jwt.NewNumericDate(now.Add(j.tokenExpiry)),
			NotBefore: jwt.NewNumericDate(now),
			IssuedAt:  jwt.NewNumericDate(now),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(j.secretKey))
}

// generateRefreshToken creates a long-lived refresh token
func (j *JWTService) generateRefreshToken(user *models.User, apiKey *models.APIKey) (string, error) {
	now := time.Now()

	// Convert permissions to string slice
	permissions := []string{}
	if apiKey.Permissions != nil {
		permissions = append(permissions, apiKey.Permissions.Flows...)
		if apiKey.Permissions.ChatSessions {
			permissions = append(permissions, "chat_sessions")
		}
		if apiKey.Permissions.CodeReview {
			permissions = append(permissions, "code_review")
		}
		if apiKey.Permissions.MenuGeneration {
			permissions = append(permissions, "menu_generation")
		}
		if apiKey.Permissions.HotelManagement {
			permissions = append(permissions, "hotel_management")
		}
		if apiKey.Permissions.AdminAccess {
			permissions = append(permissions, "admin_access")
		}
		if apiKey.Permissions.ReadOnly {
			permissions = append(permissions, "read_only")
		}
	}

	claims := &JWTClaims{
		UserID:      user.UserID,
		Email:       user.Email,
		KeyID:       apiKey.KeyID,
		Permissions: permissions,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    j.issuer,
			Subject:   user.UserID,
			Audience:  []string{"q-maw-refresh"},
			ExpiresAt: jwt.NewNumericDate(now.Add(j.refreshExpiry)),
			NotBefore: jwt.NewNumericDate(now),
			IssuedAt:  jwt.NewNumericDate(now),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(j.secretKey))
}

// ValidateToken validates a JWT token and returns the claims
func (j *JWTService) ValidateToken(tokenString string) (*JWTClaims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &JWTClaims{}, func(token *jwt.Token) (interface{}, error) {
		// Validate signing method
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(j.secretKey), nil
	})

	if err != nil {
		return nil, fmt.Errorf("failed to parse token: %w", err)
	}

	if claims, ok := token.Claims.(*JWTClaims); ok && token.Valid {
		return claims, nil
	}

	return nil, fmt.Errorf("invalid token")
}

// RefreshToken generates a new token pair using a refresh token
func (j *JWTService) RefreshToken(refreshTokenString string) (*TokenResponse, error) {
	claims, err := j.ValidateToken(refreshTokenString)
	if err != nil {
		return nil, fmt.Errorf("invalid refresh token: %w", err)
	}

	// Get user and API key from database
	ctx := context.Background()
	user, err := j.db.GetUserByID(ctx, claims.UserID)
	if err != nil {
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	apiKey, err := j.db.GetAPIKeyByID(ctx, claims.KeyID)
	if err != nil {
		return nil, fmt.Errorf("failed to get API key: %w", err)
	}

	// Generate new token pair
	return j.GenerateTokenPair(user.Email, apiKey, user)
}

// createOrGetUser creates a new user or gets existing one
func (j *JWTService) createOrGetUser(email string) (*models.User, error) {
	ctx := context.Background()

	// Try to get existing user first
	user, err := j.db.GetUserByEmail(ctx, email)
	if err == nil && user != nil {
		return user, nil
	}

	// Create new user
	user = &models.User{
		UserID:      uuid.New().String(),
		Email:       email,
		Name:        "", // Will be updated later
		Preferences: make(map[string]interface{}),
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
		LastActive:  time.Now(),
	}

	if err := j.db.CreateUser(ctx, user); err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	return user, nil
}

// generateAPIKey creates a new API key for the user
func (j *JWTService) generateAPIKey(userID, email string) (*models.APIKey, error) {
	ctx := context.Background()

	apiKey := &models.APIKey{
		KeyID:       uuid.New().String(),
		UserID:      userID,
		APIKey:      generateSecureKey(),
		KeyName:     fmt.Sprintf("JWT token for %s", email),
		Environment: "production",
		Permissions: &models.APIKeyPermissions{
			Flows:           []string{"*"}, // All flows
			ChatSessions:    true,
			CodeReview:      true,
			MenuGeneration:  true,
			HotelManagement: true,
			AdminAccess:     false,
			ReadOnly:        false,
		},
		RateLimitPerHour: 1000,
		RateLimitPerDay:  10000,
		IsActive:         true,
		CreatedAt:        time.Now(),
		UpdatedAt:        time.Now(),
	}

	if err := j.db.CreateAPIKey(ctx, apiKey); err != nil {
		return nil, fmt.Errorf("failed to create API key: %w", err)
	}

	return apiKey, nil
}

// generateUserID generates a unique user ID
func generateUserID() string {
	return uuid.New().String()
}

// generateKeyID generates a unique key ID
func generateKeyID() string {
	return uuid.New().String()
}
