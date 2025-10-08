package database

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"q-maw/internal/models"

	"github.com/firebase/genkit/go/core/logger"
)

// AIAgentDatabase interface defines methods for AI agent functionality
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

	// API Key management
	CreateAPIKey(ctx context.Context, key *models.APIKey) error
	GetAPIKeyByID(ctx context.Context, keyID string) (*models.APIKey, error)
	GetAPIKeyByKey(ctx context.Context, apiKey string) (*models.APIKey, error)
	ListAPIKeys(ctx context.Context, userID, environment string) ([]*models.APIKey, error)
	UpdateAPIKey(ctx context.Context, key *models.APIKey) error
	DeleteAPIKey(ctx context.Context, keyID string) error

	// Usage tracking
	LogAPIKeyUsage(ctx context.Context, log *models.APIKeyUsageLog) error
	GetAPIKeyUsageCount(ctx context.Context, apiKey string, since time.Time) (int, error)
	GetAPIKeyUsageStats(ctx context.Context, apiKey string, days int) (*models.APIKeyUsageStats, error)
}

// User management methods
func (d *Database) CreateUser(ctx context.Context, user *models.User) error {
	query := `
		INSERT INTO users (user_id, email, name, preferences)
		VALUES ($1, $2, $3, $4)
		RETURNING created_at, updated_at
	`

	preferencesJSON, err := json.Marshal(user.Preferences)
	if err != nil {
		return fmt.Errorf("failed to marshal preferences: %w", err)
	}

	return d.db.QueryRowContext(ctx, query,
		user.UserID, user.Email, user.Name, preferencesJSON,
	).Scan(&user.CreatedAt, &user.UpdatedAt)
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

	// Unmarshal preferences
	if err := json.Unmarshal(preferencesJSON, &user.Preferences); err != nil {
		return nil, fmt.Errorf("failed to unmarshal preferences: %w", err)
	}

	return &user, nil
}

