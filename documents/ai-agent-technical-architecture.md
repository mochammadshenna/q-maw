# AI Agent Technical Architecture - Q-MAW

## 🏗️ **System Architecture Overview**

### **Current Architecture vs Target Architecture**

#### **Current (Stateless)**
```
User → HTTP API → Database Query → Vector Search → AI Response → User
```

#### **Target (Stateful AI Agent)**
```
User → HTTP API → Session Manager → Chat Manager → AI Agent → Context Memory → Enhanced Response → User
```

## 🔧 **Core Components**

### **1. Database Layer Enhancement**

#### **New Database Schema**
```sql
-- Users table for user management
CREATE TABLE users (
    user_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    email TEXT UNIQUE NOT NULL,
    name TEXT,
    preferences JSONB DEFAULT '{}',
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW(),
    last_active TIMESTAMP DEFAULT NOW()
);

-- Sessions table for session management
CREATE TABLE sessions (
    session_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID REFERENCES users(user_id) ON DELETE CASCADE,
    session_type TEXT DEFAULT 'chat',
    status TEXT DEFAULT 'active',
    metadata JSONB DEFAULT '{}',
    created_at TIMESTAMP DEFAULT NOW(),
    last_activity TIMESTAMP DEFAULT NOW(),
    expires_at TIMESTAMP DEFAULT (NOW() + INTERVAL '24 hours')
);

-- Chats table for conversation management
CREATE TABLE chats (
    chat_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    session_id UUID REFERENCES sessions(session_id) ON DELETE CASCADE,
    user_id UUID REFERENCES users(user_id) ON DELETE CASCADE,
    title TEXT,
    chat_type TEXT DEFAULT 'general',
    context JSONB DEFAULT '{}',
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- Messages table for conversation history
CREATE TABLE messages (
    message_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    chat_id UUID REFERENCES chats(chat_id) ON DELETE CASCADE,
    role TEXT NOT NULL,
    content TEXT NOT NULL,
    metadata JSONB DEFAULT '{}',
    tokens_used INTEGER DEFAULT 0,
    created_at TIMESTAMP DEFAULT NOW()
);

-- Context memory table for AI memory
CREATE TABLE context_memory (
    memory_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID REFERENCES users(user_id) ON DELETE CASCADE,
    session_id UUID REFERENCES sessions(session_id) ON DELETE CASCADE,
    memory_type TEXT NOT NULL,
    key TEXT NOT NULL,
    value JSONB NOT NULL,
    importance_score FLOAT DEFAULT 0.5,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);
```

### **2. Go Models and Interfaces**

#### **User Model**
```go
// internal/models/user.go
package models

import (
    "time"
    "github.com/lib/pq"
)

type User struct {
    UserID      string                 `db:"user_id" json:"user_id"`
    Email       string                 `db:"email" json:"email"`
    Name        string                 `db:"name" json:"name"`
    Preferences map[string]interface{} `db:"preferences" json:"preferences"`
    CreatedAt   time.Time              `db:"created_at" json:"created_at"`
    UpdatedAt   time.Time              `db:"updated_at" json:"updated_at"`
    LastActive  time.Time              `db:"last_active" json:"last_active"`
}

type UserPreferences struct {
    DietaryRestrictions []string `json:"dietary_restrictions"`
    RoomPreferences     []string `json:"room_preferences"`
    Language            string   `json:"language"`
    Timezone            string   `json:"timezone"`
    CommunicationStyle  string   `json:"communication_style"`
}
```

