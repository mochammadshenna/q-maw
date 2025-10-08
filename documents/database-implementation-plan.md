# Database Implementation Plan - Q-MAW

## 🎯 **Implementation Overview**

This document provides a step-by-step implementation plan for the enhanced database layer that supports Q-MAW's AI Agent Pattern with API Key authentication.

## 📋 **Implementation Phases**

### **Phase 1: Database Schema Setup (Week 1)**

#### **1.1 Create Migration Files**
```bash
# Create migration directory structure
mkdir -p migrations
mkdir -p internal/database/migrations
```

#### **1.2 Migration Files**

**Migration 1: Core Tables**
```sql
-- migrations/001_core_tables.sql
-- Create users table
CREATE TABLE users (
    user_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    email TEXT UNIQUE NOT NULL,
    name TEXT,
    preferences JSONB DEFAULT '{}',
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW(),
    last_active TIMESTAMP DEFAULT NOW()
);

-- Create api_keys table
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

-- Create sessions table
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

-- Create chats table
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

-- Create messages table
CREATE TABLE messages (
    message_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    chat_id UUID REFERENCES chats(chat_id) ON DELETE CASCADE,
    role TEXT NOT NULL,
    content TEXT NOT NULL,
    metadata JSONB DEFAULT '{}',
    tokens_used INTEGER DEFAULT 0,
    created_at TIMESTAMP DEFAULT NOW()
);

-- Create context_memory table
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

-- Create api_key_usage_logs table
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
```

**Migration 2: Indexes**
```sql
-- migrations/002_indexes.sql
-- Users indexes
CREATE INDEX idx_users_email ON users(email);
CREATE INDEX idx_users_last_active ON users(last_active);

-- API Keys indexes
CREATE INDEX idx_api_keys_key ON api_keys(api_key);
CREATE INDEX idx_api_keys_user_id ON api_keys(user_id);
CREATE INDEX idx_api_keys_active ON api_keys(is_active);
CREATE INDEX idx_api_keys_environment ON api_keys(environment);

-- Sessions indexes
CREATE INDEX idx_sessions_user_id ON sessions(user_id);
CREATE INDEX idx_sessions_status ON sessions(status);
CREATE INDEX idx_sessions_expires_at ON sessions(expires_at);

-- Chats indexes
CREATE INDEX idx_chats_session_id ON chats(session_id);
CREATE INDEX idx_chats_user_id ON chats(user_id);
CREATE INDEX idx_chats_created_at ON chats(created_at);

-- Messages indexes
CREATE INDEX idx_messages_chat_id ON messages(chat_id);
CREATE INDEX idx_messages_created_at ON messages(created_at);
CREATE INDEX idx_messages_role ON messages(role);

-- Context Memory indexes
CREATE INDEX idx_context_memory_user_id ON context_memory(user_id);
CREATE INDEX idx_context_memory_session_id ON context_memory(session_id);
CREATE INDEX idx_context_memory_type ON context_memory(memory_type);
CREATE INDEX idx_context_memory_importance ON context_memory(importance_score);

-- Usage Logs indexes
CREATE INDEX idx_usage_logs_api_key ON api_key_usage_logs(api_key);
CREATE INDEX idx_usage_logs_user_id ON api_key_usage_logs(user_id);
CREATE INDEX idx_usage_logs_created_at ON api_key_usage_logs(created_at);
CREATE INDEX idx_usage_logs_endpoint ON api_key_usage_logs(endpoint);
```

