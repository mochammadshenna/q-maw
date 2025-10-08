package session

import (
	"context"
	"fmt"
	"time"

	"q-maw/internal/database"
	"q-maw/internal/models"

	"github.com/firebase/genkit/go/core/logger"
	"github.com/google/uuid"
)

// Manager handles session management for the AI agent system
type Manager struct {
	db database.AIAgentDatabase
}

// NewManager creates a new session manager
func NewManager(db database.AIAgentDatabase) *Manager {
	return &Manager{
		db: db,
	}
}

// StartSession starts a new session for a user
func (m *Manager) StartSession(ctx context.Context, userID string, sessionType models.SessionType) (*models.Session, error) {
	// Check for existing active session of the same type
	activeSessions, err := m.db.GetActiveSessions(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get active sessions: %w", err)
	}

	// If user has active session of same type, return it
	for _, session := range activeSessions {
		if session.SessionType == string(sessionType) && session.Status == string(models.SessionStatusActive) {
			// Refresh session
			session.LastActivity = time.Now()
			session.ExpiresAt = time.Now().Add(24 * time.Hour)
			if err := m.db.UpdateSession(ctx, session); err != nil {
				return nil, fmt.Errorf("failed to refresh session: %w", err)
			}

			logger.FromContext(ctx).Info("Session refreshed",
				"user_id", userID,
				"session_id", session.SessionID,
				"session_type", sessionType,
			)

			return session, nil
		}
	}

	// Create new session
	session := &models.Session{
		SessionID:    uuid.New().String(),
		UserID:       userID,
		SessionType:  string(sessionType),
		Status:       string(models.SessionStatusActive),
		Metadata:     make(map[string]interface{}),
		CreatedAt:    time.Now(),
		LastActivity: time.Now(),
		ExpiresAt:    time.Now().Add(24 * time.Hour),
	}

	if err := m.db.CreateSession(ctx, session); err != nil {
		return nil, fmt.Errorf("failed to create session: %w", err)
	}

	logger.FromContext(ctx).Info("Session started",
		"user_id", userID,
		"session_id", session.SessionID,
		"session_type", sessionType,
	)

	return session, nil
}

// GetActiveSession gets the most recent active session for a user
func (m *Manager) GetActiveSession(ctx context.Context, userID string) (*models.Session, error) {
	sessions, err := m.db.GetActiveSessions(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get active sessions: %w", err)
	}

	if len(sessions) == 0 {
		return nil, nil
	}

	// Return most recent active session
	var latestSession *models.Session
	for _, session := range sessions {
		if session.Status == string(models.SessionStatusActive) {
			if latestSession == nil || session.LastActivity.After(latestSession.LastActivity) {
				latestSession = session
			}
		}
	}

	return latestSession, nil
}

// GetActiveSessionByType gets an active session of a specific type for a user
func (m *Manager) GetActiveSessionByType(ctx context.Context, userID string, sessionType models.SessionType) (*models.Session, error) {
	sessions, err := m.db.GetActiveSessions(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get active sessions: %w", err)
	}

	for _, session := range sessions {
		if session.SessionType == string(sessionType) && session.Status == string(models.SessionStatusActive) {
			return session, nil
		}
	}

	return nil, nil
}

// RefreshSession refreshes an existing session
func (m *Manager) RefreshSession(ctx context.Context, sessionID string) (*models.Session, error) {
	session, err := m.db.GetSessionByID(ctx, sessionID)
	if err != nil {
		return nil, fmt.Errorf("failed to get session: %w", err)
	}

	if session == nil {
		return nil, fmt.Errorf("session not found")
	}

	if session.Status != string(models.SessionStatusActive) {
		return nil, fmt.Errorf("session is not active")
	}

	// Update session activity
	session.LastActivity = time.Now()
	session.ExpiresAt = time.Now().Add(24 * time.Hour)

	if err := m.db.UpdateSession(ctx, session); err != nil {
		return nil, fmt.Errorf("failed to refresh session: %w", err)
	}

	logger.FromContext(ctx).Info("Session refreshed",
		"session_id", sessionID,
		"user_id", session.UserID,
	)

	return session, nil
}