#### **Session Model**
```go
// internal/models/session.go
package models

import (
    "time"
)

type Session struct {
    SessionID    string                 `db:"session_id" json:"session_id"`
    UserID       string                 `db:"user_id" json:"user_id"`
    SessionType  string                 `db:"session_type" json:"session_type"`
    Status       string                 `db:"status" json:"status"`
    Metadata     map[string]interface{} `db:"metadata" json:"metadata"`
    CreatedAt    time.Time              `db:"created_at" json:"created_at"`
    LastActivity time.Time              `db:"last_activity" json:"last_activity"`
    ExpiresAt    time.Time              `db:"expires_at" json:"expires_at"`
}

type SessionType string

const (
    SessionTypeChat           SessionType = "chat"
    SessionTypeCodeReview     SessionType = "code_review"
    SessionTypeMenuGeneration SessionType = "menu_generation"
    SessionTypeHotelManagement SessionType = "hotel_management"
)

type SessionStatus string

const (
    SessionStatusActive  SessionStatus = "active"
    SessionStatusPaused  SessionStatus = "paused"
    SessionStatusExpired SessionStatus = "expired"
    SessionStatusClosed  SessionStatus = "closed"
)
```

#### **Chat Model**
```go
// internal/models/chat.go
package models

import (
    "time"
)

type Chat struct {
    ChatID    string                 `db:"chat_id" json:"chat_id"`
    SessionID string                 `db:"session_id" json:"session_id"`
    UserID    string                 `db:"user_id" json:"user_id"`
    Title     string                 `db:"title" json:"title"`
    ChatType  string                 `db:"chat_type" json:"chat_type"`
    Context   map[string]interface{} `db:"context" json:"context"`
    CreatedAt time.Time              `db:"created_at" json:"created_at"`
    UpdatedAt time.Time              `db:"updated_at" json:"updated_at"`
}

type ChatType string

const (
    ChatTypeGeneral         ChatType = "general"
    ChatTypeMenu            ChatType = "menu"
    ChatTypeCodeReview      ChatType = "code_review"
    ChatTypeHotelManagement ChatType = "hotel_management"
)
```

#### **Message Model**
```go
// internal/models/message.go
package models

import (
    "time"
)

type Message struct {
    MessageID string                 `db:"message_id" json:"message_id"`
    ChatID    string                 `db:"chat_id" json:"chat_id"`
    Role      string                 `db:"role" json:"role"`
    Content   string                 `db:"content" json:"content"`
    Metadata  map[string]interface{} `db:"metadata" json:"metadata"`
    TokensUsed int                   `db:"tokens_used" json:"tokens_used"`
    CreatedAt time.Time              `db:"created_at" json:"created_at"`
}

type MessageRole string

const (
    MessageRoleUser      MessageRole = "user"
    MessageRoleAssistant MessageRole = "assistant"
    MessageRoleSystem    MessageRole = "system"
)
```

### **3. Enhanced Database Layer**

#### **Database Interface**
```go
// internal/database/ai_agent.go
package database

import (
    "context"
    "q-maw/internal/models"
)

type AIAgentDatabase interface {
    // User management
    CreateUser(ctx context.Context, user *models.User) error
    GetUserByID(ctx context.Context, userID string) (*models.User, error)
    GetUserByEmail(ctx context.Context, email string) (*models.User, error)
    UpdateUser(ctx context.Context, user *models.User) error
    UpdateUserPreferences(ctx context.Context, userID string, preferences map[string]interface{}) error
    
    // Session management
    CreateSession(ctx context.Context, session *models.Session) error
    GetSessionByID(ctx context.Context, sessionID string) (*models.Session, error)
    GetActiveSessions(ctx context.Context, userID string) ([]*models.Session, error)
    UpdateSession(ctx context.Context, session *models.Session) error
    EndSession(ctx context.Context, sessionID string) error
    CleanupExpiredSessions(ctx context.Context) error
    
    // Chat management
    CreateChat(ctx context.Context, chat *models.Chat) error
    GetChatByID(ctx context.Context, chatID string) (*models.Chat, error)
    GetChatsBySession(ctx context.Context, sessionID string) ([]*models.Chat, error)
    UpdateChat(ctx context.Context, chat *models.Chat) error
    
    // Message management
    SaveMessage(ctx context.Context, message *models.Message) error
    GetChatHistory(ctx context.Context, chatID string, limit int) ([]*models.Message, error)
    GetRecentMessages(ctx context.Context, chatID string, limit int) ([]*models.Message, error)
    
    // Context memory
    SaveContextMemory(ctx context.Context, memory *models.ContextMemory) error
    GetContextMemory(ctx context.Context, userID, sessionID string) ([]*models.ContextMemory, error)
    UpdateContextMemory(ctx context.Context, memory *models.ContextMemory) error
    CleanupOldMemory(ctx context.Context, retentionDays int) error
}
```

