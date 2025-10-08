package user

import (
	"github.com/google/uuid"
)

// UUIDGenerator implements the user.IDGenerator interface using UUID
type UUIDGenerator struct{}

// NewUUIDGenerator creates a new UUID generator
func NewUUIDGenerator() *UUIDGenerator {
	return &UUIDGenerator{}
}

// GenerateUserID generates a unique user ID using UUID
func (g *UUIDGenerator) GenerateUserID() string {
	return uuid.New().String()
}

// GenerateSessionID generates a unique session ID using UUID
func (g *UUIDGenerator) GenerateSessionID() string {
	return uuid.New().String()
}
