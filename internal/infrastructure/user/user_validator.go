package user

import (
	"fmt"
	"regexp"
	"strings"

	"q-maw/internal/domain/user"
	"q-maw/internal/models"
)

// UserValidator implements the user.Validator interface
type UserValidator struct {
	emailRegex *regexp.Regexp
}

// NewUserValidator creates a new user validator
func NewUserValidator() *UserValidator {
	// RFC 5322 compliant email regex (simplified)
	emailRegex := regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)
	
	return &UserValidator{
		emailRegex: emailRegex,
	}
}

// ValidateEmail validates email format
func (v *UserValidator) ValidateEmail(email string) error {
	if email == "" {
		return fmt.Errorf("email is required")
	}

	if len(email) > 254 {
		return fmt.Errorf("email is too long (max 254 characters)")
	}

	if !v.emailRegex.MatchString(email) {
		return fmt.Errorf("invalid email format: %s", email)
	}

	return nil
}

// ValidateUserData validates user data
func (v *UserValidator) ValidateUserData(user *models.User) error {
	if user == nil {
		return fmt.Errorf("user cannot be nil")
	}

	if err := v.ValidateEmail(user.Email); err != nil {
		return fmt.Errorf("invalid email: %w", err)
	}

	if user.UserID == "" {
		return fmt.Errorf("user ID is required")
	}

	if len(user.UserID) > 255 {
		return fmt.Errorf("user ID is too long (max 255 characters)")
	}

	if user.Name != "" && len(user.Name) > 255 {
		return fmt.Errorf("name is too long (max 255 characters)")
	}

	// Validate name doesn't contain dangerous characters
	if user.Name != "" {
		if strings.ContainsAny(user.Name, "<>\"'&") {
			return fmt.Errorf("name contains invalid characters")
		}
	}

	return nil
}

// ValidateCreateRequest validates a create user request
func (v *UserValidator) ValidateCreateRequest(req user.CreateUserRequest) error {
	if err := v.ValidateEmail(req.Email); err != nil {
		return fmt.Errorf("invalid email: %w", err)
	}

	if req.Name != "" && len(req.Name) > 255 {
		return fmt.Errorf("name is too long (max 255 characters)")
	}

	// Validate name doesn't contain dangerous characters
	if req.Name != "" {
		if strings.ContainsAny(req.Name, "<>\"'&") {
			return fmt.Errorf("name contains invalid characters")
		}
	}

	return nil
}

// ValidateUpdateRequest validates an update user request
func (v *UserValidator) ValidateUpdateRequest(req user.UpdateUserRequest) error {
	if req.Name != "" && len(req.Name) > 255 {
		return fmt.Errorf("name is too long (max 255 characters)")
	}

	// Validate name doesn't contain dangerous characters
	if req.Name != "" {
		if strings.ContainsAny(req.Name, "<>\"'&") {
			return fmt.Errorf("name contains invalid characters")
		}
	}

	return nil
}