#### **Enhanced Query Building**
```go
// internal/database/context_builder.go
package database

import (
    "context"
    "fmt"
    "strings"
    "q-maw/internal/models"
)

type ContextBuilder struct {
    db *Database
}

func (cb *ContextBuilder) BuildEnhancedQuery(ctx context.Context, originalQuery, show string, userID, sessionID, chatID string) (string, error) {
    // Get user preferences
    user, err := cb.db.GetUserByID(ctx, userID)
    if err != nil {
        return originalQuery, err
    }
    
    // Get chat history
    history, err := cb.db.GetChatHistory(ctx, chatID, 10)
    if err != nil {
        return originalQuery, err
    }
    
    // Get context memory
    memory, err := cb.db.GetContextMemory(ctx, userID, sessionID)
    if err != nil {
        return originalQuery, err
    }
    
    // Build enhanced query
    var enhancedParts []string
    
    // Add original query
    enhancedParts = append(enhancedParts, originalQuery)
    
    // Add user preferences context
    if user.Preferences != nil {
        if dietary, ok := user.Preferences["dietary_restrictions"]; ok {
            enhancedParts = append(enhancedParts, fmt.Sprintf("User dietary restrictions: %v", dietary))
        }
        if roomPrefs, ok := user.Preferences["room_preferences"]; ok {
            enhancedParts = append(enhancedParts, fmt.Sprintf("User room preferences: %v", roomPrefs))
        }
    }
    
    // Add recent conversation context
    if len(history) > 0 {
        var recentContext []string
        for _, msg := range history {
            if msg.Role == "user" {
                recentContext = append(recentContext, fmt.Sprintf("User: %s", msg.Content))
            } else if msg.Role == "assistant" {
                recentContext = append(recentContext, fmt.Sprintf("Assistant: %s", msg.Content))
            }
        }
        if len(recentContext) > 0 {
            enhancedParts = append(enhancedParts, fmt.Sprintf("Recent conversation: %s", strings.Join(recentContext, " | ")))
        }
    }
    
    // Add context memory
    if len(memory) > 0 {
        var memoryContext []string
        for _, mem := range memory {
            if mem.ImportanceScore > 0.7 { // High importance memories
                memoryContext = append(memoryContext, fmt.Sprintf("%s: %v", mem.Key, mem.Value))
            }
        }
        if len(memoryContext) > 0 {
            enhancedParts = append(enhancedParts, fmt.Sprintf("Relevant context: %s", strings.Join(memoryContext, " | ")))
        }
    }
    
    return strings.Join(enhancedParts, ". "), nil
}
```

### **4. Session Management Service**

