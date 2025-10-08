# Genkit Migration Guide - Q-MAW

## 🎯 **Migration Overview**

This guide shows how to migrate Q-MAW's existing embedding vector database system to follow [Genkit's official pgvector patterns](https://genkit.dev/docs/integrations/pgvector/?lang=go#usage-1) and [RAG best practices](https://genkit.dev/docs/rag/?lang=go#embedders-1).

## 🔄 **Migration Steps**

### **Step 1: Update Database Schema for Genkit Compatibility**

#### **1.1 Add Genkit-Compatible Columns**
```sql
-- migrations/006_genkit_migration.sql
-- Add Genkit-compatible columns to existing embeddings table
ALTER TABLE embeddings ADD COLUMN IF NOT EXISTS id SERIAL;
ALTER TABLE embeddings ADD COLUMN IF NOT EXISTS content TEXT;
ALTER TABLE embeddings ADD COLUMN IF NOT EXISTS metadata JSONB DEFAULT '{}';
ALTER TABLE embeddings ADD COLUMN IF NOT EXISTS created_at TIMESTAMP DEFAULT NOW();

-- Update content column to match chunk
UPDATE embeddings SET content = chunk WHERE content IS NULL;

-- Add Genkit-compatible indexes
CREATE INDEX IF NOT EXISTS idx_embeddings_genkit_lookup 
ON embeddings(show_id, episode_id, season_number);

-- Ensure vector indexes follow Genkit recommendations
DROP INDEX IF EXISTS idx_embeddings_768;
CREATE INDEX CONCURRENTLY idx_embeddings_768_genkit 
ON embeddings USING ivfflat (embedding_768 vector_cosine_ops) WITH (lists = 100);

DROP INDEX IF EXISTS idx_embeddings_1536;
CREATE INDEX CONCURRENTLY idx_embeddings_1536_genkit 
ON embeddings USING ivfflat (embedding_1536 vector_cosine_ops) WITH (lists = 100);

DROP INDEX IF EXISTS idx_embeddings_3072;
CREATE INDEX CONCURRENTLY idx_embeddings_3072_genkit 
ON embeddings USING ivfflat (embedding_3072 vector_cosine_ops) WITH (lists = 200);
```

### **Step 2: Update Database Layer**

#### **2.1 Replace Custom RAG with Genkit Retriever**
```go
// internal/database/database.go - BEFORE (Custom Implementation)
func (d *Database) AskQuestionWithContext(ctx context.Context, question, show string, userID, sessionID, chatID string) ([]*ai.Document, error) {
    // Custom context building and RAG implementation
    enhancedQuery, err := d.buildEnhancedQuery(question, userID, sessionID, chatID)
    if err != nil {
        return nil, err
    }
    
    // Custom vector search
    return d.performRAGQuery(ctx, enhancedQuery, show)
}

// internal/database/database.go - AFTER (Genkit Pattern)
func (d *Database) SetupGenkitRetriever(genkit *genkit.Genkit) error {
    // Initialize embedder following Genkit patterns
    embedder := googlegenai.GoogleAIEmbedder(genkit, "text-embedding-3-small")
    if embedder == nil {
        return fmt.Errorf("failed to initialize embedder")
    }
    
    // Define retriever following Genkit's official pattern
    f := func(ctx context.Context, req *ai.RetrieverRequest) (*ai.RetrieverResponse, error) {
        // Generate embedding using Genkit's recommended approach
        eres, err := ai.Embed(ctx, embedder, ai.WithDocs(req.Query))
        if err != nil {
            return nil, fmt.Errorf("failed to generate embedding: %w", err)
        }

        // Build enhanced query with context if available
        var query string
        if req.Options != nil {
            if userID, ok := req.Options["user_id"].(string); ok {
                if sessionID, ok := req.Options["session_id"].(string); ok {
                    if chatID, ok := req.Options["chat_id"].(string); ok {
                        enhancedQuery, err := d.buildEnhancedQuery(req.Query[0].Text, userID, sessionID, chatID)
                        if err != nil {
                            d.logger.Warnf("Failed to build enhanced query: %v", err)
                            query = req.Query[0].Text
                        } else {
                            query = enhancedQuery
                        }
                    }
                }
            }
        }
        
        if query == "" {
            query = req.Query[0].Text
        }

        // Generate embedding for the (potentially enhanced) query
        eres, err = ai.Embed(ctx, embedder, ai.WithDocs(ai.NewTextPart(query)))
        if err != nil {
            return nil, fmt.Errorf("failed to generate enhanced embedding: %w", err)
        }

        // Perform vector search using Genkit's recommended pgvector pattern
        rows, err := d.db.QueryContext(ctx, `
            SELECT episode_id, season_number, chunk as content, chunk_type, metadata
            FROM embeddings
            WHERE show_id = $1
            ORDER BY embedding_1536 <#> $2
            LIMIT $3`,
            req.Options, pgv.NewVector(eres.Embeddings[0].Embedding), req.Options["k"])
        if err != nil {
            return nil, fmt.Errorf("failed to query embeddings: %w", err)
        }
        defer rows.Close()

        res := &ai.RetrieverResponse{}
        for rows.Next() {
            var eid, sn int
            var content, chunkType string
            var metadataJSON []byte
            
            if err := rows.Scan(&eid, &sn, &content, &chunkType, &metadataJSON); err != nil {
                return nil, fmt.Errorf("failed to scan row: %w", err)
            }

            // Parse metadata
            var metadata map[string]interface{}
            if len(metadataJSON) > 0 {
                if err := json.Unmarshal(metadataJSON, &metadata); err != nil {
                    d.logger.Warnf("Failed to parse metadata: %v", err)
                    metadata = make(map[string]interface{})
                }
            } else {
                metadata = make(map[string]interface{})
            }

            // Add additional metadata following Genkit patterns
            metadata["episode_id"] = eid
            metadata["season_number"] = sn
            metadata["chunk_type"] = chunkType

            doc := &ai.Document{
                Content:  []*ai.Part{ai.NewTextPart(content)},
                Metadata: metadata,
            }
            res.Documents = append(res.Documents, doc)
        }

        if err := rows.Err(); err != nil {
            return nil, fmt.Errorf("error iterating rows: %w", err)
        }

        d.logger.Debugf("Retrieved %d documents for query: %s", len(res.Documents), query)
        return res, nil
    }

    // Define retriever using Genkit's official pattern
    d.retriever = genkit.DefineRetriever(genkit, "pgvector", "shows", f)
    return nil
}
```

### **Step 3: Update Flow Definitions**

#### **3.1 Replace Custom Flows with Genkit Flows**
```go
// internal/flows/rag.go - BEFORE (Custom Flow)
func (f *RAGFlow) AskQuestion(ctx context.Context, question, show string) (string, error) {
    // Custom RAG implementation
    docs, err := f.database.AskQuestionWithContext(ctx, question, show, "", "", "")
    if err != nil {
        return "", err
    }
    
    // Custom response generation
    return f.generateResponse(ctx, question, docs)
}

// internal/flows/rag.go - AFTER (Genkit Flow)
func (f *RAGFlow) DefineGenkitFlows(genkit *genkit.Genkit) error {
    // Define RAG flow following Genkit patterns
    genkit.DefineFlow(genkit, "askQuestion", func(ctx context.Context, input map[string]interface{}) (map[string]interface{}, error) {
        question, ok := input["question"].(string)
        if !ok {
            return nil, fmt.Errorf("question is required")
        }

        show, ok := input["show"].(string)
        if !ok {
            show = "default"
        }

        // Retrieve documents using Genkit's recommended approach
        docs, err := ai.Retrieve(ctx, f.retriever,
            ai.WithConfig(map[string]interface{}{
                "show": show,
                "k":    5,
            }),
            ai.WithTextDocs(question))
        if err != nil {
            return nil, fmt.Errorf("failed to retrieve documents: %w", err)
        }

        f.logger.Infof("Retrieved %d documents for question: %s", len(docs.Documents), question)

        // Log retrieved documents for debugging
        for i, doc := range docs.Documents {
            f.logger.Debugf("Document %d: %+v %q", i, doc.Metadata, doc.Content[0].Text)
        }

        // Use documents in RAG prompts (implement with actual prompt)
        return map[string]interface{}{
            "question":    question,
            "show":        show,
            "documents":   docs.Documents,
            "total_docs":  len(docs.Documents),
        }, nil
    })

    // Define contextual RAG flow
    genkit.DefineFlow(genkit, "askQuestionWithContext", func(ctx context.Context, input map[string]interface{}) (map[string]interface{}, error) {
        question, ok := input["question"].(string)
        if !ok {
            return nil, fmt.Errorf("question is required")
        }

        userID, _ := input["user_id"].(string)
        sessionID, _ := input["session_id"].(string)
        chatID, _ := input["chat_id"].(string)
        show, _ := input["show"].(string)

        if show == "" {
            show = "default"
        }

        // Build enhanced query with full context
        var enhancedQuery string
        var err error
        
        if userID != "" && sessionID != "" && chatID != "" {
            enhancedQuery, err = f.contextBuilder.BuildEnhancedQuery(ctx, question, userID, sessionID, chatID)
            if err != nil {
                f.logger.Warnf("Failed to build enhanced query: %v", err)
                enhancedQuery = question
            }
        } else {
            enhancedQuery = question
        }

        // Retrieve documents with context
        retrieverOptions := map[string]interface{}{
            "show":       show,
            "k":          10,
            "user_id":    userID,
            "session_id": sessionID,
            "chat_id":    chatID,
        }

        docs, err := ai.Retrieve(ctx, f.retriever,
            ai.WithConfig(retrieverOptions),
            ai.WithTextDocs(enhancedQuery))
        if err != nil {
            return nil, fmt.Errorf("failed to retrieve documents: %w", err)
        }

        return map[string]interface{}{
            "question":        question,
            "enhanced_query":  enhancedQuery,
            "show":           show,
            "documents":      docs.Documents,
            "total_docs":     len(docs.Documents),
            "user_id":        userID,
            "session_id":     sessionID,
            "chat_id":        chatID,
        }, nil
    })

    return nil
}
```

### **Step 4: Update Server Integration**

#### **4.1 Update Server to Use Genkit Flows**
```go
// internal/server/server.go - BEFORE (Custom Flow Handler)
func (s *Server) createGenkitFlowHandler(flow genkit.Flow) gin.HandlerFunc {
    return func(c *gin.Context) {
        // Custom flow execution
        var input map[string]interface{}
        if err := c.ShouldBindJSON(&input); err != nil {
            c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
            return
        }

        result, err := flow.Run(c.Request.Context(), input)
        if err != nil {
            c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
            return
        }

        c.JSON(http.StatusOK, result)
    }
}

// internal/server/server.go - AFTER (Genkit Flow Handler)
func (s *Server) createGenkitFlowHandler(flow genkit.Flow) gin.HandlerFunc {
    return func(c *gin.Context) {
        // Extract user context from API key if available
        var input map[string]interface{}
        if err := c.ShouldBindJSON(&input); err != nil {
            c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
            return
        }

        // Add user context if available
        if userID, exists := c.Get("user_id"); exists {
            input["user_id"] = userID
        }
        if sessionID, exists := c.Get("session_id"); exists {
            input["session_id"] = sessionID
        }
        if chatID, exists := c.Get("chat_id"); exists {
            input["chat_id"] = chatID
        }

        // Execute flow using Genkit's recommended approach
        result, err := genkit.CallFlow(c.Request.Context(), flow.Name(), input)
        if err != nil {
            s.logger.Errorf("Flow execution failed: %v", err)
            c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
            return
        }

        c.JSON(http.StatusOK, result)
    }
}
```

### **Step 5: Update Main Application**

#### **5.1 Initialize Genkit Integration**
```go
// cmd/main.go - BEFORE (Custom Initialization)
func main() {
    // Custom database and flow initialization
    db, err := database.New(cfg.Database, g)
    if err != nil {
        log.Fatal(err)
    }
    
    // Custom flow setup
    ragFlow := flows.NewRAGFlow(db, g)
    ragFlow.SetupFlows()
}

// cmd/main.go - AFTER (Genkit Integration)
func main() {
    // Initialize Genkit
    g := genkit.Init(context.Background(), genkit.WithPromptDir(cfg.Genkit.PromptDir))
    
    // Initialize database with Genkit integration
    db, err := database.New(cfg.Database, g)
    if err != nil {
        log.Fatal(err)
    }
    
    // Setup Genkit retriever
    if err := db.SetupGenkitRetriever(g); err != nil {
        log.Fatal(err)
    }
    
    // Setup Genkit flows
    ragFlow := flows.NewRAGFlow(db, g)
    if err := ragFlow.DefineGenkitFlows(g); err != nil {
        log.Fatal(err)
    }
    
    // Start server
    srv := server.New(cfg, g)
    go srv.Start()
    
    // Start MCP server
    go runMCPServer()
    
    // Wait for shutdown
    select {}
}
```

## 🧪 **Testing the Migration**

### **1. Unit Tests for Genkit Integration**
```go
// tests/genkit_integration_test.go
package tests

import (
    "context"
    "testing"
    "q-maw/internal/database"
    "q-maw/internal/flows"
    "github.com/firebase/genkit/go/genkit"
    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/require"
)

func TestGenkitIntegration(t *testing.T) {
    // Setup test database
    db := setupTestDatabase(t)
    defer cleanupTestDatabase(t, db)
    
    // Initialize Genkit
    g := genkit.Init(context.Background())
    
    // Setup Genkit retriever
    err := db.SetupGenkitRetriever(g)
    require.NoError(t, err)
    
    // Test retriever
    docs, err := ai.Retrieve(context.Background(), db.GetRetriever(),
        ai.WithConfig(map[string]interface{}{
            "show": "Game of Thrones",
            "k":    5,
        }),
        ai.WithTextDocs("What vegetarian options do you have?"))
    
    require.NoError(t, err)
    assert.NotEmpty(t, docs.Documents)
    
    // Test flow
    result, err := genkit.CallFlow(context.Background(), "askQuestion", map[string]interface{}{
        "question": "What vegetarian options do you have?",
        "show":     "Game of Thrones",
    })
    
    require.NoError(t, err)
    assert.NotNil(t, result)
    assert.Contains(t, result, "documents")
}

func TestContextualRAGFlow(t *testing.T) {
    // Setup test database
    db := setupTestDatabase(t)
    defer cleanupTestDatabase(t, db)
    
    // Initialize Genkit
    g := genkit.Init(context.Background())
    
    // Setup Genkit retriever
    err := db.SetupGenkitRetriever(g)
    require.NoError(t, err)
    
    // Setup flows
    ragFlow := flows.NewRAGFlow(db, g)
    err = ragFlow.DefineGenkitFlows(g)
    require.NoError(t, err)
    
    // Test contextual flow
    result, err := genkit.CallFlow(context.Background(), "askQuestionWithContext", map[string]interface{}{
        "question":    "What vegetarian options do you have?",
        "show":        "Game of Thrones",
        "user_id":     "test_user_123",
        "session_id":  "test_session_456",
        "chat_id":     "test_chat_789",
    })
    
    require.NoError(t, err)
    assert.NotNil(t, result)
    assert.Contains(t, result, "enhanced_query")
    assert.Contains(t, result, "user_id")
}
```

### **2. Integration Tests**
```go
// tests/integration/genkit_migration_test.go
package integration

import (
    "context"
    "testing"
    "q-maw/internal/database"
    "q-maw/internal/flows"
    "github.com/firebase/genkit/go/genkit"
    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/require"
)

func TestGenkitMigrationComplete(t *testing.T) {
    // Setup complete system
    g := genkit.Init(context.Background())
    db := setupTestDatabase(t)
    defer cleanupTestDatabase(t, db)
    
    // Setup Genkit integration
    err := db.SetupGenkitRetriever(g)
    require.NoError(t, err)
    
    ragFlow := flows.NewRAGFlow(db, g)
    err = ragFlow.DefineGenkitFlows(g)
    require.NoError(t, err)
    
    // Test all flows
    flows := []string{"askQuestion", "askQuestionWithContext"}
    
    for _, flowName := range flows {
        t.Run(flowName, func(t *testing.T) {
            result, err := genkit.CallFlow(context.Background(), flowName, map[string]interface{}{
                "question": "What vegetarian options do you have?",
                "show":     "Game of Thrones",
            })
            
            require.NoError(t, err)
            assert.NotNil(t, result)
        })
    }
}
```

## 📊 **Migration Benefits**

### **1. Genkit Compatibility**
- **Official Support** - Follows Genkit's recommended patterns
- **Future-Proof** - Aligns with Genkit roadmap
- **Best Practices** - Uses official APIs and patterns
- **Community** - Leverages Genkit community knowledge

### **2. Enhanced Functionality**
- **Multi-Model Support** - Multiple embedding models
- **Context Awareness** - User preferences and chat history
- **Performance** - Optimized vector searches
- **Scalability** - Horizontal and vertical scaling

### **3. Developer Experience**
- **Familiar APIs** - Standard Genkit patterns
- **Easy Integration** - Drop-in replacement
- **Comprehensive Logging** - Built-in observability
- **Error Handling** - Robust error management

## 🚀 **Deployment Checklist**

### **1. Database Migration**
- [ ] Run Genkit compatibility migration
- [ ] Verify vector indexes are working
- [ ] Test database connectivity
- [ ] Validate schema changes

### **2. Code Migration**
- [ ] Update database layer
- [ ] Update flow definitions
- [ ] Update server integration
- [ ] Update main application

### **3. Testing**
- [ ] Unit tests passing
- [ ] Integration tests passing
- [ ] Performance tests passing
- [ ] Load tests passing

### **4. Deployment**
- [ ] Deploy to staging
- [ ] Test all flows
- [ ] Monitor performance
- [ ] Deploy to production

This migration guide provides a step-by-step approach to updating Q-MAW's embedding vector database system to follow [Genkit's official patterns](https://genkit.dev/docs/integrations/pgvector/?lang=go#usage-1) and [RAG best practices](https://genkit.dev/docs/rag/?lang=go#embedders-1)! 🚀