#### **1.3 Database Migration Script**
```go
// internal/database/migrate.go
package database

import (
    "context"
    "database/sql"
    "fmt"
    "io/ioutil"
    "path/filepath"
    "sort"
    "strings"
    "github.com/firebase/genkit/go/core/logger"
)

type Migration struct {
    Version int
    Name    string
    SQL     string
}

func (d *Database) RunMigrations(ctx context.Context) error {
    // Create migrations table if it doesn't exist
    createMigrationsTable := `
        CREATE TABLE IF NOT EXISTS schema_migrations (
            version INTEGER PRIMARY KEY,
            name TEXT NOT NULL,
            applied_at TIMESTAMP DEFAULT NOW()
        )
    `
    
    if _, err := d.db.ExecContext(ctx, createMigrationsTable); err != nil {
        return fmt.Errorf("failed to create migrations table: %w", err)
    }
    
    // Get applied migrations
    appliedMigrations, err := d.getAppliedMigrations(ctx)
    if err != nil {
        return err
    }
    
    // Load migration files
    migrations, err := d.loadMigrations()
    if err != nil {
        return err
    }
    
    // Apply pending migrations
    for _, migration := range migrations {
        if _, exists := appliedMigrations[migration.Version]; exists {
            continue
        }
        
        logger.FromContext(ctx).Info("Applying migration",
            "version", migration.Version,
            "name", migration.Name,
        )
        
        if err := d.applyMigration(ctx, migration); err != nil {
            return fmt.Errorf("failed to apply migration %d: %w", migration.Version, err)
        }
    }
    
    logger.FromContext(ctx).Info("All migrations applied successfully")
    return nil
}

func (d *Database) loadMigrations() ([]Migration, error) {
    migrationsDir := "migrations"
    files, err := filepath.Glob(filepath.Join(migrationsDir, "*.sql"))
    if err != nil {
        return nil, err
    }
    
    var migrations []Migration
    for _, file := range files {
        filename := filepath.Base(file)
        if !strings.HasSuffix(filename, ".sql") {
            continue
        }
        
        // Extract version from filename (e.g., "001_core_tables.sql" -> 1)
        var version int
        if _, err := fmt.Sscanf(filename, "%d_", &version); err != nil {
            continue
        }
        
        content, err := ioutil.ReadFile(file)
        if err != nil {
            return nil, err
        }
        
        name := strings.TrimSuffix(filename, ".sql")
        name = strings.TrimPrefix(name, fmt.Sprintf("%03d_", version))
        
        migrations = append(migrations, Migration{
            Version: version,
            Name:    name,
            SQL:     string(content),
        })
    }
    
    sort.Slice(migrations, func(i, j int) bool {
        return migrations[i].Version < migrations[j].Version
    })
    
    return migrations, nil
}

func (d *Database) applyMigration(ctx context.Context, migration Migration) error {
    // Start transaction
    tx, err := d.db.BeginTx(ctx, nil)
    if err != nil {
        return err
    }
    defer tx.Rollback()
    
    // Execute migration SQL
    if _, err := tx.ExecContext(ctx, migration.SQL); err != nil {
        return err
    }
    
    // Record migration as applied
    recordMigration := `
        INSERT INTO schema_migrations (version, name)
        VALUES ($1, $2)
    `
    if _, err := tx.ExecContext(ctx, recordMigration, migration.Version, migration.Name); err != nil {
        return err
    }
    
    // Commit transaction
    return tx.Commit()
}

func (d *Database) getAppliedMigrations(ctx context.Context) (map[int]bool, error) {
    query := `SELECT version FROM schema_migrations ORDER BY version`
    rows, err := d.db.QueryContext(ctx, query)
    if err != nil {
        return nil, err
    }
    defer rows.Close()
    
    applied := make(map[int]bool)
    for rows.Next() {
        var version int
        if err := rows.Scan(&version); err != nil {
            return nil, err
        }
        applied[version] = true
    }
    
    return applied, nil
}
```

### **Phase 2: Go Models and Interfaces (Week 2)**

#### **2.1 Create Model Files**
```bash
# Create model files
mkdir -p internal/models
touch internal/models/user.go
touch internal/models/api_key.go
touch internal/models/session.go
touch internal/models/chat.go
touch internal/models/message.go
touch internal/models/context_memory.go
touch internal/models/usage_log.go
```

#### **2.2 User Model**
```go
// internal/models/user.go
package models

import (
    "time"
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

// Request/Response models
type CreateUserRequest struct {
    Email       string                 `json:"email" binding:"required,email"`
    Name        string                 `json:"name" binding:"required"`
    Preferences map[string]interface{} `json:"preferences"`
}

type UpdateUserRequest struct {
    Name        string                 `json:"name"`
    Preferences map[string]interface{} `json:"preferences"`
}

type UserResponse struct {
    UserID      string                 `json:"user_id"`
    Email       string                 `json:"email"`
    Name        string                 `json:"name"`
    Preferences map[string]interface{} `json:"preferences"`
    CreatedAt   time.Time              `json:"created_at"`
    LastActive  time.Time              `json:"last_active"`
}
```

