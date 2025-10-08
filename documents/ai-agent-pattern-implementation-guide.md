# AI Agent Pattern Implementation Guide for Q-MAW

## 🎯 **Overview**

This document outlines the implementation plan to transform Q-MAW from a simple content retrieval system into a sophisticated conversational AI agent with memory, context awareness, and user tracking capabilities - similar to Cursor AI's agent pattern.

## 🔍 **Current State Analysis**

### **What Q-MAW Currently Does:**
- ✅ **Vector Search** - RAG (Retrieval-Augmented Generation) for show/episode content
- ✅ **Stateless Operations** - Each query is independent
- ✅ **Content Retrieval** - Finds relevant show content based on embeddings
- ✅ **AI Processing** - Generates responses using Genkit

### **What's Missing (AI Agent Pattern):**
- ❌ **Session Management** - No `session_id` tracking
- ❌ **User Context** - No `user_id` for personalization
- ❌ **Chat History** - No `chat_id` for conversation continuity
- ❌ **Conversation State** - No memory of previous interactions
- ❌ **User Preferences** - No stored user data or preferences
- ❌ **Context Awareness** - No memory of previous conversations
- ❌ **Agent Pattern** - No conversational AI capabilities

## 🏗️ **Target Architecture**

### **AI Agent Pattern Components:**

```
┌─────────────────┐    ┌─────────────────┐    ┌─────────────────┐
│   User Layer    │    │   Session Layer │    │   Memory Layer  │
│   - user_id     │    │   - session_id  │    │   - Context     │
│   - preferences │    │   - chat_id     │    │   - History     │
│   - profile     │    │   - state       │    │   - Learning    │
└─────────────────┘    └─────────────────┘    └─────────────────┘
         │                       │                       │
         └───────────────────────┼───────────────────────┘
                                 │
                    ┌─────────────────┐
                    │   AI Agent      │
                    │   - Context     │
                    │   - Memory      │
                    │   - Learning    │
                    │   - Response    │
                    └─────────────────┘
```

## 📊 **Database Schema Design**

### **New Tables Structure:**

#### **1. Users Table**
```sql
CREATE TABLE users (
    user_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    email TEXT UNIQUE,
    name TEXT,
    preferences JSONB DEFAULT '{}',
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW(),
    last_active TIMESTAMP DEFAULT NOW()
);
```

#### **2. Sessions Table**
```sql
CREATE TABLE sessions (
    session_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID REFERENCES users(user_id) ON DELETE CASCADE,
    session_type TEXT DEFAULT 'chat', -- chat, code_review, menu_generation
    status TEXT DEFAULT 'active', -- active, paused, expired, closed
    metadata JSONB DEFAULT '{}',
    created_at TIMESTAMP DEFAULT NOW(),
    last_activity TIMESTAMP DEFAULT NOW(),
    expires_at TIMESTAMP DEFAULT (NOW() + INTERVAL '24 hours')
);
```

#### **3. Chats Table**
```sql
CREATE TABLE chats (
    chat_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    session_id UUID REFERENCES sessions(session_id) ON DELETE CASCADE,
    user_id UUID REFERENCES users(user_id) ON DELETE CASCADE,
    title TEXT,
    chat_type TEXT DEFAULT 'general', -- general, menu, code_review, hotel_management
    context JSONB DEFAULT '{}',
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);
```

#### **4. Messages Table**
```sql
CREATE TABLE messages (
    message_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    chat_id UUID REFERENCES chats(chat_id) ON DELETE CASCADE,
    role TEXT NOT NULL, -- user, assistant, system
    content TEXT NOT NULL,
    metadata JSONB DEFAULT '{}',
    tokens_used INTEGER DEFAULT 0,
    created_at TIMESTAMP DEFAULT NOW()
);
```

#### **5. User Preferences Table**
```sql
CREATE TABLE user_preferences (
    user_id UUID REFERENCES users(user_id) ON DELETE CASCADE,
    preference_key TEXT NOT NULL,
    preference_value JSONB NOT NULL,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW(),
    PRIMARY KEY (user_id, preference_key)
);
```

#### **6. Context Memory Table**
```sql
CREATE TABLE context_memory (
    memory_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID REFERENCES users(user_id) ON DELETE CASCADE,
    session_id UUID REFERENCES sessions(session_id) ON DELETE CASCADE,
    memory_type TEXT NOT NULL, -- code_context, conversation_context, project_context
    key TEXT NOT NULL,
    value JSONB NOT NULL,
    importance_score FLOAT DEFAULT 0.5,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);
```

#### **7. Performance Indexes**
```sql
CREATE INDEX idx_sessions_user_id ON sessions(user_id);
CREATE INDEX idx_sessions_status ON sessions(status);
CREATE INDEX idx_chats_session_id ON chats(session_id);
CREATE INDEX idx_messages_chat_id ON messages(chat_id);
CREATE INDEX idx_messages_created_at ON messages(created_at);
CREATE INDEX idx_context_memory_user_id ON context_memory(user_id);
CREATE INDEX idx_context_memory_session_id ON context_memory(session_id);
```

