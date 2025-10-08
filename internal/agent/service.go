package agent

import (
	"context"
	"fmt"
	"strings"
	"time"

	"q-maw/internal/chat"
	"q-maw/internal/database"
	"q-maw/internal/models"
	"q-maw/internal/session"

	"github.com/firebase/genkit/go/ai"
	"github.com/firebase/genkit/go/core/logger"
	"github.com/firebase/genkit/go/genkit"
	"github.com/google/uuid"
)

// Service handles AI agent functionality with context awareness and memory
type Service struct {
	db         database.AIAgentDatabase
	sessionMgr *session.Manager
	chatMgr    *chat.Manager
	genkit     *genkit.Genkit
}

// NewService creates a new AI agent service
func NewService(db database.AIAgentDatabase, sessionMgr *session.Manager, chatMgr *chat.Manager, genkit *genkit.Genkit) *Service {
	return &Service{
		db:         db,
		sessionMgr: sessionMgr,
		chatMgr:    chatMgr,
		genkit:     genkit,
	}
}

// ProcessMessage processes a message through the AI agent with full context
func (s *Service) ProcessMessage(ctx context.Context, req *models.ProcessMessageRequest) (*models.ProcessMessageResponse, error) {
	startTime := time.Now()

	// 1. Get or create session
	session, err := s.sessionMgr.GetActiveSession(ctx, req.UserID)
	if err != nil {
		return nil, fmt.Errorf("failed to get active session: %w", err)
	}

	if session == nil {
		session, err = s.sessionMgr.StartSession(ctx, req.UserID, models.SessionTypeChat)
		if err != nil {
			return nil, fmt.Errorf("failed to start session: %w", err)
		}
	}

	// 2. Get or create chat
	chat, err := s.chatMgr.GetActiveChat(ctx, session.SessionID, req.UserID)
	if err != nil {
		return nil, fmt.Errorf("failed to get active chat: %w", err)
	}

	if chat == nil {
		chat, err = s.chatMgr.StartChat(ctx, session.SessionID, req.UserID, models.ChatTypeGeneral, "New Chat")
		if err != nil {
			return nil, fmt.Errorf("failed to start chat: %w", err)
		}
	}

	// 3. Save user message
	_, err = s.chatMgr.SendMessage(ctx, chat.ChatID, req.UserID, req.Message)
	if err != nil {
		return nil, fmt.Errorf("failed to save user message: %w", err)
	}

	// 4. Build context for AI
	aiContext, err := s.buildAIContext(ctx, req.UserID, session.SessionID, chat.ChatID)
	if err != nil {
		return nil, fmt.Errorf("failed to build AI context: %w", err)
	}

	// 5. Generate AI response
	response, tokensUsed, err := s.generateResponse(ctx, req.Message, aiContext)
	if err != nil {
		return nil, fmt.Errorf("failed to generate response: %w", err)
	}

	// 6. Save AI response
	aiMessage, err := s.chatMgr.SaveAIMessage(ctx, chat.ChatID, response, tokensUsed)
	if err != nil {
		return nil, fmt.Errorf("failed to save AI response: %w", err)
	}

	// 7. Update context memory
	if err := s.updateContextMemory(ctx, req.UserID, session.SessionID, req.Message, response); err != nil {
		logger.FromContext(ctx).Warn("Failed to update context memory", "error", err)
	}

	// 8. Update session activity
	session.LastActivity = time.Now()
	if err := s.db.UpdateSession(ctx, session); err != nil {
		logger.FromContext(ctx).Warn("Failed to update session activity", "error", err)
	}

	responseTime := time.Since(startTime)

	logger.FromContext(ctx).Info("Message processed",
		"user_id", req.UserID,
		"session_id", session.SessionID,
		"chat_id", chat.ChatID,
		"message_length", len(req.Message),
		"response_length", len(response),
		"response_time", responseTime,
		"tokens_used", tokensUsed,
	)

	return &models.ProcessMessageResponse{
		MessageID:    aiMessage.MessageID,
		Content:      response,
		ChatID:       chat.ChatID,
		SessionID:    session.SessionID,
		ResponseTime: responseTime,
	}, nil
}

