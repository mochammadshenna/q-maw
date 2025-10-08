# AI Agent Implementation Plan - Q-MAW

## 🎯 **Implementation Roadmap**

### **Phase 1: Database Schema & Models (Week 1)**

#### **1.1 Database Migration Script**
```sql
-- Create migration file: migrations/001_ai_agent_schema.sql
-- Add new tables for AI agent functionality
-- Update existing database.go to support new schema
```

#### **1.2 Go Models**
```go
// internal/models/user.go
type User struct {
    UserID      string    `db:"user_id" json:"user_id"`
    Email       string    `db:"email" json:"email"`
    Name        string    `db:"name" json:"name"`
    Preferences JSONB     `db:"preferences" json:"preferences"`
    CreatedAt   time.Time `db:"created_at" json:"created_at"`
    UpdatedAt   time.Time `db:"updated_at" json:"updated_at"`
    LastActive  time.Time `db:"last_active" json:"last_active"`
}

// internal/models/session.go
type Session struct {
    SessionID   string    `db:"session_id" json:"session_id"`
    UserID      string    `db:"user_id" json:"user_id"`
    SessionType string    `db:"session_type" json:"session_type"`
    Status      string    `db:"status" json:"status"`
    Metadata    JSONB     `db:"metadata" json:"metadata"`
    CreatedAt   time.Time `db:"created_at" json:"created_at"`
    LastActivity time.Time `db:"last_activity" json:"last_activity"`
    ExpiresAt   time.Time `db:"expires_at" json:"expires_at"`
}

// internal/models/chat.go
type Chat struct {
    ChatID    string    `db:"chat_id" json:"chat_id"`
    SessionID string    `db:"session_id" json:"session_id"`
    UserID    string    `db:"user_id" json:"user_id"`
    Title     string    `db:"title" json:"title"`
    ChatType  string    `db:"chat_type" json:"chat_type"`
    Context   JSONB     `db:"context" json:"context"`
    CreatedAt time.Time `db:"created_at" json:"created_at"`
    UpdatedAt time.Time `db:"updated_at" json:"updated_at"`
}

// internal/models/message.go
type Message struct {
    MessageID string    `db:"message_id" json:"message_id"`
    ChatID    string    `db:"chat_id" json:"chat_id"`
    Role      string    `db:"role" json:"role"`
    Content   string    `db:"content" json:"content"`
    Metadata  JSONB     `db:"metadata" json:"metadata"`
    TokensUsed int      `db:"tokens_used" json:"tokens_used"`
    CreatedAt time.Time `db:"created_at" json:"created_at"`
}
```

### **Phase 2: Enhanced Database Layer (Week 2)**

#### **2.1 Update database.go**
```go
// Add new methods to Database struct
func (d *Database) CreateUser(ctx context.Context, user *User) error
func (d *Database) GetUserByID(ctx context.Context, userID string) (*User, error)
func (d *Database) CreateSession(ctx context.Context, session *Session) error
func (d *Database) GetActiveSessions(ctx context.Context, userID string) ([]*Session, error)
func (d *Database) CreateChat(ctx context.Context, chat *Chat) error
func (d *Database) GetChatHistory(ctx context.Context, chatID string, limit int) ([]*Message, error)
func (d *Database) SaveMessage(ctx context.Context, message *Message) error
func (d *Database) GetContextMemory(ctx context.Context, userID string, sessionID string) ([]*ContextMemory, error)
func (d *Database) SaveContextMemory(ctx context.Context, memory *ContextMemory) error
```

#### **2.2 Context-Aware Query Enhancement**
```go
// Enhanced AskQuestion method with context
func (d *Database) AskQuestionWithContext(ctx context.Context, question, show string, userID, sessionID, chatID string) ([]*ai.Document, error) {
    // Get user preferences
    user, err := d.GetUserByID(ctx, userID)
    if err != nil {
        return nil, err
    }
    
    // Get chat history
    history, err := d.GetChatHistory(ctx, chatID, 10)
    if err != nil {
        return nil, err
    }
    
    // Get context memory
    memory, err := d.GetContextMemory(ctx, userID, sessionID)
    if err != nil {
        return nil, err
    }
    
    // Build enhanced query
    enhancedQuery := d.buildEnhancedQuery(question, user, history, memory)
    
    // Perform RAG query with enhanced context
    return d.performRAGQuery(ctx, enhancedQuery, show)
}
```

