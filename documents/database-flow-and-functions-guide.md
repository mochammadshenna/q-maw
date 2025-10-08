# Database Flow and Functions Guide - Q-MAW

## 🎯 **Overview**

This document outlines the complete database flow, functions, and operations for Q-MAW's AI Agent Pattern with API Key authentication. It shows how data flows through the system and how each database function supports the conversational AI capabilities.

## 🏗️ **Database Architecture Overview**

### **Current vs Enhanced Database Structure**

#### **Current (Simple RAG)**

```
embeddings table → Vector Search → AI Response
```

#### **Enhanced (AI Agent + API Keys)**

```
Users → API Keys → Sessions → Chats → Messages → Context Memory → Enhanced RAG → AI Response
```

## 📊 **Complete Database Schema**

### **1. Core Tables**

#### **Users Table**

```sql
CREATE TABLE users (
    user_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    email TEXT UNIQUE NOT NULL,
    name TEXT,
    preferences JSONB DEFAULT '{}',
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW(),
    last_active TIMESTAMP DEFAULT NOW()
);

-- Indexes
CREATE INDEX idx_users_email ON users(email);
CREATE INDEX idx_users_last_active ON users(last_active);
```

#### **API Keys Table**

```sql
CREATE TABLE api_keys (
    key_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID REFERENCES users(user_id) ON DELETE CASCADE,
    api_key TEXT UNIQUE NOT NULL,
    key_name TEXT NOT NULL,
    environment TEXT NOT NULL DEFAULT 'dev',
    permissions JSONB DEFAULT '{}',
    rate_limit_per_hour INTEGER DEFAULT 1000,
    rate_limit_per_day INTEGER DEFAULT 10000,
    is_active BOOLEAN DEFAULT true,
    expires_at TIMESTAMP,
    last_used_at TIMESTAMP,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- Indexes
CREATE INDEX idx_api_keys_key ON api_keys(api_key);
CREATE INDEX idx_api_keys_user_id ON api_keys(user_id);
CREATE INDEX idx_api_keys_active ON api_keys(is_active);
CREATE INDEX idx_api_keys_environment ON api_keys(environment);
```

#### **Sessions Table**

```sql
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

-- Indexes
CREATE INDEX idx_sessions_user_id ON sessions(user_id);
CREATE INDEX idx_sessions_status ON sessions(status);
CREATE INDEX idx_sessions_expires_at ON sessions(expires_at);
```

#### **Chats Table**

```sql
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

-- Indexes
CREATE INDEX idx_chats_session_id ON chats(session_id);
CREATE INDEX idx_chats_user_id ON chats(user_id);
CREATE INDEX idx_chats_created_at ON chats(created_at);
```

#### **Messages Table**

```sql
CREATE TABLE messages (
    message_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    chat_id UUID REFERENCES chats(chat_id) ON DELETE CASCADE,
    role TEXT NOT NULL,
    content TEXT NOT NULL,
    metadata JSONB DEFAULT '{}',
    tokens_used INTEGER DEFAULT 0,
    created_at TIMESTAMP DEFAULT NOW()
);

-- Indexes
CREATE INDEX idx_messages_chat_id ON messages(chat_id);
CREATE INDEX idx_messages_created_at ON messages(created_at);
CREATE INDEX idx_messages_role ON messages(role);
```

#### **Context Memory Table**

```sql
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

-- Indexes
CREATE INDEX idx_context_memory_user_id ON context_memory(user_id);
CREATE INDEX idx_context_memory_session_id ON context_memory(session_id);
CREATE INDEX idx_context_memory_type ON context_memory(memory_type);
CREATE INDEX idx_context_memory_importance ON context_memory(importance_score);
```

#### **API Key Usage Logs Table**

```sql
CREATE TABLE api_key_usage_logs (
    log_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    api_key TEXT REFERENCES api_keys(api_key) ON DELETE CASCADE,
    user_id UUID REFERENCES users(user_id) ON DELETE CASCADE,
    endpoint TEXT NOT NULL,
    method TEXT NOT NULL,
    status_code INTEGER NOT NULL,
    response_time_ms INTEGER,
    ip_address INET,
    user_agent TEXT,
    created_at TIMESTAMP DEFAULT NOW()
);

-- Indexes
CREATE INDEX idx_usage_logs_api_key ON api_key_usage_logs(api_key);
CREATE INDEX idx_usage_logs_user_id ON api_key_usage_logs(user_id);
CREATE INDEX idx_usage_logs_created_at ON api_key_usage_logs(created_at);
CREATE INDEX idx_usage_logs_endpoint ON api_key_usage_logs(endpoint);
```