## 🔧 **Implementation Phases**

### **Phase 1: Database Schema (Week 1)**

#### **1.1 Database Migration**
- Create new tables with proper relationships
- Set up indexes for performance
- Test database migrations
- Validate foreign key constraints

#### **1.2 Data Models**
- Create Go structs for all new entities
- Implement database tags and validation
- Add JSON serialization support
- Create model interfaces

### **Phase 2: Core Session Management (Week 2)**

#### **2.1 User Management**
- User registration and authentication
- User profile management
- Preference storage and retrieval
- User activity tracking

#### **2.2 Session Management**
- Session creation and lifecycle
- Session expiration handling
- Session state management
- Multi-session support per user

#### **2.3 Chat Management**
- Chat creation within sessions
- Chat history retrieval
- Chat context management
- Chat metadata tracking

### **Phase 3: Enhanced Database Layer (Week 3)**

#### **3.1 Context-Aware Queries**
- Build contextual queries with user preferences
- Integrate chat history into RAG queries
- Add context memory to search queries
- Implement query enhancement logic

#### **3.2 Memory Management**
- Store and retrieve context memory
- Implement memory importance scoring
- Add memory expiration and cleanup
- Create memory search and filtering

#### **3.3 Response Generation**
- Generate responses with full context
- Integrate user preferences into responses
- Add conversation continuity
- Implement response personalization

### **Phase 4: API Integration (Week 4)**

#### **4.1 Enhanced API Endpoints**
- `/api/v1/chat/start` - Start new chat session
- `/api/v1/chat/send` - Send message with context
- `/api/v1/chat/history` - Get chat history
- `/api/v1/user/preferences` - Manage user preferences
- `/api/v1/session/active` - Get active sessions

#### **4.2 Authentication & Authorization**
- User authentication middleware
- Session validation
- Permission-based access control
- API rate limiting per user

#### **4.3 Real-time Integration**
- Integrate with existing SSE system
- Add session-based event broadcasting
- Implement user-specific notifications
- Add real-time chat updates

### **Phase 5: Testing & Optimization (Week 5)**

#### **5.1 Unit Testing**
- Test all new models and managers
- Test database operations
- Test API endpoints
- Test memory management

#### **5.2 Integration Testing**
- Test end-to-end chat flows
- Test session management
- Test context awareness
- Test performance under load

#### **5.3 Performance Optimization**
- Database query optimization
- Memory usage optimization
- Response time optimization
- Caching implementation

## 🎯 **Key Features Implementation**

### **1. Session Management**

#### **Session Lifecycle:**
```
User Login → Create Session → Start Chat → Send Messages → Update Context → Close Session
```

#### **Session Types:**
- **Chat Sessions** - General conversation
- **Code Review Sessions** - Code analysis and review
- **Menu Generation Sessions** - Hotel menu creation
- **Hotel Management Sessions** - Hotel operations

### **2. User Tracking**

#### **User Context:**
- **Profile Information** - Name, email, preferences
- **Activity History** - Previous sessions and chats
- **Preferences** - Dietary restrictions, room preferences, etc.
- **Learning Data** - AI learns from user interactions

#### **User Preferences:**
```json
{
  "dietary_restrictions": ["vegetarian", "gluten-free"],
  "room_preferences": ["ocean_view", "high_floor"],
  "communication_style": "formal",
  "language": "en",
  "timezone": "UTC-8"
}
```

### **3. Chat History**

#### **Message Structure:**
- **User Messages** - User input with metadata
- **Assistant Messages** - AI responses with context
- **System Messages** - System notifications and updates

#### **Chat Context:**
- **Conversation Topic** - Current discussion topic
- **Previous Context** - Relevant previous messages
- **User Intent** - What the user is trying to achieve
- **AI Memory** - What the AI remembers about the user

### **4. Conversation Memory**

#### **Memory Types:**
- **Code Context** - Remembered code snippets and projects
- **Conversation Context** - Previous conversation topics
- **Project Context** - Project-specific information
- **User Context** - User-specific information and preferences

#### **Memory Importance Scoring:**
- **High (0.8-1.0)** - Critical information, user preferences
- **Medium (0.5-0.7)** - Important context, recent conversations
- **Low (0.1-0.4)** - General information, older context

### **5. Context Awareness**

#### **Context Building:**
1. **User Preferences** - Dietary restrictions, room preferences
2. **Chat History** - Recent conversation context
3. **Context Memory** - Relevant stored memories
4. **Session State** - Current session information
5. **Project Context** - Current project or task context

#### **Enhanced Query Building:**
```
Original Query: "What menu items do you recommend?"
Enhanced Query: "What menu items do you recommend? User has dietary restrictions: vegetarian, gluten-free. Recent conversation context: user: I'm looking for healthy options assistant: I can help with healthy menu options. Previous context: User prefers Mediterranean cuisine, staying for 3 days."
```