func (d *Database) GetUserByEmail(ctx context.Context, email string) (*models.User, error) {
	query := `
		SELECT user_id, email, name, preferences, created_at, updated_at, last_active
		FROM users
		WHERE email = $1
	`

	var user models.User
	var preferencesJSON []byte

	err := d.db.QueryRowContext(ctx, query, email).Scan(
		&user.UserID, &user.Email, &user.Name, &preferencesJSON,
		&user.CreatedAt, &user.UpdatedAt, &user.LastActive,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	// Unmarshal preferences
	if err := json.Unmarshal(preferencesJSON, &user.Preferences); err != nil {
		return nil, fmt.Errorf("failed to unmarshal preferences: %w", err)
	}

	return &user, nil
}

func (d *Database) UpdateUser(ctx context.Context, user *models.User) error {
	query := `
		UPDATE users
		SET name = $2, preferences = $3, updated_at = NOW(), last_active = NOW()
		WHERE user_id = $1
		RETURNING updated_at
	`

	preferencesJSON, err := json.Marshal(user.Preferences)
	if err != nil {
		return fmt.Errorf("failed to marshal preferences: %w", err)
	}

	return d.db.QueryRowContext(ctx, query,
		user.UserID, user.Name, preferencesJSON,
	).Scan(&user.UpdatedAt)
}

func (d *Database) UpdateUserPreferences(ctx context.Context, userID string, preferences map[string]interface{}) error {
	query := `
		UPDATE users
		SET preferences = $2, updated_at = NOW()
		WHERE user_id = $1
	`

	preferencesJSON, err := json.Marshal(preferences)
	if err != nil {
		return fmt.Errorf("failed to marshal preferences: %w", err)
	}

	_, err = d.db.ExecContext(ctx, query, userID, preferencesJSON)
	return err
}

// Session management methods
func (d *Database) CreateSession(ctx context.Context, session *models.Session) error {
	query := `
		INSERT INTO sessions (session_id, user_id, session_type, status, metadata, expires_at)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING created_at, last_activity
	`

	metadataJSON, err := json.Marshal(session.Metadata)
	if err != nil {
		return fmt.Errorf("failed to marshal metadata: %w", err)
	}

	return d.db.QueryRowContext(ctx, query,
		session.SessionID, session.UserID, session.SessionType, session.Status,
		metadataJSON, session.ExpiresAt,
	).Scan(&session.CreatedAt, &session.LastActivity)
}

func (d *Database) GetSessionByID(ctx context.Context, sessionID string) (*models.Session, error) {
	query := `
		SELECT session_id, user_id, session_type, status, metadata, created_at, last_activity, expires_at
		FROM sessions
		WHERE session_id = $1
	`

	var session models.Session
	var metadataJSON []byte

	err := d.db.QueryRowContext(ctx, query, sessionID).Scan(
		&session.SessionID, &session.UserID, &session.SessionType, &session.Status,
		&metadataJSON, &session.CreatedAt, &session.LastActivity, &session.ExpiresAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	// Unmarshal metadata
	if err := json.Unmarshal(metadataJSON, &session.Metadata); err != nil {
		return nil, fmt.Errorf("failed to unmarshal metadata: %w", err)
	}

	return &session, nil
}

func (d *Database) GetActiveSessions(ctx context.Context, userID string) ([]*models.Session, error) {
	query := `
		SELECT session_id, user_id, session_type, status, metadata, created_at, last_activity, expires_at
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

		// Unmarshal metadata
		if err := json.Unmarshal(metadataJSON, &session.Metadata); err != nil {
			return nil, fmt.Errorf("failed to unmarshal metadata: %w", err)
		}

		sessions = append(sessions, &session)
	}

	return sessions, rows.Err()
}

func (d *Database) UpdateSession(ctx context.Context, session *models.Session) error {
	query := `
		UPDATE sessions
		SET status = $2, metadata = $3, last_activity = $4, expires_at = $5
		WHERE session_id = $1
		RETURNING updated_at
	`

	metadataJSON, err := json.Marshal(session.Metadata)
	if err != nil {
		return fmt.Errorf("failed to marshal metadata: %w", err)
	}

	return d.db.QueryRowContext(ctx, query,
		session.SessionID, session.Status, metadataJSON,
		session.LastActivity, session.ExpiresAt,
	).Scan(&session.UpdatedAt)
}

func (d *Database) EndSession(ctx context.Context, sessionID string) error {
	query := `
		UPDATE sessions
		SET status = 'closed', last_activity = NOW()
		WHERE session_id = $1
	`

	_, err := d.db.ExecContext(ctx, query, sessionID)
	return err
}

func (d *Database) CleanupExpiredSessions(ctx context.Context) error {
	query := `
		UPDATE sessions
		SET status = 'expired'
		WHERE status = 'active' AND expires_at < NOW()
	`

	_, err := d.db.ExecContext(ctx, query)
	return err
}

// Chat management methods
func (d *Database) CreateChat(ctx context.Context, chat *models.Chat) error {
	query := `
		INSERT INTO chats (chat_id, session_id, user_id, title, chat_type, context)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING created_at, updated_at
	`

	contextJSON, err := json.Marshal(chat.Context)
	if err != nil {
		return fmt.Errorf("failed to marshal context: %w", err)
	}

	return d.db.QueryRowContext(ctx, query,
		chat.ChatID, chat.SessionID, chat.UserID, chat.Title,
		chat.ChatType, contextJSON,
	).Scan(&chat.CreatedAt, &chat.UpdatedAt)
}

func (d *Database) GetChatByID(ctx context.Context, chatID string) (*models.Chat, error) {
	query := `
		SELECT chat_id, session_id, user_id, title, chat_type, context, created_at, updated_at
		FROM chats
		WHERE chat_id = $1
	`

	var chat models.Chat
	var contextJSON []byte

	err := d.db.QueryRowContext(ctx, query, chatID).Scan(
		&chat.ChatID, &chat.SessionID, &chat.UserID, &chat.Title,
		&chat.ChatType, &contextJSON, &chat.CreatedAt, &chat.UpdatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	// Unmarshal context
	if err := json.Unmarshal(contextJSON, &chat.Context); err != nil {
		return nil, fmt.Errorf("failed to unmarshal context: %w", err)
	}

	return &chat, nil
}

func (d *Database) GetChatsBySession(ctx context.Context, sessionID string) ([]*models.Chat, error) {
	query := `
		SELECT chat_id, session_id, user_id, title, chat_type, context, created_at, updated_at
		FROM chats
		WHERE session_id = $1
		ORDER BY created_at DESC
	`

	rows, err := d.db.QueryContext(ctx, query, sessionID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var chats []*models.Chat
	for rows.Next() {
		var chat models.Chat
		var contextJSON []byte

		err := rows.Scan(
			&chat.ChatID, &chat.SessionID, &chat.UserID, &chat.Title,
			&chat.ChatType, &contextJSON, &chat.CreatedAt, &chat.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}

		// Unmarshal context
		if err := json.Unmarshal(contextJSON, &chat.Context); err != nil {
			return nil, fmt.Errorf("failed to unmarshal context: %w", err)
		}

		chats = append(chats, &chat)
	}

	return chats, rows.Err()
}

func (d *Database) UpdateChat(ctx context.Context, chat *models.Chat) error {
	query := `
		UPDATE chats
		SET title = $2, chat_type = $3, context = $4
		WHERE chat_id = $1
		RETURNING updated_at
	`

	contextJSON, err := json.Marshal(chat.Context)
	if err != nil {
		return fmt.Errorf("failed to marshal context: %w", err)
	}

	return d.db.QueryRowContext(ctx, query,
		chat.ChatID, chat.Title, chat.ChatType, contextJSON,
	).Scan(&chat.UpdatedAt)
}

// Message management methods
func (d *Database) SaveMessage(ctx context.Context, message *models.Message) error {
	query := `
		INSERT INTO messages (message_id, chat_id, role, content, metadata, tokens_used)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING created_at
	`

	metadataJSON, err := json.Marshal(message.Metadata)
	if err != nil {
		return fmt.Errorf("failed to marshal metadata: %w", err)
	}

	return d.db.QueryRowContext(ctx, query,
		message.MessageID, message.ChatID, message.Role, message.Content,
		metadataJSON, message.TokensUsed,
	).Scan(&message.CreatedAt)
}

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

		// Unmarshal metadata
		if err := json.Unmarshal(metadataJSON, &message.Metadata); err != nil {
			return nil, fmt.Errorf("failed to unmarshal metadata: %w", err)
		}

		messages = append(messages, &message)
	}

	return messages, rows.Err()
}

func (d *Database) GetRecentMessages(ctx context.Context, chatID string, limit int) ([]*models.Message, error) {
	return d.GetChatHistory(ctx, chatID, limit)
}

// Context memory methods
func (d *Database) SaveContextMemory(ctx context.Context, memory *models.ContextMemory) error {
	query := `
		INSERT INTO context_memory (memory_id, user_id, session_id, memory_type, key, value, importance_score)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING created_at, updated_at
	`

	valueJSON, err := json.Marshal(memory.Value)
	if err != nil {
		return fmt.Errorf("failed to marshal value: %w", err)
	}

	return d.db.QueryRowContext(ctx, query,
		memory.MemoryID, memory.UserID, memory.SessionID, memory.MemoryType,
		memory.Key, valueJSON, memory.ImportanceScore,
	).Scan(&memory.CreatedAt, &memory.UpdatedAt)
}

func (d *Database) GetContextMemory(ctx context.Context, userID, sessionID string) ([]*models.ContextMemory, error) {
	query := `
		SELECT memory_id, user_id, session_id, memory_type, key, value, importance_score, created_at, updated_at
		FROM context_memory
		WHERE user_id = $1 AND (session_id = $2 OR session_id IS NULL)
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

		// Unmarshal value
		if err := json.Unmarshal(valueJSON, &memory.Value); err != nil {
			return nil, fmt.Errorf("failed to unmarshal value: %w", err)
		}

		memories = append(memories, &memory)
	}

	return memories, rows.Err()
}

func (d *Database) UpdateContextMemory(ctx context.Context, memory *models.ContextMemory) error {
	query := `
		UPDATE context_memory
		SET value = $2, importance_score = $3
		WHERE memory_id = $1
		RETURNING updated_at
	`

	valueJSON, err := json.Marshal(memory.Value)
	if err != nil {
		return fmt.Errorf("failed to marshal value: %w", err)
	}

	return d.db.QueryRowContext(ctx, query,
		memory.MemoryID, valueJSON, memory.ImportanceScore,
	).Scan(&memory.UpdatedAt)
}

func (d *Database) CleanupOldMemory(ctx context.Context, retentionDays int) error {
	query := `
		DELETE FROM context_memory
		WHERE created_at < NOW() - INTERVAL '%d days'
	`

	_, err := d.db.ExecContext(ctx, fmt.Sprintf(query, retentionDays))
	return err
}

// API Key management methods
func (d *Database) CreateAPIKey(ctx context.Context, key *models.APIKey) error {
	query := `
		INSERT INTO api_keys (key_id, user_id, api_key, key_name, environment, permissions, 
		                     rate_limit_per_hour, rate_limit_per_day, is_active, expires_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		RETURNING created_at, updated_at
	`

	permissionsJSON, err := json.Marshal(key.Permissions)
	if err != nil {
		return fmt.Errorf("failed to marshal permissions: %w", err)
	}

	return d.db.QueryRowContext(ctx, query,
		key.KeyID, key.UserID, key.APIKey, key.KeyName, key.Environment, permissionsJSON,
		key.RateLimitPerHour, key.RateLimitPerDay, key.IsActive, key.ExpiresAt,
	).Scan(&key.CreatedAt, &key.UpdatedAt)
}

func (d *Database) GetAPIKeyByID(ctx context.Context, keyID string) (*models.APIKey, error) {
	query := `
		SELECT key_id, user_id, api_key, key_name, environment, permissions,
		       rate_limit_per_hour, rate_limit_per_day, is_active, expires_at,
		       last_used_at, created_at, updated_at
		FROM api_keys
		WHERE key_id = $1
	`

	var key models.APIKey
	var permissionsJSON []byte

	err := d.db.QueryRowContext(ctx, query, keyID).Scan(
		&key.KeyID, &key.UserID, &key.APIKey, &key.KeyName, &key.Environment,
		&permissionsJSON, &key.RateLimitPerHour, &key.RateLimitPerDay,
		&key.IsActive, &key.ExpiresAt, &key.LastUsedAt, &key.CreatedAt, &key.UpdatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	// Unmarshal permissions
	if err := json.Unmarshal(permissionsJSON, &key.Permissions); err != nil {
		return nil, fmt.Errorf("failed to unmarshal permissions: %w", err)
	}

	return &key, nil
}

func (d *Database) GetAPIKeyByKey(ctx context.Context, apiKey string) (*models.APIKey, error) {
	query := `
		SELECT key_id, user_id, api_key, key_name, environment, permissions,
		       rate_limit_per_hour, rate_limit_per_day, is_active, expires_at,
		       last_used_at, created_at, updated_at
		FROM api_keys
		WHERE api_key = $1
	`

	var key models.APIKey
	var permissionsJSON []byte

	err := d.db.QueryRowContext(ctx, query, apiKey).Scan(
		&key.KeyID, &key.UserID, &key.APIKey, &key.KeyName, &key.Environment,
		&permissionsJSON, &key.RateLimitPerHour, &key.RateLimitPerDay,
		&key.IsActive, &key.ExpiresAt, &key.LastUsedAt, &key.CreatedAt, &key.UpdatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	// Unmarshal permissions
	if err := json.Unmarshal(permissionsJSON, &key.Permissions); err != nil {
		return nil, fmt.Errorf("failed to unmarshal permissions: %w", err)
	}

	return &key, nil
}

func (d *Database) ListAPIKeys(ctx context.Context, userID, environment string) ([]*models.APIKey, error) {
	query := `
		SELECT key_id, user_id, api_key, key_name, environment, permissions,
		       rate_limit_per_hour, rate_limit_per_day, is_active, expires_at,
		       last_used_at, created_at, updated_at
		FROM api_keys
		WHERE ($1 = '' OR user_id = $1) AND ($2 = '' OR environment = $2)
		ORDER BY created_at DESC
	`

	rows, err := d.db.QueryContext(ctx, query, userID, environment)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var keys []*models.APIKey
	for rows.Next() {
		var key models.APIKey
		var permissionsJSON []byte

		err := rows.Scan(
			&key.KeyID, &key.UserID, &key.APIKey, &key.KeyName, &key.Environment,
			&permissionsJSON, &key.RateLimitPerHour, &key.RateLimitPerDay,
			&key.IsActive, &key.ExpiresAt, &key.LastUsedAt, &key.CreatedAt, &key.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}

		// Unmarshal permissions
		if err := json.Unmarshal(permissionsJSON, &key.Permissions); err != nil {
			return nil, fmt.Errorf("failed to unmarshal permissions: %w", err)
		}

		keys = append(keys, &key)
	}

	return keys, rows.Err()
}

func (d *Database) UpdateAPIKey(ctx context.Context, key *models.APIKey) error {
	query := `
		UPDATE api_keys
		SET key_name = $2, permissions = $3, rate_limit_per_hour = $4, 
		    rate_limit_per_day = $5, is_active = $6, expires_at = $7, last_used_at = $8
		WHERE key_id = $1
		RETURNING updated_at
	`

	permissionsJSON, err := json.Marshal(key.Permissions)
	if err != nil {
		return fmt.Errorf("failed to marshal permissions: %w", err)
	}

	return d.db.QueryRowContext(ctx, query,
		key.KeyID, key.KeyName, permissionsJSON, key.RateLimitPerHour,
		key.RateLimitPerDay, key.IsActive, key.ExpiresAt, key.LastUsedAt,
	).Scan(&key.UpdatedAt)
}

func (d *Database) DeleteAPIKey(ctx context.Context, keyID string) error {
	query := `DELETE FROM api_keys WHERE key_id = $1`
	_, err := d.db.ExecContext(ctx, query, keyID)
	return err
}

// Usage tracking methods
func (d *Database) LogAPIKeyUsage(ctx context.Context, log *models.APIKeyUsageLog) error {
	query := `
		INSERT INTO api_key_usage_logs (log_id, api_key, user_id, endpoint, method, status_code,
		                               response_time_ms, ip_address, user_agent)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		RETURNING created_at
	`

	return d.db.QueryRowContext(ctx, query,
		log.LogID, log.APIKey, log.UserID, log.Endpoint, log.Method, log.StatusCode,
		log.ResponseTime, log.IPAddress, log.UserAgent,
	).Scan(&log.CreatedAt)
}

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

func (d *Database) GetAPIKeyUsageStats(ctx context.Context, apiKey string, days int) (*models.APIKeyUsageStats, error) {
	query := `
		SELECT 
			api_key,
			user_id,
			COUNT(*) as total_requests,
			COUNT(CASE WHEN created_at >= NOW() - INTERVAL '1 hour' THEN 1 END) as hourly_requests,
			COUNT(CASE WHEN created_at >= NOW() - INTERVAL '1 day' THEN 1 END) as daily_requests,
			MAX(created_at) as last_used
		FROM api_key_usage_logs
		WHERE api_key = $1 AND created_at >= NOW() - INTERVAL '%d days'
		GROUP BY api_key, user_id
	`

	var stats models.APIKeyUsageStats
	err := d.db.QueryRowContext(ctx, fmt.Sprintf(query, days), apiKey).Scan(
		&stats.APIKey, &stats.UserID, &stats.TotalRequests,
		&stats.HourlyRequests, &stats.DailyRequests, &stats.LastUsed,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return &models.APIKeyUsageStats{
				APIKey:         apiKey,
				TotalRequests:  0,
				HourlyRequests: 0,
				DailyRequests:  0,
			}, nil
		}
		return nil, err
	}

	// Get top endpoints
	endpointQuery := `
		SELECT endpoint, COUNT(*) as request_count, AVG(response_time_ms) as avg_response_time
		FROM api_key_usage_logs
		WHERE api_key = $1 AND created_at >= NOW() - INTERVAL '%d days'
		GROUP BY endpoint
		ORDER BY request_count DESC
		LIMIT 10
	`

	rows, err := d.db.QueryContext(ctx, fmt.Sprintf(endpointQuery, days), apiKey)
	if err != nil {
		logger.FromContext(ctx).Warn("Failed to get endpoint stats", "error", err)
		return &stats, nil
	}
	defer rows.Close()

	for rows.Next() {
		var endpointStats models.EndpointStats
		var avgResponseTime float64

		err := rows.Scan(&endpointStats.Endpoint, &endpointStats.RequestCount, &avgResponseTime)
		if err != nil {
			continue
		}

		endpointStats.AvgResponseTime = int(avgResponseTime)
		stats.TopEndpoints = append(stats.TopEndpoints, endpointStats)
	}

	return &stats, nil
}