### **Phase 3: Session Management (Week 3)**

#### **3.1 Session Manager**
```go
// internal/session/manager.go
type SessionManager struct {
    db     *database.Database
    logger *logrus.Logger
}

func (sm *SessionManager) StartSession(ctx context.Context, userID, sessionType string) (*Session, error)
func (sm *SessionManager) GetActiveSession(ctx context.Context, userID string) (*Session, error)
func (sm *SessionManager) EndSession(ctx context.Context, sessionID string) error
func (sm *SessionManager) RefreshSession(ctx context.Context, sessionID string) error
```

#### **3.2 Chat Manager**
```go
// internal/chat/manager.go
type ChatManager struct {
    db     *database.Database
    logger *logrus.Logger
}

func (cm *ChatManager) StartChat(ctx context.Context, sessionID, userID, chatType, title string) (*Chat, error)
func (cm *ChatManager) SendMessage(ctx context.Context, chatID, userID, content string) (*Message, error)
func (cm *ChatManager) GetChatHistory(ctx context.Context, chatID string, limit int) ([]*Message, error)
func (cm *ChatManager) UpdateChatContext(ctx context.Context, chatID string, context map[string]interface{}) error
```

### **Phase 4: AI Agent Integration (Week 4)**

#### **4.1 AI Agent Service**
```go
// internal/agent/service.go
type AgentService struct {
    db           *database.Database
    sessionMgr   *session.SessionManager
    chatMgr      *chat.ChatManager
    genkit       *genkit.Genkit
    logger       *logrus.Logger
}

func (as *AgentService) ProcessMessage(ctx context.Context, req *ProcessMessageRequest) (*ProcessMessageResponse, error) {
    // 1. Get or create session
    session, err := as.sessionMgr.GetActiveSession(ctx, req.UserID)
    if err != nil {
        session, err = as.sessionMgr.StartSession(ctx, req.UserID, "chat")
        if err != nil {
            return nil, err
        }
    }
    
    // 2. Get or create chat
    chat, err := as.chatMgr.GetActiveChat(ctx, session.SessionID, req.UserID)
    if err != nil {
        chat, err = as.chatMgr.StartChat(ctx, session.SessionID, req.UserID, "general", "New Chat")
        if err != nil {
            return nil, err
        }
    }
    
    // 3. Save user message
    userMessage := &Message{
        ChatID:   chat.ChatID,
        Role:     "user",
        Content:  req.Message,
        Metadata: map[string]interface{}{"timestamp": time.Now()},
    }
    if err := as.chatMgr.SaveMessage(ctx, userMessage); err != nil {
        return nil, err
    }
    
    // 4. Build context for AI
    context := as.buildAIContext(ctx, req.UserID, session.SessionID, chat.ChatID)
    
    // 5. Generate AI response
    response, err := as.generateResponse(ctx, req.Message, context)
    if err != nil {
        return nil, err
    }
    
    // 6. Save AI response
    aiMessage := &Message{
        ChatID:   chat.ChatID,
        Role:     "assistant",
        Content:  response,
        Metadata: map[string]interface{}{"timestamp": time.Now()},
    }
    if err := as.chatMgr.SaveMessage(ctx, aiMessage); err != nil {
        return nil, err
    }
    
    // 7. Update context memory
    as.updateContextMemory(ctx, req.UserID, session.SessionID, req.Message, response)
    
    return &ProcessMessageResponse{
        MessageID: aiMessage.MessageID,
        Content:   response,
        ChatID:    chat.ChatID,
        SessionID: session.SessionID,
    }, nil
}
```

### **Phase 5: API Endpoints (Week 5)**

#### **5.1 Enhanced Server Routes**
```go
// internal/server/server.go - Add new routes
func (s *Server) setupRoutes() {
    // Existing routes...
    
    // AI Agent routes
    v1 := s.Router.Group("/api/v1")
    {
        // Chat management
        v1.POST("/chat/start", s.startChatHandler)
        v1.POST("/chat/send", s.sendMessageHandler)
        v1.GET("/chat/history/:chat_id", s.getChatHistoryHandler)
        v1.GET("/chat/active/:user_id", s.getActiveChatsHandler)
        
        // User management
        v1.POST("/user/create", s.createUserHandler)
        v1.GET("/user/:user_id", s.getUserHandler)
        v1.PUT("/user/preferences", s.updatePreferencesHandler)
        
        // Session management
        v1.GET("/session/active/:user_id", s.getActiveSessionsHandler)
        v1.POST("/session/start", s.startSessionHandler)
        v1.DELETE("/session/:session_id", s.endSessionHandler)
    }
}
```

