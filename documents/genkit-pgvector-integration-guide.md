# Genkit pgvector Integration Guide - Q-MAW

## 🎯 **Overview**

This document shows how to integrate Q-MAW's embedding vector database system with Genkit's recommended pgvector patterns, following the official [Genkit pgvector documentation](https://genkit.dev/docs/integrations/pgvector/?lang=go#usage-1) and [RAG documentation](https://genkit.dev/docs/rag/?lang=go#embedders-1).

## 🏗️ **Genkit-Compliant Architecture**

### **Current Q-MAW vs Genkit Best Practices**

#### **Q-MAW Current Implementation**
```go
// Our current approach
func (d *Database) AskQuestionWithContext(ctx context.Context, question, show string, userID, sessionID, chatID string) ([]*ai.Document, error) {
    // Custom context building and RAG implementation
}
```

#### **Genkit Recommended Pattern**
```go
// Following Genkit best practices
func defineRetriever(g *genkit.Genkit, db *sql.DB, embedder ai.Embedder) ai.Retriever {
    f := func(ctx context.Context, req *ai.RetrieverRequest) (*ai.RetrieverResponse, error) {
        // Genkit-compliant retriever implementation
    }
    return genkit.DefineRetriever(g, provider, "shows", f)
}
```

## 🔧 **Updated Implementation Following Genkit Patterns**

### **1. Genkit-Compliant Retriever**

#### **Enhanced Database Retriever**
```go
// internal/database/genkit_retriever.go
package database

import (
    "context"
    "database/sql"
    "fmt"
    "q-maw/internal/models"
    "github.com/firebase/genkit/go/ai"
    "github.com/firebase/genkit/go/core/logger"
    "github.com/firebase/genkit/go/genkit"
    "github.com/pgvector/pgvector-go"
)

type GenkitRetriever struct {
    db              *sql.DB
    genkit          *genkit.Genkit
    embedder        ai.Embedder
    contextBuilder  *ContextBuilder
    logger          *logrus.Logger
}

func NewGenkitRetriever(db *sql.DB, genkit *genkit.Genkit, embedder ai.Embedder, contextBuilder *ContextBuilder, logger *logrus.Logger) *GenkitRetriever {
    return &GenkitRetriever{
        db:             db,
        genkit:         genkit,
        embedder:       embedder,
        contextBuilder: contextBuilder,
        logger:         logger,
    }
}

// DefineRetriever creates a Genkit-compliant retriever following official patterns
func (gr *GenkitRetriever) DefineRetriever(provider, name string) ai.Retriever {
    f := func(ctx context.Context, req *ai.RetrieverRequest) (*ai.RetrieverResponse, error) {
        // Generate embedding using Genkit's recommended approach
        eres, err := ai.Embed(ctx, gr.embedder, ai.WithDocs(req.Query))
        if err != nil {
            return nil, fmt.Errorf("failed to generate embedding: %w", err)
        }

        // Build enhanced query with context if user context is available
        var query string
        if req.Options != nil {
            if userID, ok := req.Options["user_id"].(string); ok {
                if sessionID, ok := req.Options["session_id"].(string); ok {
                    if chatID, ok := req.Options["chat_id"].(string); ok {
                        enhancedQuery, err := gr.contextBuilder.BuildEnhancedQuery(ctx, req.Query[0].Text, userID, sessionID, chatID)
                        if err != nil {
                            gr.logger.Warnf("Failed to build enhanced query: %v", err)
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
        eres, err = ai.Embed(ctx, gr.embedder, ai.WithDocs(ai.NewTextPart(query)))
        if err != nil {
            return nil, fmt.Errorf("failed to generate enhanced embedding: %w", err)
        }

        // Perform vector search using Genkit's recommended pgvector pattern
        rows, err := gr.db.QueryContext(ctx, `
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
                    gr.logger.Warnf("Failed to parse metadata: %v", err)
                    metadata = make(map[string]interface{})
                }
            } else {
                metadata = make(map[string]interface{})
            }

            // Add additional metadata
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

        gr.logger.Debugf("Retrieved %d documents for query: %s", len(res.Documents), query)
        return res, nil
    }

    return genkit.DefineRetriever(gr.genkit, provider, name, f)
}