// EndSession ends a session
func (m *Manager) EndSession(ctx context.Context, sessionID string) error {
	session, err := m.db.GetSessionByID(ctx, sessionID)
	if err != nil {
		return fmt.Errorf("failed to get session: %w", err)
	}

	if session == nil {
		return fmt.Errorf("session not found")
	}

	if err := m.db.EndSession(ctx, sessionID); err != nil {
		return fmt.Errorf("failed to end session: %w", err)
	}

	logger.FromContext(ctx).Info("Session ended",
		"session_id", sessionID,
		"user_id", session.UserID,
	)

	return nil
}

// PauseSession pauses a session
func (m *Manager) PauseSession(ctx context.Context, sessionID string) error {
	session, err := m.db.GetSessionByID(ctx, sessionID)
	if err != nil {
		return fmt.Errorf("failed to get session: %w", err)
	}

	if session == nil {
		return fmt.Errorf("session not found")
	}

	session.Status = string(models.SessionStatusPaused)
	session.LastActivity = time.Now()

	if err := m.db.UpdateSession(ctx, session); err != nil {
		return fmt.Errorf("failed to pause session: %w", err)
	}

	logger.FromContext(ctx).Info("Session paused",
		"session_id", sessionID,
		"user_id", session.UserID,
	)

	return nil
}

// ResumeSession resumes a paused session
func (m *Manager) ResumeSession(ctx context.Context, sessionID string) error {
	session, err := m.db.GetSessionByID(ctx, sessionID)
	if err != nil {
		return fmt.Errorf("failed to get session: %w", err)
	}

	if session == nil {
		return fmt.Errorf("session not found")
	}

	if session.Status != string(models.SessionStatusPaused) {
		return fmt.Errorf("session is not paused")
	}

	session.Status = string(models.SessionStatusActive)
	session.LastActivity = time.Now()
	session.ExpiresAt = time.Now().Add(24 * time.Hour)

	if err := m.db.UpdateSession(ctx, session); err != nil {
		return fmt.Errorf("failed to resume session: %w", err)
	}

	logger.FromContext(ctx).Info("Session resumed",
		"session_id", sessionID,
		"user_id", session.UserID,
	)

	return nil
}

// CleanupExpiredSessions cleans up expired sessions
func (m *Manager) CleanupExpiredSessions(ctx context.Context) error {
	if err := m.db.CleanupExpiredSessions(ctx); err != nil {
		return fmt.Errorf("failed to cleanup expired sessions: %w", err)
	}

	logger.FromContext(ctx).Info("Expired sessions cleaned up")
	return nil
}

// GetSessionStats returns session statistics
func (m *Manager) GetSessionStats(ctx context.Context, userID string) (*SessionStats, error) {
	sessions, err := m.db.GetActiveSessions(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get active sessions: %w", err)
	}

	stats := &SessionStats{
		TotalSessions:   len(sessions),
		ActiveSessions:  0,
		PausedSessions:  0,
		ExpiredSessions: 0,
		SessionTypes:    make(map[string]int),
	}

	for _, session := range sessions {
		switch session.Status {
		case string(models.SessionStatusActive):
			stats.ActiveSessions++
		case string(models.SessionStatusPaused):
			stats.PausedSessions++
		case string(models.SessionStatusExpired):
			stats.ExpiredSessions++
		}

		stats.SessionTypes[session.SessionType]++
	}

	return stats, nil
}

// SessionStats represents session statistics
type SessionStats struct {
	TotalSessions   int            `json:"total_sessions"`
	ActiveSessions  int            `json:"active_sessions"`
	PausedSessions  int            `json:"paused_sessions"`
	ExpiredSessions int            `json:"expired_sessions"`
	SessionTypes    map[string]int `json:"session_types"`
}
