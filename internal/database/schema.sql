-- Q-MAW Complete Database Schema
-- This file consolidates all database schemas into a single, comprehensive schema
-- Includes: AI Agent Pattern, Embedding System, Menu Management, and Chat System

-- ============================================================================
-- EXTENSIONS AND SETUP
-- ============================================================================

-- Check if we're in a PostgreSQL environment and enable extensions
DO $$
BEGIN
    -- Enable vector extension with error handling
    BEGIN
        CREATE EXTENSION IF NOT EXISTS vector;
        RAISE NOTICE 'Vector extension enabled successfully';
    EXCEPTION
        WHEN OTHERS THEN
            RAISE WARNING 'Could not enable vector extension: %. Please install pgvector first.', SQLERRM;
            RAISE EXCEPTION 'Vector extension is required. Please install pgvector extension.';
    END;

    -- Enable UUID extension with fallback
    BEGIN
        CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
        RAISE NOTICE 'UUID extension enabled successfully';
    EXCEPTION
        WHEN OTHERS THEN
            RAISE WARNING 'Could not enable uuid-ossp extension: %. Using gen_random_uuid() instead.', SQLERRM;
    END;
END $$;

-- ============================================================================
-- AI AGENT PATTERN TABLES
-- ============================================================================

-- Users table for user management
CREATE TABLE IF NOT EXISTS users (
    user_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    email TEXT UNIQUE NOT NULL,
    name TEXT,
    preferences JSONB DEFAULT '{}',
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW(),
    last_active TIMESTAMP DEFAULT NOW()
);

-- Sessions table for session management
CREATE TABLE IF NOT EXISTS sessions (
    session_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID REFERENCES users(user_id) ON DELETE CASCADE,
    session_type TEXT DEFAULT 'chat',
    status TEXT DEFAULT 'active',
    metadata JSONB DEFAULT '{}',
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW(),
    last_activity TIMESTAMP DEFAULT NOW(),
    expires_at TIMESTAMP DEFAULT (NOW() + INTERVAL '24 hours')
);