#### **Existing Embeddings Table (Enhanced)**

```sql
-- Keep existing embeddings table for RAG
CREATE TABLE embeddings (
    show_id TEXT NOT NULL,
    season_number INTEGER NOT NULL,
    episode_id INTEGER NOT NULL,
    chunk TEXT,
    embedding vector(768),
    PRIMARY KEY (show_id, season_number, episode_id)
);

-- Add new indexes for performance
CREATE INDEX idx_embeddings_show_id ON embeddings(show_id);
CREATE INDEX idx_embeddings_embedding ON embeddings USING ivfflat (embedding vector_cosine_ops);
```

## 🔄 **Database Flow Diagrams**

### **1. User Registration and API Key Creation Flow**

```
User Registration → Create User → Generate API Key → Store API Key → Return API Key
```

### **2. Message Processing Flow**

```
API Request → Validate API Key → Get User Context → Get Session → Get Chat → 
Save User Message → Build Context → Enhanced RAG Query → Generate AI Response → 
Save AI Response → Update Context Memory → Update Session Activity → Return Response
```

### **3. Context Building Flow**

```
User Message → Get User Preferences → Get Chat History → Get Context Memory → 
Get Session State → Build Enhanced Query → Perform RAG Search → Generate Response
```

## 🛠️ **Database Functions and Operations**

### **1. User Management Functions**

#### **Create User**

```go
func (d *Database) CreateUser(ctx context.Context, user *models.User) error {
    query := `
        INSERT INTO users (email, name, preferences)
        VALUES ($1, $2, $3)
        RETURNING user_id, created_at, updated_at
    `
    
    preferencesJSON, err := json.Marshal(user.Preferences)
    if err != nil {
        return err
    }
    
    return d.db.QueryRowContext(ctx, query,
        user.Email, user.Name, preferencesJSON,
    ).Scan(&user.UserID, &user.CreatedAt, &user.UpdatedAt)
}
```

#### **Get User by ID**

```go
func (d *Database) GetUserByID(ctx context.Context, userID string) (*models.User, error) {
    query := `
        SELECT user_id, email, name, preferences, created_at, updated_at, last_active
        FROM users
        WHERE user_id = $1
    `
    
    var user models.User
    var preferencesJSON []byte
    
    err := d.db.QueryRowContext(ctx, query, userID).Scan(
        &user.UserID, &user.Email, &user.Name, &preferencesJSON,
        &user.CreatedAt, &user.UpdatedAt, &user.LastActive,
    )
    
    if err != nil {
        return nil, err
    }
    
    if err := json.Unmarshal(preferencesJSON, &user.Preferences); err != nil {
        return nil, err
    }
    
    return &user, nil
}
```

#### **Update User Preferences**

```go
func (d *Database) UpdateUserPreferences(ctx context.Context, userID string, preferences map[string]interface{}) error {
    query := `
        UPDATE users 
        SET preferences = $2, updated_at = NOW(), last_active = NOW()
        WHERE user_id = $1
    `
    
    preferencesJSON, err := json.Marshal(preferences)
    if err != nil {
        return err
    }
    
    _, err = d.db.ExecContext(ctx, query, userID, preferencesJSON)
    return err
}
```

### **2. API Key Management Functions**

#### **Create API Key**

```go
func (d *Database) CreateAPIKey(ctx context.Context, key *models.APIKey) error {
    query := `
        INSERT INTO api_keys (user_id, api_key, key_name, environment, permissions, 
                             rate_limit_per_hour, rate_limit_per_day, is_active, expires_at)
        VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
        RETURNING key_id, created_at, updated_at
    `
    
    permissionsJSON, err := json.Marshal(key.Permissions)
    if err != nil {
        return err
    }
    
    return d.db.QueryRowContext(ctx, query,
        key.UserID, key.APIKey, key.KeyName, key.Environment, permissionsJSON,
        key.RateLimitPerHour, key.RateLimitPerDay, key.IsActive, key.ExpiresAt,
    ).Scan(&key.KeyID, &key.CreatedAt, &key.UpdatedAt)
}
```

#### **Validate API Key**