#### **Session Manager**
```go
// internal/session/manager.go
package session

import (
    "context"
    "time"
    "q-maw/internal/models"
    "q-maw/internal/database"
    "github.com/firebase/genkit/go/core/logger"
)

type Manager struct {
    db     database.AIAgentDatabase
    logger *logrus.Logger
}

func NewManager(db database.AIAgentDatabase, logger *logrus.Logger) *Manager {
    return &Manager{
        db:     db,
        logger: logger,
    }
}

func (m *Manager) StartSession(ctx context.Context, userID string, sessionType models.SessionType) (*models.Session, error) {
    // Check for existing active session
    activeSessions, err := m.db.GetActiveSessions(ctx, userID)
    if err != nil {
        return nil, err
    }
    
    // If user has active session of same type, return it
    for _, session := range activeSessions {
        if session.SessionType == string(sessionType) && session.Status == string(models.SessionStatusActive) {
            // Refresh session
            session.LastActivity = time.Now()
            session.ExpiresAt = time.Now().Add(24 * time.Hour)
            if err := m.db.UpdateSession(ctx, session); err != nil {
                return nil, err
            }
            return session, nil
        }
    }
    
    // Create new session
    session := &models.Session{
        UserID:       userID,
        SessionType:  string(sessionType),
        Status:       string(models.SessionStatusActive),
        Metadata:     make(map[string]interface{}),
        CreatedAt:    time.Now(),
        LastActivity: time.Now(),
        ExpiresAt:    time.Now().Add(24 * time.Hour),
    }
    
    if err := m.db.CreateSession(ctx, session); err != nil {
        return nil, err
    }
    
    logger.FromContext(ctx).Info("Session started",
        "user_id", userID,
        "session_id", session.SessionID,
        "session_type", sessionType,
    )
    
    return session, nil
}

func (m *Manager) GetActiveSession(ctx context.Context, userID string) (*models.Session, error) {
    sessions, err := m.db.GetActiveSessions(ctx, userID)
    if err != nil {
        return nil, err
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

func (m *Manager) EndSession(ctx context.Context, sessionID string) error {
    session, err := m.db.GetSessionByID(ctx, sessionID)
    if err != nil {
        return err
    }
    
    session.Status = string(models.SessionStatusClosed)
    session.LastActivity = time.Now()
    
    if err := m.db.UpdateSession(ctx, session); err != nil {
        return err
    }
    
    logger.FromContext(ctx).Info("Session ended",
        "session_id", sessionID,
        "user_id", session.UserID,
    )
    
    return nil
}
```

### **5. Chat Management Service**

#### **Chat Manager**
```go
// internal/chat/manager.go
package chat

import (
    "context"
    "time"
    "q-maw/internal/models"
    "q-maw/internal/database"
    "github.com/firebase/genkit/go/core/logger"
)

type Manager struct {
    db     database.AIAgentDatabase
    logger *logrus.Logger
}

func NewManager(db database.AIAgentDatabase, logger *logrus.Logger) *Manager {
    return &Manager{
        db:     db,
        logger: logger,
    }
}

func (m *Manager) StartChat(ctx context.Context, sessionID, userID string, chatType models.ChatType, title string) (*models.Chat, error) {
    chat := &models.Chat{
        SessionID: sessionID,
        UserID:    userID,
        Title:     title,
        ChatType:  string(chatType),
        Context:   make(map[string]interface{}),
        CreatedAt: time.Now(),
        UpdatedAt: time.Now(),
    }
    
    if err := m.db.CreateChat(ctx, chat); err != nil {
        return nil, err
    }
    
    logger.FromContext(ctx).Info("Chat started",
        "chat_id", chat.ChatID,
        "session_id", sessionID,
        "user_id", userID,
        "chat_type", chatType,
    )
    
    return chat, nil
}

func (m *Manager) SendMessage(ctx context.Context, chatID, userID, content string) (*models.Message, error) {
    message := &models.Message{
        ChatID:     chatID,
        Role:       string(models.MessageRoleUser),
        Content:    content,
        Metadata:   map[string]interface{}{"timestamp": time.Now()},
        CreatedAt:  time.Now(),
    }
    
    if err := m.db.SaveMessage(ctx, message); err != nil {
        return nil, err
    }
    
    logger.FromContext(ctx).Info("Message saved",
        "message_id", message.MessageID,
        "chat_id", chatID,
        "user_id", userID,
        "content_length", len(content),
    )
    
    return message, nil
}

func (m *Manager) GetChatHistory(ctx context.Context, chatID string, limit int) ([]*models.Message, error) {
    return m.db.GetChatHistory(ctx, chatID, limit)
}
```

### **6. AI Agent Service**