#### **5.2 Handler Implementations**
```go
// internal/server/handlers.go
func (s *Server) startChatHandler(c *gin.Context) {
    var req StartChatRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }
    
    // Start chat session
    chat, err := s.agentService.StartChat(c.Request.Context(), req.UserID, req.SessionType, req.ChatType, req.Title)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    
    c.JSON(http.StatusOK, gin.H{
        "chat_id":    chat.ChatID,
        "session_id": chat.SessionID,
        "user_id":    chat.UserID,
        "status":     "created",
    })
}

func (s *Server) sendMessageHandler(c *gin.Context) {
    var req SendMessageRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }
    
    // Process message with AI agent
    response, err := s.agentService.ProcessMessage(c.Request.Context(), &ProcessMessageRequest{
        UserID:    req.UserID,
        ChatID:    req.ChatID,
        Message:   req.Message,
        SessionID: req.SessionID,
    })
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    
    c.JSON(http.StatusOK, response)
}
```

## 🧪 **Testing Strategy**

### **Unit Tests**
```go
// tests/agent_test.go
func TestAgentService_ProcessMessage(t *testing.T) {
    // Test message processing with context
}

func TestSessionManager_StartSession(t *testing.T) {
    // Test session creation and management
}

func TestChatManager_SendMessage(t *testing.T) {
    // Test chat message handling
}
```

### **Integration Tests**
```go
// tests/integration/ai_agent_test.go
func TestAIAgentFlow(t *testing.T) {
    // Test complete AI agent flow
    // 1. Create user
    // 2. Start session
    // 3. Start chat
    // 4. Send messages
    // 5. Verify context awareness
    // 6. Verify memory storage
}
```

## 🚀 **Deployment Strategy**

### **Database Migration**
```bash
# Run database migrations
psql -h localhost -U postgres -d qmaw -f migrations/001_ai_agent_schema.sql
```

### **Environment Variables**
```bash
# Add to .env
AI_AGENT_ENABLED=true
SESSION_TIMEOUT=24h
MAX_CHAT_HISTORY=100
MEMORY_RETENTION_DAYS=30
```

### **Configuration Updates**
```go
// internal/config/config.go
type Config struct {
    // Existing config...
    AIAgent AIAgentConfig `json:"ai_agent"`
}

type AIAgentConfig struct {
    Enabled           bool          `json:"enabled"`
    SessionTimeout    time.Duration `json:"session_timeout"`
    MaxChatHistory    int           `json:"max_chat_history"`
    MemoryRetention   time.Duration `json:"memory_retention"`
    ContextWindow     int           `json:"context_window"`
}
```

## 📊 **Monitoring & Analytics**

### **Metrics to Track**
- **Session Metrics** - Active sessions, session duration, session types
- **Chat Metrics** - Messages per chat, response time, user satisfaction
- **Memory Metrics** - Context memory usage, memory accuracy, memory retention
- **Performance Metrics** - Query response time, database performance, AI response time

### **Logging Strategy**
```go
// Enhanced logging for AI agent
logger.FromContext(ctx).Info("AI agent message processed",
    "user_id", userID,
    "session_id", sessionID,
    "chat_id", chatID,
    "message_length", len(message),
    "response_time", responseTime,
    "context_memory_used", len(contextMemory),
)
```

## 🎯 **Success Criteria**

### **Technical Success**
- ✅ All database tables created and functional
- ✅ Session management working correctly
- ✅ Chat history persistence working
- ✅ Context memory storage and retrieval working
- ✅ AI responses include context and memory
- ✅ API endpoints responding correctly
- ✅ Performance meets requirements (< 2s response time)

### **User Experience Success**
- ✅ Users can have continuous conversations
- ✅ AI remembers previous context
- ✅ Personalized responses based on user preferences
- ✅ Seamless session management
- ✅ Context-aware recommendations

## 🚀 **Next Steps**

1. **Start with Phase 1** - Database schema and models
2. **Implement incrementally** - One phase at a time
3. **Test thoroughly** - Unit and integration tests
4. **Monitor performance** - Track metrics and optimize
5. **Iterate and improve** - Based on user feedback

This implementation will transform Q-MAW into a true conversational AI agent with memory, context awareness, and user tracking capabilities! 🎉