```go
func (d *Database) GetAPIKeyByKey(ctx context.Context, apiKey string) (*models.APIKey, error) {
    query := `
        SELECT key_id, user_id, api_key, key_name, environment, permissions,
               rate_limit_per_hour, rate_limit_per_day, is_active, expires_at,
               last_used_at, created_at, updated_at
        FROM api_keys
        WHERE api_key = $1 AND is_active = true
    `
    
    var key models.APIKey
    var permissionsJSON []byte
    
    err := d.db.QueryRowContext(ctx, query, apiKey).Scan(
        &key.KeyID, &key.UserID, &key.APIKey, &key.KeyName, &key.Environment,
        &permissionsJSON, &key.RateLimitPerHour, &key.RateLimitPerDay,
        &key.IsActive, &key.ExpiresAt, &key.LastUsedAt, &key.CreatedAt, &key.UpdatedAt,
    )
    
    if err != nil {
        return nil, err
    }
    
    if err := json.Unmarshal(permissionsJSON, &key.Permissions); err != nil {
        return nil, err
    }
    
    return &key, nil
}
```

#### **Check Rate Limits**

```go
func (d *Database) GetAPIKeyUsageCount(ctx context.Context, apiKey string, since time.Time) (int, error) {
    query := `
        SELECT COUNT(*)
        FROM api_key_usage_logs
        WHERE api_key = $1 AND created_at >= $2
    `
    
    var count int
    err := d.db.QueryRowContext(ctx, query, apiKey, since).Scan(&count)
    return count, err
}
```

### **3. Session Management Functions**

#### **Create Session**

```go
func (d *Database) CreateSession(ctx context.Context, session *models.Session) error {
    query := `
        INSERT INTO sessions (user_id, session_type, status, metadata, expires_at)
        VALUES ($1, $2, $3, $4, $5)
        RETURNING session_id, created_at, last_activity
    `
    
    metadataJSON, err := json.Marshal(session.Metadata)
    if err != nil {
        return err
    }
    
    return d.db.QueryRowContext(ctx, query,
        session.UserID, session.SessionType, session.Status, metadataJSON, session.ExpiresAt,
    ).Scan(&session.SessionID, &session.CreatedAt, &session.LastActivity)
}
```

#### **Get Active Sessions**

```go
func (d *Database) GetActiveSessions(ctx context.Context, userID string) ([]*models.Session, error) {
    query := `
        SELECT session_id, user_id, session_type, status, metadata, 
               created_at, last_activity, expires_at
        FROM sessions
        WHERE user_id = $1 AND status = 'active' AND expires_at > NOW()
        ORDER BY last_activity DESC
    `
    
    rows, err := d.db.QueryContext(ctx, query, userID)
    if err != nil {
        return nil, err
    }
    defer rows.Close()
    
    var sessions []*models.Session
    for rows.Next() {
        var session models.Session
        var metadataJSON []byte
        
        err := rows.Scan(
            &session.SessionID, &session.UserID, &session.SessionType, &session.Status,
            &metadataJSON, &session.CreatedAt, &session.LastActivity, &session.ExpiresAt,
        )
        if err != nil {
            return nil, err
        }
        
        if err := json.Unmarshal(metadataJSON, &session.Metadata); err != nil {
            return nil, err
        }
        
        sessions = append(sessions, &session)
    }
    
    return sessions, nil
}
```

### **4. Chat Management Functions**

#### **Create Chat**

```go
func (d *Database) CreateChat(ctx context.Context, chat *models.Chat) error {
    query := `
        INSERT INTO chats (session_id, user_id, title, chat_type, context)
        VALUES ($1, $2, $3, $4, $5)
        RETURNING chat_id, created_at, updated_at
    `
    
    contextJSON, err := json.Marshal(chat.Context)
    if err != nil {
        return err
    }
    
    return d.db.QueryRowContext(ctx, query,
        chat.SessionID, chat.UserID, chat.Title, chat.ChatType, contextJSON,
    ).Scan(&chat.ChatID, &chat.CreatedAt, &chat.UpdatedAt)
}
```

#### **Get Chat History**

```go
func (d *Database) GetChatHistory(ctx context.Context, chatID string, limit int) ([]*models.Message, error) {
    query := `
        SELECT message_id, chat_id, role, content, metadata, tokens_used, created_at
        FROM messages
        WHERE chat_id = $1
        ORDER BY created_at DESC
        LIMIT $2
    `
    
    rows, err := d.db.QueryContext(ctx, query, chatID, limit)
    if err != nil {
        return nil, err
    }
    defer rows.Close()
    
    var messages []*models.Message
    for rows.Next() {
        var message models.Message
        var metadataJSON []byte
        
        err := rows.Scan(
            &message.MessageID, &message.ChatID, &message.Role, &message.Content,
            &metadataJSON, &message.TokensUsed, &message.CreatedAt,
        )
        if err != nil {
            return nil, err
        }
        
        if err := json.Unmarshal(metadataJSON, &message.Metadata); err != nil {
            return nil, err
        }
        
        messages = append(messages, &message)
    }
    
    // Reverse to get chronological order
    for i, j := 0, len(messages)-1; i < j; i, j = i+1, j-1 {
        messages[i], messages[j] = messages[j], messages[i]
    }
    
    return messages, nil
}
```