// AIContext represents the context for AI processing
type AIContext struct {
	User        *models.User
	Session     *models.Session
	Chat        *models.Chat
	History     []*models.Message
	Memory      []*models.ContextMemory
	Preferences map[string]interface{}
}

// buildAIContext builds comprehensive context for AI processing
func (s *Service) buildAIContext(ctx context.Context, userID, sessionID, chatID string) (*AIContext, error) {
	// Get user information
	user, err := s.db.GetUserByID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	// Get session information
	session, err := s.db.GetSessionByID(ctx, sessionID)
	if err != nil {
		return nil, fmt.Errorf("failed to get session: %w", err)
	}

	// Get chat information
	chat, err := s.db.GetChatByID(ctx, chatID)
	if err != nil {
		return nil, fmt.Errorf("failed to get chat: %w", err)
	}

	// Get chat history
	history, err := s.chatMgr.GetChatHistory(ctx, chatID, 10)
	if err != nil {
		return nil, fmt.Errorf("failed to get chat history: %w", err)
	}

	// Get context memory
	memory, err := s.db.GetContextMemory(ctx, userID, sessionID)
	if err != nil {
		return nil, fmt.Errorf("failed to get context memory: %w", err)
	}

	return &AIContext{
		User:        user,
		Session:     session,
		Chat:        chat,
		History:     history,
		Memory:      memory,
		Preferences: user.Preferences,
	}, nil
}

// generateResponse generates an AI response with context
func (s *Service) generateResponse(ctx context.Context, message string, aiContext *AIContext) (string, int, error) {
	// Build enhanced query with context
	enhancedQuery, err := s.buildEnhancedQuery(message, aiContext)
	if err != nil {
		return "", 0, fmt.Errorf("failed to build enhanced query: %w", err)
	}

	// Use Genkit to generate response
	resp, err := genkit.Generate(ctx, s.genkit,
		ai.WithPrompt(enhancedQuery),
		ai.WithModelName("googleai/gemini-2.5-flash"),
	)
	if err != nil {
		return "", 0, fmt.Errorf("failed to generate AI response: %w", err)
	}

	response := resp.Text()
	// Estimate tokens (rough approximation: 1 token ≈ 4 characters)
	tokensUsed := len(response) / 4

	return response, tokensUsed, nil
}

// buildEnhancedQuery builds an enhanced query with user context and memory
func (s *Service) buildEnhancedQuery(message string, aiContext *AIContext) (string, error) {
	var parts []string

	// Add original message
	parts = append(parts, message)

	// Add user preferences context
	if aiContext.Preferences != nil {
		if dietary, ok := aiContext.Preferences["dietary_restrictions"]; ok {
			parts = append(parts, fmt.Sprintf("User dietary restrictions: %v", dietary))
		}
		if roomPrefs, ok := aiContext.Preferences["room_preferences"]; ok {
			parts = append(parts, fmt.Sprintf("User room preferences: %v", roomPrefs))
		}
		if language, ok := aiContext.Preferences["language"]; ok {
			parts = append(parts, fmt.Sprintf("User language preference: %v", language))
		}
	}

	// Add recent conversation context
	if len(aiContext.History) > 0 {
		var recentContext []string
		for _, msg := range aiContext.History {
			switch msg.Role {
			case "user":
				recentContext = append(recentContext, fmt.Sprintf("User: %s", msg.Content))
			case "assistant":
				recentContext = append(recentContext, fmt.Sprintf("Assistant: %s", msg.Content))
			default:
				recentContext = append(recentContext, fmt.Sprintf("Unknown: %s", msg.Content))
			}
		}
		if len(recentContext) > 0 {
			parts = append(parts, fmt.Sprintf("Recent conversation: %s", strings.Join(recentContext, " | ")))
		}
	}

	// Add context memory
	if len(aiContext.Memory) > 0 {
		var memoryContext []string
		for _, mem := range aiContext.Memory {
			if mem.ImportanceScore > 0.7 { // High importance memories
				memoryContext = append(memoryContext, fmt.Sprintf("%s: %v", mem.Key, mem.Value))
			}
		}
		if len(memoryContext) > 0 {
			parts = append(parts, fmt.Sprintf("Relevant context: %s", strings.Join(memoryContext, " | ")))
		}
	}

	return strings.Join(parts, ". "), nil
}