// DefineMultiModelRetriever creates a retriever that can use different embedding models
func (gr *GenkitRetriever) DefineMultiModelRetriever(provider, name string, models map[string]ai.Embedder) ai.Retriever {
    f := func(ctx context.Context, req *ai.RetrieverRequest) (*ai.RetrieverResponse, error) {
        // Determine which model to use based on options
        modelName := "text-embedding-3-small" // default
        if req.Options != nil {
            if m, ok := req.Options["model"].(string); ok {
                modelName = m
            }
        }

        embedder, exists := models[modelName]
        if !exists {
            embedder = gr.embedder // fallback to default
        }

        // Generate embedding
        eres, err := ai.Embed(ctx, embedder, ai.WithDocs(req.Query))
        if err != nil {
            return nil, fmt.Errorf("failed to generate embedding with model %s: %w", modelName, err)
        }

        // Determine vector column based on model
        var vectorColumn string
        switch modelName {
        case "text-embedding-004":
            vectorColumn = "embedding_768"
        case "text-embedding-3-small":
            vectorColumn = "embedding_1536"
        case "text-embedding-3-large":
            vectorColumn = "embedding_3072"
        default:
            vectorColumn = "embedding_1536" // default
        }

        // Perform vector search
        query := fmt.Sprintf(`
            SELECT episode_id, season_number, chunk as content, chunk_type, metadata
            FROM embeddings
            WHERE show_id = $1
            ORDER BY %s <#> $2
            LIMIT $3`, vectorColumn)

        rows, err := gr.db.QueryContext(ctx, query,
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
                    gr.logger.Warnf("Failed to parse metadata: %v", err)
                    metadata = make(map[string]interface{})
                }
            } else {
                metadata = make(map[string]interface{})
            }

            metadata["episode_id"] = eid
            metadata["season_number"] = sn
            metadata["chunk_type"] = chunkType
            metadata["model_used"] = modelName

            doc := &ai.Document{
                Content:  []*ai.Part{ai.NewTextPart(content)},
                Metadata: metadata,
            }
            res.Documents = append(res.Documents, doc)
        }

        if err := rows.Err(); err != nil {
            return nil, fmt.Errorf("error iterating rows: %w", err)
        }

        gr.logger.Debugf("Retrieved %d documents using model %s", len(res.Documents), modelName)
        return res, nil
    }

    return genkit.DefineRetriever(gr.genkit, provider, name, f)
}
```

### **2. Genkit-Compliant RAG Flow**

#### **Enhanced RAG Flow with Context**
```go
// internal/flows/genkit_rag.go
package flows

import (
    "context"
    "fmt"
    "q-maw/internal/database"
    "q-maw/internal/models"
    "github.com/firebase/genkit/go/ai"
    "github.com/firebase/genkit/go/core/logger"
    "github.com/firebase/genkit/go/genkit"
)

type GenkitRAGFlow struct {
    genkit          *genkit.Genkit
    retriever       ai.Retriever
    contextBuilder  *database.ContextBuilder
    logger          *logrus.Logger
}

func NewGenkitRAGFlow(genkit *genkit.Genkit, retriever ai.Retriever, contextBuilder *database.ContextBuilder, logger *logrus.Logger) *GenkitRAGFlow {
    return &GenkitRAGFlow{
        genkit:         genkit,
        retriever:      retriever,
        contextBuilder: contextBuilder,
        logger:         logger,
    }
}

