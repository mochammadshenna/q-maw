package user

import (
	"context"
	"time"

	"q-maw/internal/models"
)

// Repository defines the interface for user data persistence
type Repository interface {
	Create(ctx context.Context, user *models.User) error
	GetByID(ctx context.Context, userID string) (*models.User, error)
	GetByEmail(ctx context.Context, email string) (*models.User, error)
	Update(ctx context.Context, user *models.User) error
	Delete(ctx context.Context, userID string) error
	GetAll(ctx context.Context) ([]*models.User, error)
}

// Cache defines the interface for user caching operations
type Cache interface {
	Get(ctx context.Context, key string) (*models.User, error)
	Set(ctx context.Context, key string, user *models.User, ttl time.Duration) error
	Delete(ctx context.Context, key string) error
	Clear(ctx context.Context) error
}

// Validator defines the interface for user data validation
type Validator interface {
	ValidateEmail(email string) error
	ValidateUserData(user *models.User) error
	ValidateCreateRequest(req CreateUserRequest) error
	ValidateUpdateRequest(req UpdateUserRequest) error
}

// Service defines the interface for user business logic
type Service interface {
	CreateUser(ctx context.Context, req CreateUserRequest) (*models.User, error)
	GetUserByID(ctx context.Context, userID string) (*models.User, error)
	GetUserByEmail(ctx context.Context, email string) (*models.User, error)
	UpdateUser(ctx context.Context, userID string, req UpdateUserRequest) (*models.User, error)
	DeleteUser(ctx context.Context, userID string) error
	CreateOrGetUserByEmail(ctx context.Context, email string) (*models.User, error)
}

// IDGenerator defines the interface for generating unique IDs
type IDGenerator interface {
	GenerateUserID() string
	GenerateSessionID() string
}

// CreateUserRequest represents a request to create a new user
type CreateUserRequest struct {
	Email       string                 `json:"email" binding:"required"`
	Name        string                 `json:"name"`
	Preferences map[string]interface{} `json:"preferences"`
}

// UpdateUserRequest represents a request to update a user
type UpdateUserRequest struct {
	Name        string                 `json:"name"`
	Preferences map[string]interface{} `json:"preferences"`
}

// UserResponse represents a user in API responses
type UserResponse struct {
	UserID      string                 `json:"user_id"`
	Email       string                 `json:"email"`
	Name        string                 `json:"name"`
	Preferences map[string]interface{} `json:"preferences"`
	CreatedAt   time.Time              `json:"created_at"`
	LastActive  time.Time              `json:"last_active"`
}