## 🚀 **API Endpoints Design**

### **Chat Management APIs**

#### **Start Chat Session**
```http
POST /api/v1/chat/start
Content-Type: application/json

{
  "user_id": "uuid",
  "session_type": "chat",
  "chat_type": "general",
  "title": "Hotel Menu Discussion"
}

Response:
{
  "session_id": "uuid",
  "chat_id": "uuid",
  "user_id": "uuid",
  "status": "created"
}
```

#### **Send Message**
```http
POST /api/v1/chat/send
Content-Type: application/json

{
  "chat_id": "uuid",
  "user_id": "uuid",
  "session_id": "uuid",
  "message": "What vegetarian options do you have?"
}

Response:
{
  "message_id": "uuid",
  "content": "Based on your preferences, I recommend...",
  "role": "assistant",
  "timestamp": "2025-01-06T12:00:00Z"
}
```

#### **Get Chat History**
```http
GET /api/v1/chat/history/{chat_id}?limit=50

Response:
{
  "chat_id": "uuid",
  "messages": [
    {
      "message_id": "uuid",
      "role": "user",
      "content": "What vegetarian options do you have?",
      "timestamp": "2025-01-06T12:00:00Z"
    },
    {
      "message_id": "uuid",
      "role": "assistant",
      "content": "Based on your preferences...",
      "timestamp": "2025-01-06T12:00:01Z"
    }
  ]
}
```

### **User Management APIs**

#### **Create User**
```http
POST /api/v1/user/create
Content-Type: application/json

{
  "email": "user@example.com",
  "name": "John Doe",
  "preferences": {
    "dietary_restrictions": ["vegetarian"],
    "language": "en"
  }
}
```

#### **Update Preferences**
```http
PUT /api/v1/user/preferences
Content-Type: application/json

{
  "user_id": "uuid",
  "preferences": {
    "dietary_restrictions": ["vegetarian", "gluten-free"],
    "room_preferences": ["ocean_view"]
  }
}
```

### **Session Management APIs**

#### **Get Active Sessions**
```http
GET /api/v1/session/active/{user_id}

Response:
{
  "sessions": [
    {
      "session_id": "uuid",
      "session_type": "chat",
      "status": "active",
      "created_at": "2025-01-06T12:00:00Z",
      "last_activity": "2025-01-06T12:30:00Z"
    }
  ]
}
```

## 🔄 **Data Flow Diagrams**

### **Current Flow (Stateless)**
```
User Query → Database Query → Vector Search → AI Response → User
```

### **New Flow (Stateful with Context)**
```
User Query → Session Check → User Context → Chat History → Context Memory → Enhanced Query → Vector Search → Contextual AI Response → Save Message → Update Memory → User
```

## 📈 **Benefits After Implementation**

### **1. Personalized Experience**
- Remembers user preferences across sessions
- Learns from user interactions
- Provides tailored recommendations
- Maintains conversation context

### **2. Context Awareness**
- Builds on previous conversations
- Remembers code changes and projects
- Maintains project-specific context
- Provides relevant suggestions

### **3. Memory Management**
- Stores important information
- Learns user patterns
- Improves over time
- Provides consistent experience

### **4. Session Continuity**
- Maintains conversation state
- Supports multiple concurrent sessions
- Handles session expiration gracefully
- Provides session history

### **5. User Tracking**
- Analytics on user behavior
- Personalization data
- Usage patterns
- Performance metrics

### **6. Agent Pattern**
- Conversational AI capabilities
- Context-aware responses
- Learning and adaptation
- Professional user experience

## 🎯 **Success Metrics**

### **Technical Metrics**
- **Response Time** - < 2 seconds for contextual responses
- **Memory Accuracy** - > 90% relevant context retrieval
- **Session Continuity** - Seamless conversation flow
- **Database Performance** - < 100ms for context queries

### **User Experience Metrics**
- **Personalization** - User-specific recommendations
- **Context Retention** - Remembers previous conversations
- **Learning Capability** - Improves over time
- **User Satisfaction** - Enhanced user experience

## 🚀 **Implementation Timeline**

| Week | Phase | Deliverables |
|------|-------|-------------|
| 1 | Database Schema | New tables, indexes, migrations |
| 2 | Core Models | User, Session, Chat, Message models |
| 3 | Enhanced Database | Context-aware queries, memory management |
| 4 | API Integration | Enhanced endpoints, authentication |
| 5 | Testing & Optimization | Tests, performance tuning |

## 🎉 **Conclusion**

This implementation will transform Q-MAW from a simple content retrieval system into a sophisticated conversational AI agent with:

- **Memory and Context Awareness** - Like Cursor AI
- **User Personalization** - Tailored experiences
- **Session Management** - Continuous conversations
- **Learning Capabilities** - Improves over time
- **Professional UX** - Enterprise-grade experience

The AI Agent Pattern will make Q-MAW a true conversational AI assistant for hotel management, providing personalized, context-aware, and intelligent interactions! 🚀
