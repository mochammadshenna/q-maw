package chat

import (
	"context"
	"fmt"
	"time"

	"q-maw/internal/database"
	"q-maw/internal/models"

	"github.com/firebase/genkit/go/core/logger"
	"github.com/google/uuid"
)

// Manager handles chat management for the AI agent system
type Manager struct {
	db database.AIAgentDatabase
}

// NewManager creates a new chat manager
func NewManager(db database.AIAgentDatabase) *Manager {
	return &Manager{
		db: db,
	}
}

// StartChat starts a new chat within a session
func (m *Manager) StartChat(ctx context.Context, sessionID, userID string, chatType models.ChatType, title string) (*models.Chat, error) {
	// Check if there's already an active chat in this session
	existingChats, err := m.db.GetChatsBySession(ctx, sessionID)
	if err != nil {
		return nil, fmt.Errorf("failed to get existing chats: %w", err)
	}

	// If there's already an active chat, return it
	if len(existingChats) > 0 {
		// Return the most recent chat
		chat := existingChats[0]
		logger.FromContext(ctx).Info("Using existing chat",
			"chat_id", chat.ChatID,
			"session_id", sessionID,
			"user_id", userID,
		)
		return chat, nil
	}

	// Create new chat
	chat := &models.Chat{
		ChatID:    uuid.New().String(),
		SessionID: sessionID,
		UserID:    userID,
		Title:     title,
		ChatType:  string(chatType),
		Context:   make(map[string]interface{}),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	if err := m.db.CreateChat(ctx, chat); err != nil {
		return nil, fmt.Errorf("failed to create chat: %w", err)
	}

	logger.FromContext(ctx).Info("Chat started",
		"chat_id", chat.ChatID,
		"session_id", sessionID,
		"user_id", userID,
		"chat_type", chatType,
	)

	return chat, nil
}

// GetActiveChat gets the most recent active chat for a session
func (m *Manager) GetActiveChat(ctx context.Context, sessionID, userID string) (*models.Chat, error) {
	chats, err := m.db.GetChatsBySession(ctx, sessionID)
	if err != nil {
		return nil, fmt.Errorf("failed to get chats: %w", err)
	}

	if len(chats) == 0 {
		return nil, nil
	}

	// Return the most recent chat
	return chats[0], nil
}

// GetChatByID gets a chat by its ID
func (m *Manager) GetChatByID(ctx context.Context, chatID string) (*models.Chat, error) {
	chat, err := m.db.GetChatByID(ctx, chatID)
	if err != nil {
		return nil, fmt.Errorf("failed to get chat: %w", err)
	}

	return chat, nil
}

// SendMessage sends a message in a chat
func (m *Manager) SendMessage(ctx context.Context, chatID, userID, content string) (*models.Message, error) {
	message := &models.Message{
		MessageID: uuid.New().String(),
		ChatID:    chatID,
		Role:      string(models.MessageRoleUser),
		Content:   content,
		Metadata:  map[string]interface{}{"timestamp": time.Now()},
		CreatedAt: time.Now(),
	}

	if err := m.db.SaveMessage(ctx, message); err != nil {
		return nil, fmt.Errorf("failed to save message: %w", err)
	}

	logger.FromContext(ctx).Info("Message saved",
		"message_id", message.MessageID,
		"chat_id", chatID,
		"user_id", userID,
		"content_length", len(content),
	)

	return message, nil
}

// SaveAIMessage saves an AI response message
func (m *Manager) SaveAIMessage(ctx context.Context, chatID, content string, tokensUsed int) (*models.Message, error) {
	message := &models.Message{
		MessageID:  uuid.New().String(),
		ChatID:     chatID,
		Role:       string(models.MessageRoleAssistant),
		Content:    content,
		TokensUsed: tokensUsed,
		Metadata:   map[string]interface{}{"timestamp": time.Now()},
		CreatedAt:  time.Now(),
	}

	if err := m.db.SaveMessage(ctx, message); err != nil {
		return nil, fmt.Errorf("failed to save AI message: %w", err)
	}

	logger.FromContext(ctx).Info("AI message saved",
		"message_id", message.MessageID,
		"chat_id", chatID,
		"content_length", len(content),
		"tokens_used", tokensUsed,
	)

	return message, nil
}

// GetChatHistory gets the chat history for a chat
func (m *Manager) GetChatHistory(ctx context.Context, chatID string, limit int) ([]*models.Message, error) {
	messages, err := m.db.GetChatHistory(ctx, chatID, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to get chat history: %w", err)
	}

	// Reverse the order to show oldest first
	for i, j := 0, len(messages)-1; i < j; i, j = i+1, j-1 {
		messages[i], messages[j] = messages[j], messages[i]
	}

	return messages, nil
}

// GetRecentMessages gets recent messages for a chat
func (m *Manager) GetRecentMessages(ctx context.Context, chatID string, limit int) ([]*models.Message, error) {
	return m.GetChatHistory(ctx, chatID, limit)
}

// UpdateChatContext updates the context of a chat
func (m *Manager) UpdateChatContext(ctx context.Context, chatID string, context map[string]interface{}) error {
	chat, err := m.db.GetChatByID(ctx, chatID)
	if err != nil {
		return fmt.Errorf("failed to get chat: %w", err)
	}

	if chat == nil {
		return fmt.Errorf("chat not found")
	}

	// Merge with existing context
	for k, v := range context {
		chat.Context[k] = v
	}

	if err := m.db.UpdateChat(ctx, chat); err != nil {
		return fmt.Errorf("failed to update chat context: %w", err)
	}

	logger.FromContext(ctx).Info("Chat context updated",
		"chat_id", chatID,
		"context_keys", len(context),
	)

	return nil
}

// GetChatsBySession gets all chats for a session
func (m *Manager) GetChatsBySession(ctx context.Context, sessionID string) ([]*models.Chat, error) {
	chats, err := m.db.GetChatsBySession(ctx, sessionID)
	if err != nil {
		return nil, fmt.Errorf("failed to get chats by session: %w", err)
	}

	return chats, nil
}

// GetChatStats returns chat statistics
func (m *Manager) GetChatStats(ctx context.Context, chatID string) (*ChatStats, error) {
	messages, err := m.db.GetChatHistory(ctx, chatID, 1000) // Get up to 1000 messages for stats
	if err != nil {
		return nil, fmt.Errorf("failed to get chat history: %w", err)
	}

	stats := &ChatStats{
		TotalMessages:     len(messages),
		UserMessages:      0,
		AssistantMessages: 0,
		SystemMessages:    0,
		TotalTokens:       0,
		AverageTokens:     0,
	}

	for _, message := range messages {
		switch message.Role {
		case string(models.MessageRoleUser):
			stats.UserMessages++
		case string(models.MessageRoleAssistant):
			stats.AssistantMessages++
		case string(models.MessageRoleSystem):
			stats.SystemMessages++
		}

		stats.TotalTokens += message.TokensUsed
	}

	if stats.TotalMessages > 0 {
		stats.AverageTokens = stats.TotalTokens / stats.TotalMessages
	}

	return stats, nil
}

// ChatStats represents chat statistics
type ChatStats struct {
	TotalMessages     int `json:"total_messages"`
	UserMessages      int `json:"user_messages"`
	AssistantMessages int `json:"assistant_messages"`
	SystemMessages    int `json:"system_messages"`
	TotalTokens       int `json:"total_tokens"`
	AverageTokens     int `json:"average_tokens"`
}