-- Chats table for conversation management
CREATE TABLE IF NOT EXISTS chats (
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
CREATE TABLE IF NOT EXISTS messages (
    message_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    chat_id UUID REFERENCES chats(chat_id) ON DELETE CASCADE,
    role TEXT NOT NULL,
    content TEXT NOT NULL,
    metadata JSONB DEFAULT '{}',
    tokens_used INTEGER DEFAULT 0,
    created_at TIMESTAMP DEFAULT NOW()
);

-- Context memory table for AI memory
CREATE TABLE IF NOT EXISTS context_memory (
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

-- API Keys table for authentication
CREATE TABLE IF NOT EXISTS api_keys (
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

-- API Key Usage Logs table for analytics
CREATE TABLE IF NOT EXISTS api_key_usage_logs (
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

-- ============================================================================
-- EMBEDDING SYSTEM TABLES
-- ============================================================================

-- Embedding models table to track different models
CREATE TABLE IF NOT EXISTS embedding_models (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(100) NOT NULL UNIQUE,
    provider VARCHAR(50) NOT NULL,
    model_name VARCHAR(100) NOT NULL,
    dimensions INTEGER NOT NULL,
    description TEXT,
    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Hotel information vectors
CREATE TABLE IF NOT EXISTS hotel_embeddings (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    hotel_id VARCHAR(100) NOT NULL,
    content_type VARCHAR(50) NOT NULL, -- 'description', 'amenities', 'location', 'reviews'
    content TEXT NOT NULL,
    embedding_768 vector(768),
    embedding_1536 vector(1536),
    embedding_3072 vector(3072),
    metadata JSONB,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Menu item vectors
CREATE TABLE IF NOT EXISTS menu_embeddings (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    menu_item_id VARCHAR(100) NOT NULL,
    content_type VARCHAR(50) NOT NULL, -- 'description', 'ingredients', 'allergens', 'nutrition'
    content TEXT NOT NULL,
    embedding_768 vector(768),
    embedding_1536 vector(1536),
    embedding_3072 vector(3072),
    metadata JSONB,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Guest preference vectors
CREATE TABLE IF NOT EXISTS guest_preference_embeddings (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    guest_id VARCHAR(100) NOT NULL,
    preference_type VARCHAR(50) NOT NULL, -- 'dietary', 'room', 'service', 'activity'
    preference_value TEXT NOT NULL,
    importance_score FLOAT DEFAULT 1.0,
    embedding_768 vector(768),
    embedding_1536 vector(1536),
    embedding_3072 vector(3072),
    metadata JSONB,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Destination and attraction vectors
CREATE TABLE IF NOT EXISTS destination_embeddings (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    destination_id VARCHAR(100) NOT NULL,
    content_type VARCHAR(50) NOT NULL, -- 'description', 'attractions', 'reviews', 'location'
    content TEXT NOT NULL,
    embedding_768 vector(768),
    embedding_1536 vector(1536),
    embedding_3072 vector(3072),
    metadata JSONB,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Service and facility vectors
CREATE TABLE IF NOT EXISTS service_embeddings (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    service_id VARCHAR(100) NOT NULL,
    content_type VARCHAR(50) NOT NULL, -- 'description', 'features', 'pricing', 'availability'
    content TEXT NOT NULL,
    embedding_768 vector(768),
    embedding_1536 vector(1536),
    embedding_3072 vector(3072),
    metadata JSONB,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- ============================================================================
-- MENU MANAGEMENT TABLES
-- ============================================================================

-- Menu items table for storing menu data
CREATE TABLE IF NOT EXISTS menu_items (
    id SERIAL PRIMARY KEY,
    title TEXT NOT NULL,
    description TEXT,
    price DECIMAL(10,2),
    category TEXT,
    available BOOLEAN DEFAULT true,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- ============================================================================
-- LEGACY CHAT SYSTEM (for backward compatibility)
-- ============================================================================

-- Legacy chat sessions table (for backward compatibility)
CREATE TABLE IF NOT EXISTS chat_sessions (
    id SERIAL PRIMARY KEY,
    session_id TEXT UNIQUE NOT NULL,
    user_id TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Legacy chat messages table (for backward compatibility)
CREATE TABLE IF NOT EXISTS chat_messages (
    id SERIAL PRIMARY KEY,
    session_id TEXT NOT NULL,
    role TEXT NOT NULL CHECK (role IN ('user', 'assistant', 'system')),
    content TEXT NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (session_id) REFERENCES chat_sessions(session_id) ON DELETE CASCADE
);

-- Legacy embeddings table (for backward compatibility)
CREATE TABLE IF NOT EXISTS embeddings (
    show_id TEXT NOT NULL,
    season_number INTEGER NOT NULL,
    episode_id INTEGER NOT NULL,
    chunk TEXT,
    embedding vector(768),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (show_id, season_number, episode_id)
);

-- ============================================================================
-- INDEXES FOR PERFORMANCE
-- ============================================================================

-- AI Agent Pattern indexes
CREATE INDEX IF NOT EXISTS idx_sessions_user_id ON sessions(user_id);
CREATE INDEX IF NOT EXISTS idx_sessions_status ON sessions(status);
CREATE INDEX IF NOT EXISTS idx_sessions_type ON sessions(session_type);
CREATE INDEX IF NOT EXISTS idx_chats_session_id ON chats(session_id);
CREATE INDEX IF NOT EXISTS idx_chats_user_id ON chats(user_id);
CREATE INDEX IF NOT EXISTS idx_messages_chat_id ON messages(chat_id);
CREATE INDEX IF NOT EXISTS idx_messages_created_at ON messages(created_at);
CREATE INDEX IF NOT EXISTS idx_context_memory_user_id ON context_memory(user_id);
CREATE INDEX IF NOT EXISTS idx_context_memory_session_id ON context_memory(session_id);
CREATE INDEX IF NOT EXISTS idx_context_memory_type ON context_memory(memory_type);
CREATE INDEX IF NOT EXISTS idx_api_keys_key ON api_keys(api_key);
CREATE INDEX IF NOT EXISTS idx_api_keys_user_id ON api_keys(user_id);
CREATE INDEX IF NOT EXISTS idx_api_keys_active ON api_keys(is_active);
CREATE INDEX IF NOT EXISTS idx_api_keys_environment ON api_keys(environment);
CREATE INDEX IF NOT EXISTS idx_usage_logs_api_key ON api_key_usage_logs(api_key);
CREATE INDEX IF NOT EXISTS idx_usage_logs_user_id ON api_key_usage_logs(user_id);
CREATE INDEX IF NOT EXISTS idx_usage_logs_created_at ON api_key_usage_logs(created_at);
CREATE INDEX IF NOT EXISTS idx_usage_logs_endpoint ON api_key_usage_logs(endpoint);

-- Embedding system indexes
CREATE INDEX IF NOT EXISTS idx_hotel_embeddings_hotel_id ON hotel_embeddings(hotel_id);
CREATE INDEX IF NOT EXISTS idx_hotel_embeddings_content_type ON hotel_embeddings(content_type);
CREATE INDEX IF NOT EXISTS idx_menu_embeddings_menu_item_id ON menu_embeddings(menu_item_id);
CREATE INDEX IF NOT EXISTS idx_menu_embeddings_content_type ON menu_embeddings(content_type);
CREATE INDEX IF NOT EXISTS idx_guest_preference_embeddings_guest_id ON guest_preference_embeddings(guest_id);
CREATE INDEX IF NOT EXISTS idx_guest_preference_embeddings_preference_type ON guest_preference_embeddings(preference_type);
CREATE INDEX IF NOT EXISTS idx_destination_embeddings_destination_id ON destination_embeddings(destination_id);
CREATE INDEX IF NOT EXISTS idx_destination_embeddings_content_type ON destination_embeddings(content_type);
CREATE INDEX IF NOT EXISTS idx_service_embeddings_service_id ON service_embeddings(service_id);
CREATE INDEX IF NOT EXISTS idx_service_embeddings_content_type ON service_embeddings(content_type);

-- Vector similarity search indexes (with error handling)
DO $$
BEGIN
    -- Hotel embeddings vector indexes
    BEGIN
        CREATE INDEX IF NOT EXISTS idx_hotel_embeddings_768 ON hotel_embeddings USING ivfflat (embedding_768 vector_cosine_ops) WITH (lists = 100);
        CREATE INDEX IF NOT EXISTS idx_hotel_embeddings_1536 ON hotel_embeddings USING ivfflat (embedding_1536 vector_cosine_ops) WITH (lists = 100);
        CREATE INDEX IF NOT EXISTS idx_hotel_embeddings_3072 ON hotel_embeddings USING ivfflat (embedding_3072 vector_cosine_ops) WITH (lists = 100);
        RAISE NOTICE 'Hotel embeddings vector indexes created successfully';
    EXCEPTION
        WHEN OTHERS THEN
            RAISE WARNING 'Could not create hotel embeddings vector indexes: %', SQLERRM;
    END;

    -- Menu embeddings vector indexes
    BEGIN
        CREATE INDEX IF NOT EXISTS idx_menu_embeddings_768 ON menu_embeddings USING ivfflat (embedding_768 vector_cosine_ops) WITH (lists = 100);
        CREATE INDEX IF NOT EXISTS idx_menu_embeddings_1536 ON menu_embeddings USING ivfflat (embedding_1536 vector_cosine_ops) WITH (lists = 100);
        CREATE INDEX IF NOT EXISTS idx_menu_embeddings_3072 ON menu_embeddings USING ivfflat (embedding_3072 vector_cosine_ops) WITH (lists = 100);
        RAISE NOTICE 'Menu embeddings vector indexes created successfully';
    EXCEPTION
        WHEN OTHERS THEN
            RAISE WARNING 'Could not create menu embeddings vector indexes: %', SQLERRM;
    END;

    -- Guest preference embeddings vector indexes
    BEGIN
        CREATE INDEX IF NOT EXISTS idx_guest_preference_embeddings_768 ON guest_preference_embeddings USING ivfflat (embedding_768 vector_cosine_ops) WITH (lists = 100);
        CREATE INDEX IF NOT EXISTS idx_guest_preference_embeddings_1536 ON guest_preference_embeddings USING ivfflat (embedding_1536 vector_cosine_ops) WITH (lists = 100);
        CREATE INDEX IF NOT EXISTS idx_guest_preference_embeddings_3072 ON guest_preference_embeddings USING ivfflat (embedding_3072 vector_cosine_ops) WITH (lists = 100);
        RAISE NOTICE 'Guest preference embeddings vector indexes created successfully';
    EXCEPTION
        WHEN OTHERS THEN
            RAISE WARNING 'Could not create guest preference embeddings vector indexes: %', SQLERRM;
    END;

    -- Destination embeddings vector indexes
    BEGIN
        CREATE INDEX IF NOT EXISTS idx_destination_embeddings_768 ON destination_embeddings USING ivfflat (embedding_768 vector_cosine_ops) WITH (lists = 100);
        CREATE INDEX IF NOT EXISTS idx_destination_embeddings_1536 ON destination_embeddings USING ivfflat (embedding_1536 vector_cosine_ops) WITH (lists = 100);
        CREATE INDEX IF NOT EXISTS idx_destination_embeddings_3072 ON destination_embeddings USING ivfflat (embedding_3072 vector_cosine_ops) WITH (lists = 100);
        RAISE NOTICE 'Destination embeddings vector indexes created successfully';
    EXCEPTION
        WHEN OTHERS THEN
            RAISE WARNING 'Could not create destination embeddings vector indexes: %', SQLERRM;
    END;

    -- Service embeddings vector indexes
    BEGIN
        CREATE INDEX IF NOT EXISTS idx_service_embeddings_768 ON service_embeddings USING ivfflat (embedding_768 vector_cosine_ops) WITH (lists = 100);
        CREATE INDEX IF NOT EXISTS idx_service_embeddings_1536 ON service_embeddings USING ivfflat (embedding_1536 vector_cosine_ops) WITH (lists = 100);
        CREATE INDEX IF NOT EXISTS idx_service_embeddings_3072 ON service_embeddings USING ivfflat (embedding_3072 vector_cosine_ops) WITH (lists = 100);
        RAISE NOTICE 'Service embeddings vector indexes created successfully';
    EXCEPTION
        WHEN OTHERS THEN
            RAISE WARNING 'Could not create service embeddings vector indexes: %', SQLERRM;
    END;

    -- Legacy embeddings vector index
    BEGIN
        CREATE INDEX IF NOT EXISTS idx_embeddings_embedding ON embeddings USING ivfflat (embedding vector_cosine_ops) WITH (lists = 100);
        RAISE NOTICE 'Legacy embeddings vector index created successfully';
    EXCEPTION
        WHEN OTHERS THEN
            RAISE WARNING 'Could not create legacy embeddings vector index: %', SQLERRM;
    END;
END $$;

-- Composite indexes for common queries
CREATE INDEX IF NOT EXISTS idx_hotel_embeddings_hotel_content ON hotel_embeddings(hotel_id, content_type);
CREATE INDEX IF NOT EXISTS idx_menu_embeddings_item_content ON menu_embeddings(menu_item_id, content_type);
CREATE INDEX IF NOT EXISTS idx_guest_preference_embeddings_guest_type ON guest_preference_embeddings(guest_id, preference_type);
CREATE INDEX IF NOT EXISTS idx_destination_embeddings_dest_content ON destination_embeddings(destination_id, content_type);
CREATE INDEX IF NOT EXISTS idx_service_embeddings_service_content ON service_embeddings(service_id, content_type);

-- Metadata indexes for JSONB queries
CREATE INDEX IF NOT EXISTS idx_hotel_embeddings_metadata ON hotel_embeddings USING gin(metadata);
CREATE INDEX IF NOT EXISTS idx_menu_embeddings_metadata ON menu_embeddings USING gin(metadata);
CREATE INDEX IF NOT EXISTS idx_guest_preference_embeddings_metadata ON guest_preference_embeddings USING gin(metadata);
CREATE INDEX IF NOT EXISTS idx_destination_embeddings_metadata ON destination_embeddings USING gin(metadata);
CREATE INDEX IF NOT EXISTS idx_service_embeddings_metadata ON service_embeddings USING gin(metadata);

-- Legacy system indexes
CREATE INDEX IF NOT EXISTS idx_embeddings_show_id ON embeddings(show_id);
CREATE INDEX IF NOT EXISTS idx_chat_sessions_session_id ON chat_sessions(session_id);
CREATE INDEX IF NOT EXISTS idx_chat_messages_session_id ON chat_messages(session_id);
CREATE INDEX IF NOT EXISTS idx_chat_messages_created_at ON chat_messages(created_at);

-- ============================================================================
-- FUNCTIONS AND TRIGGERS
-- ============================================================================

-- Function to update updated_at timestamp
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ language 'plpgsql';

-- Function to cleanup expired sessions
CREATE OR REPLACE FUNCTION cleanup_expired_sessions()
RETURNS void AS $$
BEGIN
    UPDATE sessions 
    SET status = 'expired' 
    WHERE status = 'active' AND expires_at < NOW();
    
    DELETE FROM context_memory 
    WHERE session_id IN (
        SELECT session_id FROM sessions 
        WHERE status = 'expired' AND last_activity < NOW() - INTERVAL '7 days'
    );
END;
$$ language 'plpgsql';

-- Function to cleanup old usage logs (keep 30 days)
CREATE OR REPLACE FUNCTION cleanup_old_usage_logs()
RETURNS void AS $$
BEGIN
    DELETE FROM api_key_usage_logs 
    WHERE created_at < NOW() - INTERVAL '30 days';
END;
$$ language 'plpgsql';

-- Create triggers for updated_at
CREATE TRIGGER update_users_updated_at BEFORE UPDATE ON users FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
CREATE TRIGGER update_sessions_updated_at BEFORE UPDATE ON sessions FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
CREATE TRIGGER update_chats_updated_at BEFORE UPDATE ON chats FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
CREATE TRIGGER update_context_memory_updated_at BEFORE UPDATE ON context_memory FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
CREATE TRIGGER update_api_keys_updated_at BEFORE UPDATE ON api_keys FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
CREATE TRIGGER update_menu_items_updated_at BEFORE UPDATE ON menu_items FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
CREATE TRIGGER update_embeddings_updated_at BEFORE UPDATE ON embeddings FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
CREATE TRIGGER update_chat_sessions_updated_at BEFORE UPDATE ON chat_sessions FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

-- ============================================================================
-- SAMPLE DATA
-- ============================================================================

-- Insert supported embedding models
INSERT INTO embedding_models (name, provider, model_name, dimensions, description) VALUES 
    ('text-embedding-004', 'google', 'text-embedding-004', 768, 'Google Text Embedding V1 - 768 dimensions'),
    ('text-embedding-3-small', 'google', 'text-embedding-3-small', 1536, 'Google Text Embedding V3 Small - 1536 dimensions'),
    ('text-embedding-3-large', 'google', 'text-embedding-3-large', 3072, 'Google Text Embedding V3 Large - 3072 dimensions')
ON CONFLICT (name) DO NOTHING;

-- Insert sample menu items
INSERT INTO menu_items (title, description, price, category) VALUES 
    ('The Regular Burger', 'Classic charbroiled to perfection', 12.00, 'main'),
    ('The Fancy Burger', 'Classic burger topped with bacon & Blue Cheese', 13.00, 'main'),
    ('The Bacon Burger', 'Bacon cheeseburger with your choice of cheese', 13.00, 'main'),
    ('Everything Burger', 'Heinz 57 sauce, American cheese, bacon, fried egg & crispy onion bits', 14.00, 'main'),
    ('Chicken Breast Sandwich', 'Tender juicy chicken breast on a brioche roll', 12.00, 'main')
ON CONFLICT DO NOTHING;

-- Insert default admin user for API key management
INSERT INTO users (user_id, email, name, preferences) VALUES 
('00000000-0000-0000-0000-000000000001', 'admin@qmaw.com', 'Q-MAW Admin', '{"role": "admin"}')
ON CONFLICT (user_id) DO NOTHING;

-- Insert default admin API key
INSERT INTO api_keys (user_id, api_key, key_name, environment, permissions, rate_limit_per_hour, rate_limit_per_day) VALUES 
('00000000-0000-0000-0000-000000000001', 'qmw_admin_default_key_123456789', 'Default Admin Key', 'dev', 
 '{"admin_access": true, "chat_sessions": true, "code_review": true, "menu_generation": true, "hotel_management": true, "read_only": false}', 
 10000, 100000)
ON CONFLICT (api_key) DO NOTHING;

-- Insert sample data for testing (legacy)
INSERT INTO embeddings (show_id, season_number, episode_id, chunk) VALUES 
    ('La Vie', 1,  1,  'Natasha confesses her love for Pierre.'),
    ('La Vie', 1,  2,  'Pierre and Natasha become engaged.'),
    ('La Vie', 1,  3,  'Margot and Henri divorce.'),
    ('Best Friends', 1,  1,  'Alice confesses her love for Oscar.'),
    ('Best Friends', 1,  2,  'Oscar and Alice become engaged.'),
    ('Best Friends', 1,  3,  'Bob and Pat divorce.')
ON CONFLICT (show_id, season_number, episode_id) DO NOTHING;

-- ============================================================================
-- TABLE COMMENTS FOR DOCUMENTATION
-- ============================================================================

COMMENT ON TABLE users IS 'User accounts for AI agent system';
COMMENT ON TABLE sessions IS 'User sessions for conversation management';
COMMENT ON TABLE chats IS 'Individual chat conversations within sessions';
COMMENT ON TABLE messages IS 'Individual messages within chat conversations';
COMMENT ON TABLE context_memory IS 'AI context memory for conversation continuity';
COMMENT ON TABLE api_keys IS 'API keys for authentication and authorization';
COMMENT ON TABLE api_key_usage_logs IS 'Usage logs for API key analytics and monitoring';
COMMENT ON TABLE embedding_models IS 'Embedding models configuration and metadata';
COMMENT ON TABLE hotel_embeddings IS 'Vector embeddings for hotel information';
COMMENT ON TABLE menu_embeddings IS 'Vector embeddings for menu items';
COMMENT ON TABLE guest_preference_embeddings IS 'Vector embeddings for guest preferences';
COMMENT ON TABLE destination_embeddings IS 'Vector embeddings for destinations and attractions';
COMMENT ON TABLE service_embeddings IS 'Vector embeddings for hotel services and facilities';
COMMENT ON TABLE menu_items IS 'Menu items for hospitality management';
COMMENT ON TABLE chat_sessions IS 'Legacy chat sessions (backward compatibility)';
COMMENT ON TABLE chat_messages IS 'Legacy chat messages (backward compatibility)';
COMMENT ON TABLE embeddings IS 'Legacy embeddings table (backward compatibility)';

-- ============================================================================
-- COMPLETION MESSAGE
-- ============================================================================

DO $$
BEGIN
    RAISE NOTICE 'Q-MAW Complete Database Schema setup completed successfully!';
    RAISE NOTICE 'Tables created:';
    RAISE NOTICE '  - AI Agent: users, sessions, chats, messages, context_memory, api_keys, api_key_usage_logs';
    RAISE NOTICE '  - Embeddings: embedding_models, hotel_embeddings, menu_embeddings, guest_preference_embeddings, destination_embeddings, service_embeddings';
    RAISE NOTICE '  - Menu: menu_items';
    RAISE NOTICE '  - Legacy: chat_sessions, chat_messages, embeddings';
    RAISE NOTICE 'All indexes created with error handling. Check warnings above for any issues.';
END $$;