// DefineRAGFlow creates a Genkit-compliant RAG flow following official patterns
func (grf *GenkitRAGFlow) DefineRAGFlow(name string) {
    genkit.DefineFlow(grf.genkit, name, func(ctx context.Context, input map[string]interface{}) (map[string]interface{}, error) {
        question, ok := input["question"].(string)
        if !ok {
            return nil, fmt.Errorf("question is required")
        }

        show, ok := input["show"].(string)
        if !ok {
            show = "default"
        }

        // Build context if user information is available
        var retrieverOptions map[string]interface{}
        if userID, ok := input["user_id"].(string); ok {
            if sessionID, ok := input["session_id"].(string); ok {
                if chatID, ok := input["chat_id"].(string); ok {
                    // Build enhanced query with context
                    enhancedQuery, err := grf.contextBuilder.BuildEnhancedQuery(ctx, question, userID, sessionID, chatID)
                    if err != nil {
                        grf.logger.Warnf("Failed to build enhanced query: %v", err)
                        enhancedQuery = question
                    }

                    retrieverOptions = map[string]interface{}{
                        "show":       show,
                        "k":          5,
                        "user_id":    userID,
                        "session_id": sessionID,
                        "chat_id":    chatID,
                        "model":      "text-embedding-3-small",
                    }

                    // Use enhanced query
                    question = enhancedQuery
                }
            }
        }

        if retrieverOptions == nil {
            retrieverOptions = map[string]interface{}{
                "show": show,
                "k":    5,
                "model": "text-embedding-3-small",
            }
        }

        // Retrieve documents using Genkit's recommended approach
        docs, err := ai.Retrieve(ctx, grf.retriever,
            ai.WithConfig(retrieverOptions),
            ai.WithTextDocs(question))
        if err != nil {
            return nil, fmt.Errorf("failed to retrieve documents: %w", err)
        }

        grf.logger.Infof("Retrieved %d documents for question: %s", len(docs.Documents), question)

        // Log retrieved documents for debugging
        for i, doc := range docs.Documents {
            grf.logger.Debugf("Document %d: %+v %q", i, doc.Metadata, doc.Content[0].Text)
        }

        // Use documents in RAG prompts (this would be implemented with actual prompt)
        // For now, return the retrieved documents
        return map[string]interface{}{
            "question":    question,
            "show":        show,
            "documents":   docs.Documents,
            "total_docs":  len(docs.Documents),
        }, nil
    })
}