### **5. Context Memory Functions**

#### **Save Context Memory**

```go
func (d *Database) SaveContextMemory(ctx context.Context, memory *models.ContextMemory) error {
    query := `
        INSERT INTO context_memory (user_id, session_id, memory_type, key, value, importance_score)
        VALUES ($1, $2, $3, $4, $5, $6)
        RETURNING memory_id, created_at, updated_at
    `
    
    valueJSON, err := json.Marshal(memory.Value)
    if err != nil {
        return err
    }
    
    return d.db.QueryRowContext(ctx, query,
        memory.UserID, memory.SessionID, memory.MemoryType, memory.Key, valueJSON, memory.ImportanceScore,
    ).Scan(&memory.MemoryID, &memory.CreatedAt, &memory.UpdatedAt)
}
```

#### **Get Context Memory**

```go
func (d *Database) GetContextMemory(ctx context.Context, userID, sessionID string) ([]*models.ContextMemory, error) {
    query := `
        SELECT memory_id, user_id, session_id, memory_type, key, value, 
               importance_score, created_at, updated_at
        FROM context_memory
        WHERE user_id = $1 AND session_id = $2
        ORDER BY importance_score DESC, created_at DESC
    `
    
    rows, err := d.db.QueryContext(ctx, query, userID, sessionID)
    if err != nil {
        return nil, err
    }
    defer rows.Close()
    
    var memories []*models.ContextMemory
    for rows.Next() {
        var memory models.ContextMemory
        var valueJSON []byte
        
        err := rows.Scan(
            &memory.MemoryID, &memory.UserID, &memory.SessionID, &memory.MemoryType,
            &memory.Key, &valueJSON, &memory.ImportanceScore, &memory.CreatedAt, &memory.UpdatedAt,
        )
        if err != nil {
            return nil, err
        }
        
        if err := json.Unmarshal(valueJSON, &memory.Value); err != nil {
            return nil, err
        }
        
        memories = append(memories, &memory)
    }
    
    return memories, nil
}
```

### **6. Enhanced RAG Functions**

#### **Enhanced Ask Question with Context**

```go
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

func (d *Database) buildEnhancedQuery(question string, user *models.User, history []*models.Message, memory []*models.ContextMemory) string {
    var parts []string
    
    // Add original question
    parts = append(parts, question)
    
    // Add user preferences context
    if user.Preferences != nil {
        if dietary, ok := user.Preferences["dietary_restrictions"]; ok {
            parts = append(parts, fmt.Sprintf("User dietary restrictions: %v", dietary))
        }
        if roomPrefs, ok := user.Preferences["room_preferences"]; ok {
            parts = append(parts, fmt.Sprintf("User room preferences: %v", roomPrefs))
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
            parts = append(parts, fmt.Sprintf("Recent conversation: %s", strings.Join(recentContext, " | ")))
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
            parts = append(parts, fmt.Sprintf("Relevant context: %s", strings.Join(memoryContext, " | ")))
        }
    }
    
    return strings.Join(parts, ". ")
}

func (d *Database) performRAGQuery(ctx context.Context, enhancedQuery, show string) ([]*ai.Document, error) {
    // Use existing RAG functionality with enhanced query
    res, err := genkit.Retrieve(ctx, d.genkit,
        ai.WithRetriever(d.retriever),
        ai.WithConfig(show),
        ai.WithTextDocs(enhancedQuery))
    if err != nil {
        return nil, err
    }
    
    return res.Documents, nil
}
```

### **7. Usage Tracking Functions**

#### **Log API Key Usage**

```go
func (d *Database) LogAPIKeyUsage(ctx context.Context, log *models.APIKeyUsageLog) error {
    query := `
        INSERT INTO api_key_usage_logs (api_key, user_id, endpoint, method, status_code,
                                       response_time_ms, ip_address, user_agent)
        VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
        RETURNING log_id, created_at
    `
    
    return d.db.QueryRowContext(ctx, query,
        log.APIKey, log.UserID, log.Endpoint, log.Method, log.StatusCode,
        log.ResponseTime, log.IPAddress, log.UserAgent,
    ).Scan(&log.LogID, &log.CreatedAt)
}
```

#### **Get Usage Statistics**

