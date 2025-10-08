package services

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"q-maw/internal/domain/user"
	"q-maw/internal/models"
)

// UserService implements the user business logic
type UserService struct {
	repository user.Repository
	cache      user.Cache
	validator  user.Validator
	idGenerator user.IDGenerator
	logger     interface {
		Info(ctx context.Context, msg string, fields ...interface{})
		Warn(ctx context.Context, msg string, fields ...interface{})
		Error(ctx context.Context, msg string, fields ...interface{})
		Debug(ctx context.Context, msg string, fields ...interface{})
	}
}

// NewUserService creates a new user service with dependency injection
func NewUserService(
	repository user.Repository,
	cache user.Cache,
	validator user.Validator,
	idGenerator user.IDGenerator,
	logger interface {
		Info(ctx context.Context, msg string, fields ...interface{})
		Warn(ctx context.Context, msg string, fields ...interface{})
		Error(ctx context.Context, msg string, fields ...interface{})
		Debug(ctx context.Context, msg string, fields ...interface{})
	},
) *UserService {
	return &UserService{
		repository:  repository,
		cache:      cache,
		validator:  validator,
		idGenerator: idGenerator,
		logger:     logger,
	}
}

// CreateUser creates a new user
func (s *UserService) CreateUser(ctx context.Context, req user.CreateUserRequest) (*models.User, error) {
	// Validate request
	if err := s.validator.ValidateCreateRequest(req); err != nil {
		s.logger.Warn(ctx, "Invalid create user request", "error", err, "email", req.Email)
		return nil, fmt.Errorf("invalid request: %w", err)
	}

	// Check if user already exists
	existingUser, err := s.repository.GetByEmail(ctx, req.Email)
	if err != nil {
		s.logger.Error(ctx, "Failed to check existing user", "error", err, "email", req.Email)
		return nil, fmt.Errorf("failed to check existing user: %w", err)
	}

	if existingUser != nil {
		s.logger.Warn(ctx, "User already exists", "email", req.Email)
		return nil, fmt.Errorf("user with email %s already exists", req.Email)
	}

	// Create new user
	newUser := &models.User{
		UserID:      s.idGenerator.GenerateUserID(),
		Email:       req.Email,
		Name:        req.Name,
		Preferences: req.Preferences,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
		LastActive:  time.Now(),
	}

	// Validate user data
	if err := s.validator.ValidateUserData(newUser); err != nil {
		s.logger.Warn(ctx, "Invalid user data", "error", err, "email", req.Email)
		return nil, fmt.Errorf("invalid user data: %w", err)
	}

	// Save to repository
	if err := s.repository.Create(ctx, newUser); err != nil {
		s.logger.Error(ctx, "Failed to create user", "error", err, "email", req.Email)
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	// Cache the user
	cacheKey := fmt.Sprintf("user:%s", newUser.UserID)
	if err := s.cache.Set(ctx, cacheKey, newUser, 30*time.Minute); err != nil {
		s.logger.Warn(ctx, "Failed to cache user", "error", err, "user_id", newUser.UserID)
	}

	s.logger.Info(ctx, "User created successfully", 
		"user_id", newUser.UserID, 
		"email", newUser.Email)

	return newUser, nil
}

// GetUserByID retrieves a user by ID
func (s *UserService) GetUserByID(ctx context.Context, userID string) (*models.User, error) {
	if userID == "" {
		return nil, fmt.Errorf("user ID is required")
	}

	// Try cache first
	cacheKey := fmt.Sprintf("user:%s", userID)
	cachedUser, err := s.cache.Get(ctx, cacheKey)
	if err == nil && cachedUser != nil {
		s.logger.Debug(ctx, "User retrieved from cache", "user_id", userID)
		return cachedUser, nil
	}

	// Get from repository
	user, err := s.repository.GetByID(ctx, userID)
	if err != nil {
		s.logger.Error(ctx, "Failed to get user by ID", "error", err, "user_id", userID)
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	if user == nil {
		s.logger.Warn(ctx, "User not found", "user_id", userID)
		return nil, fmt.Errorf("user not found")
	}

	// Cache the result
	if err := s.cache.Set(ctx, cacheKey, user, 30*time.Minute); err != nil {
		s.logger.Warn(ctx, "Failed to cache user", "error", err, "user_id", userID)
	}

	s.logger.Debug(ctx, "User retrieved from repository", "user_id", userID)
	return user, nil
}

// GetUserByEmail retrieves a user by email
func (s *UserService) GetUserByEmail(ctx context.Context, email string) (*models.User, error) {
	if email == "" {
		return nil, fmt.Errorf("email is required")
	}

	// Validate email format
	if err := s.validator.ValidateEmail(email); err != nil {
		s.logger.Warn(ctx, "Invalid email format", "error", err, "email", email)
		return nil, fmt.Errorf("invalid email format: %w", err)
	}

	// Try cache first
	cacheKey := fmt.Sprintf("user:email:%s", email)
	cachedUser, err := s.cache.Get(ctx, cacheKey)
	if err == nil && cachedUser != nil {
		s.logger.Debug(ctx, "User retrieved from cache by email", "email", email)
		return cachedUser, nil
	}

	// Get from repository
	user, err := s.repository.GetByEmail(ctx, email)
	if err != nil {
		s.logger.Error(ctx, "Failed to get user by email", "error", err, "email", email)
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	if user == nil {
		s.logger.Debug(ctx, "User not found by email", "email", email)
		return nil, nil // User not found is not an error
	}

	// Cache the result
	if err := s.cache.Set(ctx, cacheKey, user, 30*time.Minute); err != nil {
		s.logger.Warn(ctx, "Failed to cache user", "error", err, "user_id", user.UserID)
	}

	s.logger.Debug(ctx, "User retrieved from repository by email", "email", email)
	return user, nil
}

// UpdateUser updates an existing user
func (s *UserService) UpdateUser(ctx context.Context, userID string, req user.UpdateUserRequest) (*models.User, error) {
	if userID == "" {
		return nil, fmt.Errorf("user ID is required")
	}

	// Validate request
	if err := s.validator.ValidateUpdateRequest(req); err != nil {
		s.logger.Warn(ctx, "Invalid update user request", "error", err, "user_id", userID)
		return nil, fmt.Errorf("invalid request: %w", err)
	}

	// Get existing user
	existingUser, err := s.GetUserByID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get existing user: %w", err)
	}

	// Update fields
	if req.Name != "" {
		existingUser.Name = req.Name
	}
	if req.Preferences != nil {
		existingUser.Preferences = req.Preferences
	}
	existingUser.UpdatedAt = time.Now()

	// Validate updated user data
	if err := s.validator.ValidateUserData(existingUser); err != nil {
		s.logger.Warn(ctx, "Invalid updated user data", "error", err, "user_id", userID)
		return nil, fmt.Errorf("invalid user data: %w", err)
	}

	// Save to repository
	if err := s.repository.Update(ctx, existingUser); err != nil {
		s.logger.Error(ctx, "Failed to update user", "error", err, "user_id", userID)
		return nil, fmt.Errorf("failed to update user: %w", err)
	}

	// Update cache
	cacheKey := fmt.Sprintf("user:%s", userID)
	if err := s.cache.Set(ctx, cacheKey, existingUser, 30*time.Minute); err != nil {
		s.logger.Warn(ctx, "Failed to update user cache", "error", err, "user_id", userID)
	}

	s.logger.Info(ctx, "User updated successfully", "user_id", userID)
	return existingUser, nil
}

// DeleteUser deletes a user
func (s *UserService) DeleteUser(ctx context.Context, userID string) error {
	if userID == "" {
		return fmt.Errorf("user ID is required")
	}

	// Check if user exists
	_, err := s.GetUserByID(ctx, userID)
	if err != nil {
		return fmt.Errorf("failed to get user for deletion: %w", err)
	}

	// Delete from repository
	if err := s.repository.Delete(ctx, userID); err != nil {
		s.logger.Error(ctx, "Failed to delete user", "error", err, "user_id", userID)
		return fmt.Errorf("failed to delete user: %w", err)
	}

	// Remove from cache
	cacheKey := fmt.Sprintf("user:%s", userID)
	if err := s.cache.Delete(ctx, cacheKey); err != nil {
		s.logger.Warn(ctx, "Failed to remove user from cache", "error", err, "user_id", userID)
	}

	s.logger.Info(ctx, "User deleted successfully", "user_id", userID)
	return nil
}

// CreateOrGetUserByEmail creates a new user or gets existing one
func (s *UserService) CreateOrGetUserByEmail(ctx context.Context, email string) (*models.User, error) {
	if email == "" {
		return nil, fmt.Errorf("email is required")
	}

	// Try to get existing user first
	existingUser, err := s.GetUserByEmail(ctx, email)
	if err != nil {
		return nil, fmt.Errorf("failed to check existing user: %w", err)
	}

	if existingUser != nil {
		s.logger.Debug(ctx, "Existing user found", "user_id", existingUser.UserID, "email", email)
		return existingUser, nil
	}

	// Create new user
	createReq := user.CreateUserRequest{
		Email:       email,
		Name:        "", // Will be updated later
		Preferences: make(map[string]interface{}),
	}

	newUser, err := s.CreateUser(ctx, createReq)
	if err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	s.logger.Info(ctx, "New user created", "user_id", newUser.UserID, "email", email)
	return newUser, nil
}