#### **AI Agent Core**
```go
// internal/agent/service.go
package agent

import (
    "context"
    "time"
    "q-maw/internal/models"
    "q-maw/internal/database"
    "q-maw/internal/session"
    "q-maw/internal/chat"
    "github.com/firebase/genkit/go/genkit"
    "github.com/firebase/genkit/go/core/logger"
)

type Service struct {
    db           database.AIAgentDatabase
    sessionMgr   *session.Manager
    chatMgr      *chat.Manager
    genkit       *genkit.Genkit
    logger       *logrus.Logger
}

func NewService(db database.AIAgentDatabase, sessionMgr *session.Manager, chatMgr *chat.Manager, genkit *genkit.Genkit, logger *logrus.Logger) *Service {
    return &Service{
        db:         db,
        sessionMgr: sessionMgr,
        chatMgr:    chatMgr,
        genkit:     genkit,
        logger:     logger,
    }
}

func (s *Service) ProcessMessage(ctx context.Context, req *ProcessMessageRequest) (*ProcessMessageResponse, error) {
    startTime := time.Now()
    
    // 1. Get or create session
    session, err := s.sessionMgr.GetActiveSession(ctx, req.UserID)
    if err != nil {
        return nil, err
    }
    
    if session == nil {
        session, err = s.sessionMgr.StartSession(ctx, req.UserID, models.SessionTypeChat)
        if err != nil {
            return nil, err
        }
    }
    
    // 2. Get or create chat
    chat, err := s.chatMgr.GetActiveChat(ctx, session.SessionID, req.UserID)
    if err != nil {
        return nil, err
    }
    
    if chat == nil {
        chat, err = s.chatMgr.StartChat(ctx, session.SessionID, req.UserID, models.ChatTypeGeneral, "New Chat")
        if err != nil {
            return nil, err
        }
    }
    
    // 3. Save user message
    userMessage, err := s.chatMgr.SendMessage(ctx, chat.ChatID, req.UserID, req.Message)
    if err != nil {
        return nil, err
    }
    
    // 4. Build context for AI
    context, err := s.buildAIContext(ctx, req.UserID, session.SessionID, chat.ChatID)
    if err != nil {
        return nil, err
    }
    
    // 5. Generate AI response
    response, err := s.generateResponse(ctx, req.Message, context)
    if err != nil {
        return nil, err
    }
    
    // 6. Save AI response
    aiMessage := &models.Message{
        ChatID:     chat.ChatID,
        Role:       string(models.MessageRoleAssistant),
        Content:    response,
        Metadata:   map[string]interface{}{"timestamp": time.Now()},
        CreatedAt:  time.Now(),
    }
    if err := s.db.SaveMessage(ctx, aiMessage); err != nil {
        return nil, err
    }
    
    // 7. Update context memory
    if err := s.updateContextMemory(ctx, req.UserID, session.SessionID, req.Message, response); err != nil {
        s.logger.Warnf(ctx, "Failed to update context memory: %v", err)
    }
    
    // 8. Update session activity
    session.LastActivity = time.Now()
    if err := s.db.UpdateSession(ctx, session); err != nil {
        s.logger.Warnf(ctx, "Failed to update session activity: %v", err)
    }
    
    responseTime := time.Since(startTime)
    
    s.logger.Info("Message processed",
        "user_id", req.UserID,
        "session_id", session.SessionID,
        "chat_id", chat.ChatID,
        "message_length", len(req.Message),
        "response_length", len(response),
        "response_time", responseTime,
    )
    
    return &ProcessMessageResponse{
        MessageID: aiMessage.MessageID,
        Content:   response,
        ChatID:    chat.ChatID,
        SessionID: session.SessionID,
        ResponseTime: responseTime,
    }, nil
}

func (s *Service) buildAIContext(ctx context.Context, userID, sessionID, chatID string) (*AIContext, error) {
    // Get user preferences
    user, err := s.db.GetUserByID(ctx, userID)
    if err != nil {
        return nil, err
    }
    
    // Get chat history
    history, err := s.chatMgr.GetChatHistory(ctx, chatID, 10)
    if err != nil {
        return nil, err
    }
    
    // Get context memory
    memory, err := s.db.GetContextMemory(ctx, userID, sessionID)
    if err != nil {
        return nil, err
    }
    
    return &AIContext{
        User:        user,
        History:     history,
        Memory:      memory,
        SessionID:   sessionID,
        ChatID:      chatID,
    }, nil
}

func (s *Service) generateResponse(ctx context.Context, message string, context *AIContext) (string, error) {
    // Build enhanced query with context
    enhancedQuery, err := s.buildEnhancedQuery(message, context)
    if err != nil {
        return "", err
    }
    
    // Use existing RAG flow with enhanced query
    // This would integrate with the existing database.AskQuestion method
    // but with the enhanced context
    
    // For now, return a placeholder response
    return "AI response with context: " + enhancedQuery, nil
}

func (s *Service) buildEnhancedQuery(message string, context *AIContext) (string, error) {
    var parts []string
    
    // Add original message
    parts = append(parts, message)
    
    // Add user preferences
    if context.User.Preferences != nil {
        if dietary, ok := context.User.Preferences["dietary_restrictions"]; ok {
            parts = append(parts, fmt.Sprintf("User dietary restrictions: %v", dietary))
        }
    }
    
    // Add recent conversation context
    if len(context.History) > 0 {
        var recentContext []string
        for _, msg := range context.History {
            if msg.Role == "user" {
                recentContext = append(recentContext, fmt.Sprintf("User: %s", msg.Content))
            }
        }
        if len(recentContext) > 0 {
            parts = append(parts, fmt.Sprintf("Recent conversation: %s", strings.Join(recentContext, " | ")))
        }
    }
    
    return strings.Join(parts, ". "), nil
}

func (s *Service) updateContextMemory(ctx context.Context, userID, sessionID, userMessage, aiResponse string) error {
    // Extract key information from conversation
    memory := &models.ContextMemory{
        UserID:          userID,
        SessionID:       sessionID,
        MemoryType:      "conversation_context",
        Key:             "last_conversation",
        Value:           map[string]interface{}{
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
```