// generateContextualResponse generates a contextual response based on the enhanced query
func (s *Service) generateContextualResponse(enhancedQuery string, aiContext *AIContext) string {
	// This is a simplified response generation
	// In a real implementation, this would use the actual AI model with the enhanced query

	// Extract key information from the query
	hasDietaryRestrictions := strings.Contains(enhancedQuery, "dietary_restrictions")
	hasRoomPreferences := strings.Contains(enhancedQuery, "room_preferences")
	hasRecentConversation := strings.Contains(enhancedQuery, "Recent conversation")
	hasRelevantContext := strings.Contains(enhancedQuery, "Relevant context")

	// Build contextual response
	var responseParts []string

	// Base response
	responseParts = append(responseParts, "I understand your request. ")

	// Add context-aware elements
	if hasDietaryRestrictions {
		responseParts = append(responseParts, "I'll keep your dietary restrictions in mind. ")
	}

	if hasRoomPreferences {
		responseParts = append(responseParts, "I'll consider your room preferences. ")
	}

	if hasRecentConversation {
		responseParts = append(responseParts, "Building on our previous conversation, ")
	}

	if hasRelevantContext {
		responseParts = append(responseParts, "Based on the context I have, ")
	}

	// Add the main response
	responseParts = append(responseParts, "here's what I can help you with regarding your request.")

	// Add personalized touch
	if aiContext.User != nil && aiContext.User.Name != "" {
		responseParts = append(responseParts, fmt.Sprintf(" Is there anything specific you'd like me to help you with, %s?", aiContext.User.Name))
	}

	return strings.Join(responseParts, "")
}

// updateContextMemory updates the context memory with new information
func (s *Service) updateContextMemory(ctx context.Context, userID, sessionID, userMessage, aiResponse string) error {
	// Extract key information from conversation
	memory := &models.ContextMemory{
		MemoryID:   uuid.New().String(),
		UserID:     userID,
		SessionID:  sessionID,
		MemoryType: string(models.MemoryTypeConversationContext),
		Key:        "last_conversation",
		Value: map[string]interface{}{
			"user_message": userMessage,
			"ai_response":  aiResponse,
			"timestamp":    time.Now(),
		},
		ImportanceScore: 0.7,
		CreatedAt:       time.Now(),
		UpdatedAt:       time.Now(),
	}

	return s.db.SaveContextMemory(ctx, memory)
}

// GetUserContext gets the current context for a user
func (s *Service) GetUserContext(ctx context.Context, userID string) (*UserContext, error) {
	// Get user information
	user, err := s.db.GetUserByID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	// Get active sessions
	sessions, err := s.db.GetActiveSessions(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get active sessions: %w", err)
	}

	// Get context memory
	memory, err := s.db.GetContextMemory(ctx, userID, "")
	if err != nil {
		return nil, fmt.Errorf("failed to get context memory: %w", err)
	}

	return &UserContext{
		User:     user,
		Sessions: sessions,
		Memory:   memory,
	}, nil
}

// UserContext represents the current context for a user
type UserContext struct {
	User     *models.User
	Sessions []*models.Session
	Memory   []*models.ContextMemory
}

// CleanupOldMemory cleans up old context memory
func (s *Service) CleanupOldMemory(ctx context.Context, retentionDays int) error {
	if err := s.db.CleanupOldMemory(ctx, retentionDays); err != nil {
		return fmt.Errorf("failed to cleanup old memory: %w", err)
	}

	logger.FromContext(ctx).Info("Old context memory cleaned up",
		"retention_days", retentionDays,
	)

	return nil
}