#### **2.3 API Key Model**
```go
// internal/models/api_key.go
package models

import (
    "time"
)

type APIKey struct {
    KeyID            string                 `db:"key_id" json:"key_id"`
    UserID           string                 `db:"user_id" json:"user_id"`
    APIKey           string                 `db:"api_key" json:"api_key"`
    KeyName          string                 `db:"key_name" json:"key_name"`
    Environment      string                 `db:"environment" json:"environment"`
    Permissions      *APIKeyPermissions     `db:"permissions" json:"permissions"`
    RateLimitPerHour int                    `db:"rate_limit_per_hour" json:"rate_limit_per_hour"`
    RateLimitPerDay  int                    `db:"rate_limit_per_day" json:"rate_limit_per_day"`
    IsActive         bool                   `db:"is_active" json:"is_active"`
    ExpiresAt        *time.Time             `db:"expires_at" json:"expires_at"`
    LastUsedAt       *time.Time             `db:"last_used_at" json:"last_used_at"`
    CreatedAt        time.Time              `db:"created_at" json:"created_at"`
    UpdatedAt        time.Time              `db:"updated_at" json:"updated_at"`
}

type APIKeyPermissions struct {
    Flows            []string `json:"flows"`            // Allowed flows
    ChatSessions     bool     `json:"chat_sessions"`    // Can create chat sessions
    CodeReview       bool     `json:"code_review"`      // Can use code review
    MenuGeneration   bool     `json:"menu_generation"`  // Can generate menus
    HotelManagement  bool     `json:"hotel_management"` // Can manage hotel data
    AdminAccess      bool     `json:"admin_access"`     // Admin privileges
    ReadOnly         bool     `json:"read_only"`        // Read-only access
}

// Request/Response models
type CreateAPIKeyRequest struct {
    UserID      string              `json:"user_id" binding:"required"`
    KeyName     string              `json:"key_name" binding:"required"`
    Environment string              `json:"environment"`
    Permissions *APIKeyPermissions  `json:"permissions"`
}

type UpdateAPIKeyRequest struct {
    KeyName     string              `json:"key_name"`
    Permissions *APIKeyPermissions  `json:"permissions"`
    IsActive    *bool               `json:"is_active"`
    ExpiresAt   *time.Time          `json:"expires_at"`
}

type APIKeyResponse struct {
    KeyID      string    `json:"key_id"`
    APIKey     string    `json:"api_key"`
    KeyName    string    `json:"key_name"`
    UserID     string    `json:"user_id"`
    Environment string   `json:"environment"`
    CreatedAt  time.Time `json:"created_at"`
}
```

#### **2.4 Database Interface**
```go
// internal/database/interface.go
package database

import (
    "context"
    "time"
    "q-maw/internal/models"
)

type AIAgentDatabase interface {
    // User management
    CreateUser(ctx context.Context, user *models.User) error
    GetUserByID(ctx context.Context, userID string) (*models.User, error)
    GetUserByEmail(ctx context.Context, email string) (*models.User, error)
    UpdateUser(ctx context.Context, user *models.User) error
    UpdateUserPreferences(ctx context.Context, userID string, preferences map[string]interface{}) error
    
    // API Key management
    CreateAPIKey(ctx context.Context, key *models.APIKey) error
    GetAPIKeyByID(ctx context.Context, keyID string) (*models.APIKey, error)
    GetAPIKeyByKey(ctx context.Context, apiKey string) (*models.APIKey, error)
    ListAPIKeys(ctx context.Context, userID, environment string) ([]*models.APIKey, error)
    UpdateAPIKey(ctx context.Context, key *models.APIKey) error
    DeleteAPIKey(ctx context.Context, keyID string) error
    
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
    
    // Usage tracking
    LogAPIKeyUsage(ctx context.Context, log *models.APIKeyUsageLog) error
    GetAPIKeyUsageCount(ctx context.Context, apiKey string, since time.Time) (int, error)
    GetAPIKeyUsageStats(ctx context.Context, apiKey string, days int) (*models.APIKeyUsageStats, error)
    
    // Enhanced RAG
    AskQuestionWithContext(ctx context.Context, question, show string, userID, sessionID, chatID string) ([]*ai.Document, error)
}
```

### **Phase 3: Database Implementation (Week 3)**