## 🔄 **Data Flow Architecture**

### **Message Processing Flow**
```
1. User sends message → HTTP API
2. API validates request → Extract user_id, session_id, chat_id
3. Session Manager → Get/create active session
4. Chat Manager → Get/create active chat
5. Save user message → Database
6. Build AI context → User preferences + chat history + context memory
7. Generate enhanced query → Add context to original message
8. AI processing → Use existing RAG with enhanced query
9. Save AI response → Database
10. Update context memory → Store important information
11. Return response → User
```

### **Context Building Flow**
```
1. User preferences → Dietary restrictions, room preferences, etc.
2. Chat history → Recent conversation context
3. Context memory → Stored important information
4. Session state → Current session information
5. Enhanced query → Combine all context with original message
6. AI processing → Generate contextual response
```

## 🚀 **Integration Points**

### **1. Existing Database Integration**
- Extend current `database.go` with new AI agent methods
- Maintain backward compatibility with existing RAG functionality
- Add new tables alongside existing `embeddings` table

### **2. Existing API Integration**
- Add new routes to existing `server.go`
- Maintain existing flow endpoints
- Add AI agent endpoints alongside existing functionality

### **3. Existing Genkit Integration**
- Use existing Genkit flows for AI processing
- Enhance flows with context awareness
- Maintain existing tool definitions

## 📊 **Performance Considerations**

### **Database Optimization**
- Proper indexing on frequently queried columns
- Connection pooling for database connections
- Query optimization for context building
- Memory cleanup for old sessions and chats

### **Caching Strategy**
- Cache user preferences
- Cache active sessions
- Cache recent chat history
- Cache context memory

### **Response Time Optimization**
- Parallel context building
- Efficient database queries
- Cached AI responses for common queries
- Streaming responses for long AI processing

## 🔒 **Security Considerations**

### **Data Privacy**
- User data encryption
- Session data protection
- Chat history privacy
- Context memory security

### **Access Control**
- User authentication
- Session validation
- Chat ownership verification
- API rate limiting

### **Data Retention**
- Configurable data retention policies
- Automatic cleanup of old data
- User data deletion on request
- Compliance with privacy regulations

This technical architecture provides a solid foundation for implementing the AI Agent Pattern in Q-MAW, transforming it from a simple content retrieval system into a sophisticated conversational AI assistant! 🚀
