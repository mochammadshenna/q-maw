package user

import (
	"context"
	"fmt"

	"q-maw/internal/domain/user"
	"q-maw/internal/models"
)

// UserRepository implements the user.Repository interface
type UserRepository struct {
	database Database
	logger   interface {
		Info(ctx context.Context, msg string, fields ...interface{})
		Warn(ctx context.Context, msg string, fields ...interface{})
		Error(ctx context.Context, msg string, fields ...interface{})
		Debug(ctx context.Context, msg string, fields ...interface{})
	}
}

// Database defines the interface for database operations
type Database interface {
	CreateUser(ctx context.Context, user *models.User) error
	GetUserByID(ctx context.Context, userID string) (*models.User, error)
	GetUserByEmail(ctx context.Context, email string) (*models.User, error)
	UpdateUser(ctx context.Context, user *models.User) error
	DeleteUser(ctx context.Context, userID string) error
	GetAllUsers(ctx context.Context) ([]*models.User, error)
}

// NewUserRepository creates a new user repository
func NewUserRepository(database Database, logger interface {
	Info(ctx context.Context, msg string, fields ...interface{})
	Warn(ctx context.Context, msg string, fields ...interface{})
	Error(ctx context.Context, msg string, fields ...interface{})
	Debug(ctx context.Context, msg string, fields ...interface{})
}) *UserRepository {
	return &UserRepository{
		database: database,
		logger:   logger,
	}
}

// Create creates a new user in the database
func (r *UserRepository) Create(ctx context.Context, user *models.User) error {
	if user == nil {
		return fmt.Errorf("user cannot be nil")
	}

	if err := r.database.CreateUser(ctx, user); err != nil {
		r.logger.Error(ctx, "Failed to create user in database", "error", err, "user_id", user.UserID)
		return fmt.Errorf("failed to create user: %w", err)
	}

	r.logger.Debug(ctx, "User created in database", "user_id", user.UserID, "email", user.Email)
	return nil
}

// GetByID retrieves a user by ID from the database
func (r *UserRepository) GetByID(ctx context.Context, userID string) (*models.User, error) {
	if userID == "" {
		return nil, fmt.Errorf("user ID cannot be empty")
	}

	user, err := r.database.GetUserByID(ctx, userID)
	if err != nil {
		r.logger.Error(ctx, "Failed to get user by ID from database", "error", err, "user_id", userID)
		return nil, fmt.Errorf("failed to get user by ID: %w", err)
	}

	if user == nil {
		r.logger.Debug(ctx, "User not found in database", "user_id", userID)
		return nil, nil
	}

	r.logger.Debug(ctx, "User retrieved from database by ID", "user_id", userID)
	return user, nil
}

// GetByEmail retrieves a user by email from the database
func (r *UserRepository) GetByEmail(ctx context.Context, email string) (*models.User, error) {
	if email == "" {
		return nil, fmt.Errorf("email cannot be empty")
	}

	user, err := r.database.GetUserByEmail(ctx, email)
	if err != nil {
		r.logger.Error(ctx, "Failed to get user by email from database", "error", err, "email", email)
		return nil, fmt.Errorf("failed to get user by email: %w", err)
	}

	if user == nil {
		r.logger.Debug(ctx, "User not found in database by email", "email", email)
		return nil, nil
	}

	r.logger.Debug(ctx, "User retrieved from database by email", "email", email, "user_id", user.UserID)
	return user, nil
}

// Update updates an existing user in the database
func (r *UserRepository) Update(ctx context.Context, user *models.User) error {
	if user == nil {
		return fmt.Errorf("user cannot be nil")
	}

	if user.UserID == "" {
		return fmt.Errorf("user ID cannot be empty")
	}

	if err := r.database.UpdateUser(ctx, user); err != nil {
		r.logger.Error(ctx, "Failed to update user in database", "error", err, "user_id", user.UserID)
		return fmt.Errorf("failed to update user: %w", err)
	}

	r.logger.Debug(ctx, "User updated in database", "user_id", user.UserID)
	return nil
}

// Delete deletes a user from the database
func (r *UserRepository) Delete(ctx context.Context, userID string) error {
	if userID == "" {
		return fmt.Errorf("user ID cannot be empty")
	}

	if err := r.database.DeleteUser(ctx, userID); err != nil {
		r.logger.Error(ctx, "Failed to delete user from database", "error", err, "user_id", userID)
		return fmt.Errorf("failed to delete user: %w", err)
	}

	r.logger.Debug(ctx, "User deleted from database", "user_id", userID)
	return nil
}

// GetAll retrieves all users from the database
func (r *UserRepository) GetAll(ctx context.Context) ([]*models.User, error) {
	users, err := r.database.GetAllUsers(ctx)
	if err != nil {
		r.logger.Error(ctx, "Failed to get all users from database", "error", err)
		return nil, fmt.Errorf("failed to get all users: %w", err)
	}

	r.logger.Debug(ctx, "All users retrieved from database", "count", len(users))
	return users, nil
}