#### **3.1 Enhanced Database Struct**
```go
// internal/database/database.go - Enhanced version
package database

import (
    "context"
    "database/sql"
    "encoding/json"
    "fmt"
    "strings"
    "time"
    "q-maw/internal/config"
    "q-maw/internal/models"
    "github.com/firebase/genkit/go/ai"
    "github.com/firebase/genkit/go/core/logger"
    "github.com/firebase/genkit/go/genkit"
    "github.com/lib/pq"
    pgv "github.com/pgvector/pgvector-go"
)

type Database struct {
    db        *sql.DB
    genkit    *genkit.Genkit
    embedder  ai.Embedder
    retriever ai.Retriever
    config    *config.DatabaseConfig
}

// Implement AIAgentDatabase interface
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
        if err == sql.ErrNoRows {
            return nil, nil
        }
        return nil, err
    }
    
    if err := json.Unmarshal(preferencesJSON, &user.Preferences); err != nil {
        return nil, err
    }
    
    return &user, nil
}

// ... (implement all other interface methods)
```

#### **3.2 Context Builder**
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

func NewContextBuilder(db *Database) *ContextBuilder {
    return &ContextBuilder{db: db}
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
    return cb.buildEnhancedQuery(originalQuery, user, history, memory), nil
}

func (cb *ContextBuilder) buildEnhancedQuery(question string, user *models.User, history []*models.Message, memory []*models.ContextMemory) string {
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
```

### **Phase 4: Testing (Week 4)**

#### **4.1 Unit Tests**
```go
// internal/database/database_test.go
package database

import (
    "context"
    "testing"
    "time"
    "q-maw/internal/models"
    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/require"
)

func TestDatabase_CreateUser(t *testing.T) {
    // Setup test database
    db := setupTestDB(t)
    defer cleanupTestDB(t, db)
    
    user := &models.User{
        Email:       "test@example.com",
        Name:        "Test User",
        Preferences: map[string]interface{}{"language": "en"},
    }
    
    err := db.CreateUser(context.Background(), user)
    require.NoError(t, err)
    assert.NotEmpty(t, user.UserID)
    assert.NotZero(t, user.CreatedAt)
}

func TestDatabase_GetUserByID(t *testing.T) {
    // Setup test database
    db := setupTestDB(t)
    defer cleanupTestDB(t, db)
    
    // Create test user
    user := createTestUser(t, db)
    
    // Get user by ID
    retrieved, err := db.GetUserByID(context.Background(), user.UserID)
    require.NoError(t, err)
    assert.Equal(t, user.UserID, retrieved.UserID)
    assert.Equal(t, user.Email, retrieved.Email)
}

// ... (more test functions)
```

#### **4.2 Integration Tests**
```go
// tests/integration/database_test.go
package integration

import (
    "context"
    "testing"
    "q-maw/internal/database"
    "q-maw/internal/models"
    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/require"
)

func TestDatabase_CompleteFlow(t *testing.T) {
    // Setup test database
    db := setupIntegrationTestDB(t)
    defer cleanupIntegrationTestDB(t, db)
    
    // 1. Create user
    user := &models.User{
        Email:       "test@example.com",
        Name:        "Test User",
        Preferences: map[string]interface{}{"language": "en"},
    }
    err := db.CreateUser(context.Background(), user)
    require.NoError(t, err)
    
    // 2. Create API key
    apiKey := &models.APIKey{
        UserID:      user.UserID,
        APIKey:      "qmw_dev_test_abc123",
        KeyName:     "Test Key",
        Environment: "dev",
        Permissions: &models.APIKeyPermissions{
            ChatSessions: true,
        },
    }
    err = db.CreateAPIKey(context.Background(), apiKey)
    require.NoError(t, err)
    
    // 3. Create session
    session := &models.Session{
        UserID:      user.UserID,
        SessionType: "chat",
        Status:      "active",
    }
    err = db.CreateSession(context.Background(), session)
    require.NoError(t, err)
    
    // 4. Create chat
    chat := &models.Chat{
        SessionID: session.SessionID,
        UserID:    user.UserID,
        Title:     "Test Chat",
        ChatType:  "general",
    }
    err = db.CreateChat(context.Background(), chat)
    require.NoError(t, err)
    
    // 5. Send message
    message := &models.Message{
        ChatID:   chat.ChatID,
        Role:     "user",
        Content:  "Hello!",
    }
    err = db.SaveMessage(context.Background(), message)
    require.NoError(t, err)
    
    // 6. Test enhanced query
    documents, err := db.AskQuestionWithContext(
        context.Background(),
        "What vegetarian options do you have?",
        "test_show",
        user.UserID,
        session.SessionID,
        chat.ChatID,
    )
    require.NoError(t, err)
    assert.NotNil(t, documents)
}
```

### **Phase 5: Performance Optimization (Week 5)**

#### **5.1 Connection Pooling**
```go
// internal/database/pool.go
package database

import (
    "database/sql"
    "time"
    _ "github.com/lib/pq"
)

func NewConnectionPool(connectionString string) (*sql.DB, error) {
    db, err := sql.Open("postgres", connectionString)
    if err != nil {
        return nil, err
    }
    
    // Configure connection pool
    db.SetMaxOpenConns(25)
    db.SetMaxIdleConns(5)
    db.SetConnMaxLifetime(5 * time.Minute)
    db.SetConnMaxIdleTime(1 * time.Minute)
    
    return db, nil
}
```

#### **5.2 Query Optimization**
```go
// internal/database/optimized_queries.go
package database

// Use prepared statements for frequently used queries
var (
    getUserByIDStmt    *sql.Stmt
    getAPIKeyByKeyStmt *sql.Stmt
    saveMessageStmt    *sql.Stmt
)

func (d *Database) prepareStatements() error {
    var err error
    
    getUserByIDStmt, err = d.db.Prepare(`
        SELECT user_id, email, name, preferences, created_at, updated_at, last_active
        FROM users
        WHERE user_id = $1
    `)
    if err != nil {
        return err
    }
    
    getAPIKeyByKeyStmt, err = d.db.Prepare(`
        SELECT key_id, user_id, api_key, key_name, environment, permissions,
               rate_limit_per_hour, rate_limit_per_day, is_active, expires_at,
               last_used_at, created_at, updated_at
        FROM api_keys
        WHERE api_key = $1 AND is_active = true
    `)
    if err != nil {
        return err
    }
    
    saveMessageStmt, err = d.db.Prepare(`
        INSERT INTO messages (chat_id, role, content, metadata, tokens_used)
        VALUES ($1, $2, $3, $4, $5)
        RETURNING message_id, created_at
    `)
    if err != nil {
        return err
    }
    
    return nil
}
```

## 🚀 **Deployment Checklist**

### **1. Database Setup**
- [ ] PostgreSQL server running
- [ ] pgvector extension installed
- [ ] Database created
- [ ] User with appropriate permissions
- [ ] Connection string configured

### **2. Migration Execution**
- [ ] Run migration 001: Core tables
- [ ] Run migration 002: Indexes
- [ ] Verify all tables created
- [ ] Verify all indexes created
- [ ] Test database connectivity

### **3. Application Configuration**
- [ ] Database connection string set
- [ ] Connection pool configured
- [ ] Prepared statements initialized
- [ ] Migration system working
- [ ] Error handling implemented

### **4. Testing**
- [ ] Unit tests passing
- [ ] Integration tests passing
- [ ] Performance tests passing
- [ ] Load tests passing
- [ ] Security tests passing

### **5. Monitoring**
- [ ] Database metrics configured
- [ ] Query performance monitoring
- [ ] Connection pool monitoring
- [ ] Error rate monitoring
- [ ] Usage analytics tracking

## 📊 **Performance Metrics**

### **Target Performance**
- **Query Response Time**: < 100ms for simple queries
- **Complex Queries**: < 500ms for context building
- **Connection Pool**: 25 max connections, 5 idle
- **Memory Usage**: < 100MB for database operations
- **Throughput**: 1000+ requests per second

### **Monitoring Queries**
```sql
-- Check connection pool usage
SELECT count(*) as active_connections 
FROM pg_stat_activity 
WHERE state = 'active';

-- Check slow queries
SELECT query, mean_time, calls 
FROM pg_stat_statements 
ORDER BY mean_time DESC 
LIMIT 10;

-- Check index usage
SELECT schemaname, tablename, indexname, idx_scan, idx_tup_read, idx_tup_fetch
FROM pg_stat_user_indexes
ORDER BY idx_scan DESC;
```

This implementation plan provides a comprehensive roadmap for building the enhanced database layer that supports Q-MAW's AI Agent Pattern with API Key authentication! 🚀