```go
func (d *Database) GetUsageStats(ctx context.Context, userID string, days int) (*models.UsageStats, error) {
    query := `
        SELECT 
            COUNT(*) as total_requests,
            COUNT(DISTINCT DATE(created_at)) as active_days,
            AVG(response_time_ms) as avg_response_time,
            COUNT(CASE WHEN status_code >= 400 THEN 1 END) as error_count
        FROM api_key_usage_logs
        WHERE user_id = $1 AND created_at >= NOW() - INTERVAL '%d days'
    `
    
    var stats models.UsageStats
    err := d.db.QueryRowContext(ctx, fmt.Sprintf(query, days), userID).Scan(
        &stats.TotalRequests, &stats.ActiveDays, &stats.AvgResponseTime, &stats.ErrorCount,
    )
    
    if err != nil {
        return nil, err
    }
    
    return &stats, nil
}
```

## 🔄 **Complete Data Flow Example**

### **1. User Sends Message**

```
1. HTTP Request with API Key
2. Validate API Key → Get User Context
3. Get/Create Session → Get/Create Chat
4. Save User Message to Database
5. Build Enhanced Context:
   - User Preferences
   - Chat History
   - Context Memory
   - Session State
6. Enhanced RAG Query → AI Response
7. Save AI Response to Database
8. Update Context Memory
9. Update Session Activity
10. Log Usage
11. Return Response
```

### **2. Database Operations Sequence**

```sql
-- 1. Validate API Key
SELECT * FROM api_keys WHERE api_key = ? AND is_active = true;

-- 2. Get User
SELECT * FROM users WHERE user_id = ?;

-- 3. Get/Create Session
SELECT * FROM sessions WHERE user_id = ? AND status = 'active';
INSERT INTO sessions (...) VALUES (...);

-- 4. Get/Create Chat
SELECT * FROM chats WHERE session_id = ?;
INSERT INTO chats (...) VALUES (...);

-- 5. Save User Message
INSERT INTO messages (...) VALUES (...);

-- 6. Get Context
SELECT * FROM messages WHERE chat_id = ? ORDER BY created_at DESC LIMIT 10;
SELECT * FROM context_memory WHERE user_id = ? AND session_id = ?;

-- 7. Perform RAG Query
SELECT episode_id, season_number, chunk as content
FROM embeddings
WHERE show_id = ?
ORDER BY embedding <#> ?
LIMIT ?;

-- 8. Save AI Response
INSERT INTO messages (...) VALUES (...);

-- 9. Update Context Memory
INSERT INTO context_memory (...) VALUES (...);

-- 10. Update Session
UPDATE sessions SET last_activity = NOW() WHERE session_id = ?;

-- 11. Log Usage
INSERT INTO api_key_usage_logs (...) VALUES (...);
```

## 📊 **Performance Optimization**

### **1. Database Indexes**

- **Primary Keys** - UUID primary keys for all tables
- **Foreign Keys** - Proper foreign key relationships
- **Composite Indexes** - Multi-column indexes for common queries
- **Partial Indexes** - Indexes on filtered data (active sessions, etc.)

### **2. Query Optimization**

- **Prepared Statements** - Use prepared statements for repeated queries
- **Connection Pooling** - Efficient database connection management
- **Query Caching** - Cache frequently accessed data
- **Batch Operations** - Batch insert/update operations

### **3. Data Archival**

- **Old Sessions** - Archive expired sessions
- **Old Messages** - Archive old chat messages
- **Usage Logs** - Archive old usage logs
- **Context Memory** - Clean up low-importance memories

## 🚀 **Benefits of This Database Design**

### **1. Scalability**

- **Horizontal Scaling** - Can partition by user_id
- **Read Replicas** - Separate read/write operations
- **Caching** - Redis for frequently accessed data
- **Connection Pooling** - Efficient resource usage

### **2. Performance**

- **Optimized Queries** - Efficient database operations
- **Proper Indexing** - Fast data retrieval
- **Batch Operations** - Reduced database round trips
- **Connection Management** - Efficient resource usage

### **3. Reliability**

- **ACID Compliance** - Data consistency
- **Foreign Keys** - Referential integrity
- **Transactions** - Atomic operations
- **Backup/Recovery** - Data protection

### **4. Maintainability**

- **Clear Schema** - Well-defined table structure
- **Documentation** - Comprehensive function documentation
- **Testing** - Unit and integration tests
- **Monitoring** - Performance and usage tracking

This database design provides a solid foundation for Q-MAW's AI Agent Pattern with API Key authentication, supporting scalable, performant, and reliable conversational AI capabilities! 🚀