// DefineContextualRAGFlow creates a RAG flow that maintains conversation context
func (grf *GenkitRAGFlow) DefineContextualRAGFlow(name string) {
    genkit.DefineFlow(grf.genkit, name, func(ctx context.Context, input map[string]interface{}) (map[string]interface{}, error) {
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
            enhancedQuery, err = grf.contextBuilder.BuildEnhancedQuery(ctx, question, userID, sessionID, chatID)
            if err != nil {
                grf.logger.Warnf("Failed to build enhanced query: %v", err)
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
            "model":      "text-embedding-3-small",
        }

        docs, err := ai.Retrieve(ctx, grf.retriever,
            ai.WithConfig(retrieverOptions),
            ai.WithTextDocs(enhancedQuery))
        if err != nil {
            return nil, fmt.Errorf("failed to retrieve documents: %w", err)
        }

        // Store context for future use
        if userID != "" && sessionID != "" && chatID != "" {
            contextMemory := &models.ContextMemory{
                UserID:          userID,
                SessionID:       sessionID,
                MemoryType:      "conversation_context",
                Key:             "last_query",
                Value:           map[string]interface{}{
                    "question":        question,
                    "enhanced_query":  enhancedQuery,
                    "show":           show,
                    "documents_count": len(docs.Documents),
                },
                ImportanceScore: 0.8,
            }
            
            // This would be implemented with actual database storage
            grf.logger.Debugf("Stored context memory: %+v", contextMemory)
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
}
```

### **3. Genkit-Compliant Embedder Integration**

#### **Multi-Model Embedder Setup**
```go
// internal/embeddings/genkit_embedder.go
package embeddings

import (
    "context"
    "github.com/firebase/genkit/go/ai"
    "github.com/firebase/genkit/go/core/logger"
    "github.com/firebase/genkit/go/genkit"
    "github.com/firebase/genkit/go/plugins/googlegenai"
)

type GenkitEmbedderManager struct {
    genkit    *genkit.Genkit
    embedders map[string]ai.Embedder
    logger    *logrus.Logger
}

func NewGenkitEmbedderManager(genkit *genkit.Genkit, logger *logrus.Logger) *GenkitEmbedderManager {
    manager := &GenkitEmbedderManager{
        genkit:    genkit,
        embedders: make(map[string]ai.Embedder),
        logger:    logger,
    }
    
    manager.initializeEmbedders()
    return manager
}

func (gem *GenkitEmbedderManager) initializeEmbedders() {
    // Initialize Google AI embedders following Genkit patterns
    embedders := map[string]string{
        "text-embedding-004":     "text-embedding-004",
        "text-embedding-3-small": "text-embedding-3-small", 
        "text-embedding-3-large": "text-embedding-3-large",
    }
    
    for name, model := range embedders {
        embedder := googlegenai.GoogleAIEmbedder(gem.genkit, model)
        if embedder != nil {
            gem.embedders[name] = embedder
            gem.logger.Infof("Initialized Genkit embedder: %s", name)
        } else {
            gem.logger.Warnf("Failed to initialize embedder: %s", name)
        }
    }
}

func (gem *GenkitEmbedderManager) GetEmbedder(modelName string) ai.Embedder {
    if embedder, exists := gem.embedders[modelName]; exists {
        return embedder
    }
    
    // Return default embedder
    if defaultEmbedder, exists := gem.embedders["text-embedding-3-small"]; exists {
        return defaultEmbedder
    }
    
    return nil
}

func (gem *GenkitEmbedderManager) GenerateEmbedding(ctx context.Context, text, modelName string) (*ai.Embedding, error) {
    embedder := gem.GetEmbedder(modelName)
    if embedder == nil {
        return nil, fmt.Errorf("embedder not found: %s", modelName)
    }
    
    result, err := ai.Embed(ctx, embedder, ai.WithDocs(ai.NewTextPart(text)))
    if err != nil {
        return nil, err
    }
    
    if len(result.Embeddings) == 0 {
        return nil, fmt.Errorf("no embeddings generated")
    }
    
    return result.Embeddings[0], nil
}

func (gem *GenkitEmbedderManager) GenerateBatchEmbeddings(ctx context.Context, texts []string, modelName string) ([]*ai.Embedding, error) {
    embedder := gem.GetEmbedder(modelName)
    if embedder == nil {
        return nil, fmt.Errorf("embedder not found: %s", modelName)
    }
    
    // Convert texts to documents
    docs := make([]*ai.Document, len(texts))
    for i, text := range texts {
        docs[i] = ai.NewDocument(ai.NewTextPart(text))
    }
    
    result, err := ai.Embed(ctx, embedder, ai.WithDocs(docs...))
    if err != nil {
        return nil, err
    }
    
    return result.Embeddings, nil
}
```

### **4. Updated Database Schema Following Genkit Patterns**

#### **Genkit-Compatible Schema**
```sql
-- migrations/005_genkit_compatible_schema.sql
-- Update embeddings table to be compatible with Genkit patterns
ALTER TABLE embeddings ADD COLUMN IF NOT EXISTS id SERIAL;
ALTER TABLE embeddings ADD COLUMN IF NOT EXISTS content TEXT;
ALTER TABLE embeddings ADD COLUMN IF NOT EXISTS metadata JSONB DEFAULT '{}';
ALTER TABLE embeddings ADD COLUMN IF NOT EXISTS created_at TIMESTAMP DEFAULT NOW();

-- Update content column to match chunk
UPDATE embeddings SET content = chunk WHERE content IS NULL;

-- Create index for Genkit compatibility
CREATE INDEX IF NOT EXISTS idx_embeddings_genkit 
ON embeddings(show_id, episode_id, season_number);

-- Add vector similarity indexes following Genkit recommendations
CREATE INDEX IF NOT EXISTS idx_embeddings_768_genkit 
ON embeddings USING ivfflat (embedding_768 vector_cosine_ops) WITH (lists = 100);

CREATE INDEX IF NOT EXISTS idx_embeddings_1536_genkit 
ON embeddings USING ivfflat (embedding_1536 vector_cosine_ops) WITH (lists = 100);

CREATE INDEX IF NOT EXISTS idx_embeddings_3072_genkit 
ON embeddings USING ivfflat (embedding_3072 vector_cosine_ops) WITH (lists = 200);
```

### **5. Integration with Existing Q-MAW System**

#### **Updated Database Integration**
```go
// internal/database/database.go - Updated with Genkit integration
func (d *Database) SetupGenkitIntegration(genkit *genkit.Genkit) error {
    // Initialize embedder manager
    embedderManager := embeddings.NewGenkitEmbedderManager(genkit, d.logger)
    
    // Get default embedder
    embedder := embedderManager.GetEmbedder("text-embedding-3-small")
    if embedder == nil {
        return fmt.Errorf("failed to initialize embedder")
    }
    
    // Initialize context builder
    contextBuilder := NewContextBuilder(d)
    
    // Initialize Genkit retriever
    genkitRetriever := NewGenkitRetriever(d.db, genkit, embedder, contextBuilder, d.logger)
    
    // Define retrievers following Genkit patterns
    d.retriever = genkitRetriever.DefineRetriever("pgvector", "shows")
    
    // Define multi-model retriever
    models := map[string]ai.Embedder{
        "text-embedding-004":     embedderManager.GetEmbedder("text-embedding-004"),
        "text-embedding-3-small": embedderManager.GetEmbedder("text-embedding-3-small"),
        "text-embedding-3-large": embedderManager.GetEmbedder("text-embedding-3-large"),
    }
    d.multiModelRetriever = genkitRetriever.DefineMultiModelRetriever("pgvector", "shows-multimodel", models)
    
    // Initialize RAG flows
    ragFlow := flows.NewGenkitRAGFlow(genkit, d.retriever, contextBuilder, d.logger)
    ragFlow.DefineRAGFlow("askQuestion")
    ragFlow.DefineContextualRAGFlow("askQuestionWithContext")
    
    d.logger.Info("Genkit integration setup complete")
    return nil
}
```

## 🚀 **Benefits of Genkit Integration**

### **1. Official Support**
- **Genkit Compatibility** - Follows official Genkit patterns
- **Future-Proof** - Aligns with Genkit roadmap
- **Best Practices** - Uses recommended approaches
- **Community Support** - Leverages Genkit community

### **2. Enhanced Functionality**
- **Multi-Model Support** - Multiple embedding models
- **Context Awareness** - User preferences and chat history
- **Performance** - Optimized vector searches
- **Scalability** - Horizontal and vertical scaling

### **3. Developer Experience**
- **Familiar Patterns** - Standard Genkit APIs
- **Easy Integration** - Drop-in replacement
- **Comprehensive Logging** - Built-in observability
- **Error Handling** - Robust error management

## 📊 **Usage Examples**

### **1. Basic RAG Flow**
```go
// Using the Genkit-compliant RAG flow
result, err := genkit.CallFlow(ctx, "askQuestion", map[string]interface{}{
    "question": "What vegetarian options do you have?",
    "show":     "Game of Thrones",
})
```

### **2. Contextual RAG Flow**
```go
// Using the contextual RAG flow with user context
result, err := genkit.CallFlow(ctx, "askQuestionWithContext", map[string]interface{}{
    "question":    "What vegetarian options do you have?",
    "show":        "Game of Thrones",
    "user_id":     "user_123",
    "session_id":  "session_456",
    "chat_id":     "chat_789",
})
```

### **3. Multi-Model Retrieval**
```go
// Using different embedding models
docs, err := ai.Retrieve(ctx, multiModelRetriever,
    ai.WithConfig(map[string]interface{}{
        "show":  "Game of Thrones",
        "k":     5,
        "model": "text-embedding-3-large", // Use high-accuracy model
    }),
    ai.WithTextDocs("What vegetarian options do you have?"))
```

This Genkit integration provides a robust, future-proof foundation for Q-MAW's embedding vector database system while following official Genkit best practices! 🚀

## 📚 **References**

- [Genkit pgvector Integration](https://genkit.dev/docs/integrations/pgvector/?lang=go#usage-1)
- [Genkit RAG Documentation](https://genkit.dev/docs/rag/?lang=go#embedders-1)
- [Genkit Retriever Patterns](https://genkit.dev/docs/rag/?lang=go#retrievers-1)
