# Embedding Vector Database Guide - Q-MAW

## 🎯 **Overview**

This document outlines the complete embedding model integration with the database vector system for Q-MAW, focusing on semantic search, multidimensional numeric vectors, and performance optimization for the AI Agent Pattern.

## 🧠 **Embedding Architecture Overview**

### **Current vs Enhanced Embedding System**

#### **Current (Simple RAG)**
```
Text → Embedding Model → Vector → pgvector → Similarity Search → Results
```

#### **Enhanced (AI Agent + Context)**
```
User Query + Context → Enhanced Text → Embedding Model → Vector → 
pgvector → Semantic Search → Contextual Results → AI Response
```

## 🏗️ **Embedding Model Integration**

### **1. Embedding Model Configuration**

#### **Model Selection Strategy**
```go
// internal/embeddings/config.go
package embeddings

import (
    "github.com/firebase/genkit/go/ai"
    "github.com/firebase/genkit/go/plugins/googlegenai"
)

type EmbeddingConfig struct {
    ModelName     string  `json:"model_name"`
    Dimensions    int     `json:"dimensions"`
    MaxTokens     int     `json:"max_tokens"`
    BatchSize     int     `json:"batch_size"`
    CacheEnabled  bool    `json:"cache_enabled"`
    CacheTTL      int     `json:"cache_ttl_seconds"`
}

// Supported embedding models
const (
    // Google AI Models
    GoogleTextEmbeddingV1 = "text-embedding-004"  // 768 dimensions
    GoogleTextEmbeddingV2 = "text-embedding-3-small"  // 1536 dimensions
    GoogleTextEmbeddingV3 = "text-embedding-3-large"  // 3072 dimensions
    
    // OpenAI Models (if using OpenAI)
    OpenAIAda002 = "text-embedding-ada-002"  // 1536 dimensions
    OpenAI3Small = "text-embedding-3-small"  // 1536 dimensions
    OpenAI3Large = "text-embedding-3-large"  // 3072 dimensions
)

// Model configurations
var ModelConfigs = map[string]EmbeddingConfig{
    GoogleTextEmbeddingV1: {
        ModelName:    GoogleTextEmbeddingV1,
        Dimensions:   768,
        MaxTokens:    2048,
        BatchSize:    100,
        CacheEnabled: true,
        CacheTTL:     3600, // 1 hour
    },
    GoogleTextEmbeddingV2: {
        ModelName:    GoogleTextEmbeddingV2,
        Dimensions:   1536,
        MaxTokens:    8192,
        BatchSize:    50,
        CacheEnabled: true,
        CacheTTL:     3600,
    },
    GoogleTextEmbeddingV3: {
        ModelName:    GoogleTextEmbeddingV3,
        Dimensions:   3072,
        MaxTokens:    8192,
        BatchSize:    25,
        CacheEnabled: true,
        CacheTTL:     3600,
    },
}
```

### **2. Enhanced Database Schema for Vectors**

#### **Vector Tables Structure**
```sql
-- Enhanced embeddings table with multiple vector types
CREATE TABLE embeddings (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    show_id TEXT NOT NULL,
    season_number INTEGER NOT NULL,
    episode_id INTEGER NOT NULL,
    chunk TEXT NOT NULL,
    chunk_type TEXT DEFAULT 'content', -- content, summary, metadata
    embedding_768 vector(768),         -- Google Text Embedding V1
    embedding_1536 vector(1536),       -- Google Text Embedding V2
    embedding_3072 vector(3072),       -- Google Text Embedding V3
    metadata JSONB DEFAULT '{}',
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW(),
    UNIQUE(show_id, season_number, episode_id, chunk_type)
);

-- Vector similarity indexes for different dimensions
CREATE INDEX idx_embeddings_768 ON embeddings USING ivfflat (embedding_768 vector_cosine_ops) WITH (lists = 100);
CREATE INDEX idx_embeddings_1536 ON embeddings USING ivfflat (embedding_1536 vector_cosine_ops) WITH (lists = 100);
CREATE INDEX idx_embeddings_3072 ON embeddings USING ivfflat (embedding_3072 vector_cosine_ops) WITH (lists = 100);

-- Additional indexes for performance
CREATE INDEX idx_embeddings_show_id ON embeddings(show_id);
CREATE INDEX idx_embeddings_chunk_type ON embeddings(chunk_type);
CREATE INDEX idx_embeddings_created_at ON embeddings(created_at);

-- User-specific embeddings for personalization
CREATE TABLE user_embeddings (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID REFERENCES users(user_id) ON DELETE CASCADE,
    content TEXT NOT NULL,
    content_type TEXT NOT NULL, -- preference, history, context
    embedding_768 vector(768),
    embedding_1536 vector(1536),
    embedding_3072 vector(3072),
    importance_score FLOAT DEFAULT 0.5,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- Indexes for user embeddings
CREATE INDEX idx_user_embeddings_user_id ON user_embeddings(user_id);
CREATE INDEX idx_user_embeddings_content_type ON user_embeddings(content_type);
CREATE INDEX idx_user_embeddings_768 ON user_embeddings USING ivfflat (embedding_768 vector_cosine_ops) WITH (lists = 50);
CREATE INDEX idx_user_embeddings_1536 ON user_embeddings USING ivfflat (embedding_1536 vector_cosine_ops) WITH (lists = 50);
CREATE INDEX idx_user_embeddings_3072 ON user_embeddings USING ivfflat (embedding_3072 vector_cosine_ops) WITH (lists = 50);

-- Context-aware embeddings for conversations
CREATE TABLE context_embeddings (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID REFERENCES users(user_id) ON DELETE CASCADE,
    session_id UUID REFERENCES sessions(session_id) ON DELETE CASCADE,
    chat_id UUID REFERENCES chats(chat_id) ON DELETE CASCADE,
    content TEXT NOT NULL,
    content_type TEXT NOT NULL, -- conversation, context, memory
    embedding_768 vector(768),
    embedding_1536 vector(1536),
    embedding_3072 vector(3072),
    relevance_score FLOAT DEFAULT 0.5,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- Indexes for context embeddings
CREATE INDEX idx_context_embeddings_user_id ON context_embeddings(user_id);
CREATE INDEX idx_context_embeddings_session_id ON context_embeddings(session_id);
CREATE INDEX idx_context_embeddings_chat_id ON context_embeddings(chat_id);
CREATE INDEX idx_context_embeddings_768 ON context_embeddings USING ivfflat (embedding_768 vector_cosine_ops) WITH (lists = 50);
CREATE INDEX idx_context_embeddings_1536 ON context_embeddings USING ivfflat (embedding_1536 vector_cosine_ops) WITH (lists = 50);
CREATE INDEX idx_context_embeddings_3072 ON context_embeddings USING ivfflat (embedding_3072 vector_cosine_ops) WITH (lists = 50);
```

### **3. Embedding Service Implementation**

#### **Multi-Model Embedding Service**
```go
// internal/embeddings/service.go
package embeddings

import (
    "context"
    "fmt"
    "sync"
    "time"
    "q-maw/internal/config"
    "github.com/firebase/genkit/go/ai"
    "github.com/firebase/genkit/go/core/logger"
    "github.com/firebase/genkit/go/genkit"
    "github.com/firebase/genkit/go/plugins/googlegenai"
    "github.com/pgvector/pgvector-go"
)

type EmbeddingService struct {
    genkit        *genkit.Genkit
    config        *config.EmbeddingConfig
    embedders     map[string]ai.Embedder
    cache         *EmbeddingCache
    logger        *logrus.Logger
    mutex         sync.RWMutex
}

type EmbeddingResult struct {
    Text       string
    Embedding  []float32
    Dimensions int
    Model      string
    Cached     bool
    Duration   time.Duration
}

type EmbeddingCache struct {
    cache map[string]*EmbeddingResult
    mutex sync.RWMutex
    ttl   time.Duration
}

func NewEmbeddingService(genkit *genkit.Genkit, config *config.EmbeddingConfig, logger *logrus.Logger) *EmbeddingService {
    service := &EmbeddingService{
        genkit:    genkit,
        config:    config,
        embedders: make(map[string]ai.Embedder),
        cache:     NewEmbeddingCache(time.Duration(config.CacheTTL) * time.Second),
        logger:    logger,
    }
    
    // Initialize embedders for different models
    service.initializeEmbedders()
    
    return service
}

func (es *EmbeddingService) initializeEmbedders() {
    // Initialize Google AI embedders
    for modelName, modelConfig := range ModelConfigs {
        embedder := googlegenai.GoogleAIEmbedder(es.genkit, modelName)
        if embedder != nil {
            es.embedders[modelName] = embedder
            es.logger.Infof("Initialized embedder: %s (%d dimensions)", modelName, modelConfig.Dimensions)
        } else {
            es.logger.Warnf("Failed to initialize embedder: %s", modelName)
        }
    }
}

func (es *EmbeddingService) GenerateEmbedding(ctx context.Context, text, modelName string) (*EmbeddingResult, error) {
    startTime := time.Now()
    
    // Check cache first
    if es.config.CacheEnabled {
        if cached := es.cache.Get(text, modelName); cached != nil {
            return cached, nil
        }
    }
    
    // Get embedder
    embedder, exists := es.embedders[modelName]
    if !exists {
        return nil, fmt.Errorf("embedder not found: %s", modelName)
    }
    
    // Generate embedding
    result, err := genkit.Embed(ctx, es.genkit,
        ai.WithEmbedder(embedder),
        ai.WithDocs(ai.NewTextPart(text)))
    if err != nil {
        return nil, fmt.Errorf("failed to generate embedding: %w", err)
    }
    
    if len(result.Embeddings) == 0 {
        return nil, fmt.Errorf("no embeddings generated")
    }
    
    embedding := result.Embeddings[0].Embedding
    dimensions := len(embedding)
    
    embeddingResult := &EmbeddingResult{
        Text:       text,
        Embedding:  embedding,
        Dimensions: dimensions,
        Model:      modelName,
        Cached:     false,
        Duration:   time.Since(startTime),
    }
    
    // Cache result
    if es.config.CacheEnabled {
        es.cache.Set(text, modelName, embeddingResult)
    }
    
    es.logger.Debugf("Generated embedding",
        "text_length", len(text),
        "model", modelName,
        "dimensions", dimensions,
        "duration", embeddingResult.Duration,
    )
    
    return embeddingResult, nil
}

func (es *EmbeddingService) GenerateBatchEmbeddings(ctx context.Context, texts []string, modelName string) ([]*EmbeddingResult, error) {
    startTime := time.Now()
    
    // Check cache for all texts
    var uncachedTexts []string
    var uncachedIndices []int
    var results []*EmbeddingResult
    
    if es.config.CacheEnabled {
        for i, text := range texts {
            if cached := es.cache.Get(text, modelName); cached != nil {
                results = append(results, cached)
            } else {
                uncachedTexts = append(uncachedTexts, text)
                uncachedIndices = append(uncachedIndices, i)
            }
        }
    } else {
        uncachedTexts = texts
        for i := range texts {
            uncachedIndices = append(uncachedIndices, i)
        }
    }
    
    // Generate embeddings for uncached texts
    if len(uncachedTexts) > 0 {
        embedder, exists := es.embedders[modelName]
        if !exists {
            return nil, fmt.Errorf("embedder not found: %s", modelName)
        }
        
        // Process in batches
        batchSize := es.getBatchSize(modelName)
        for i := 0; i < len(uncachedTexts); i += batchSize {
            end := i + batchSize
            if end > len(uncachedTexts) {
                end = len(uncachedTexts)
            }
            
            batch := uncachedTexts[i:end]
            batchResults, err := es.generateBatchEmbeddings(ctx, batch, embedder, modelName)
            if err != nil {
                return nil, fmt.Errorf("failed to generate batch embeddings: %w", err)
            }
            
            // Cache results
            if es.config.CacheEnabled {
                for j, result := range batchResults {
                    es.cache.Set(batch[j], modelName, result)
                }
            }
            
            results = append(results, batchResults...)
        }
    }
    
    // Reorder results to match original text order
    orderedResults := make([]*EmbeddingResult, len(texts))
    resultIndex := 0
    
    for i, text := range texts {
        if es.config.CacheEnabled && es.cache.Get(text, modelName) != nil {
            // Find cached result
            for j, result := range results {
                if result.Text == text {
                    orderedResults[i] = result
                    results = append(results[:j], results[j+1:]...)
                    break
                }
            }
        } else {
            orderedResults[i] = results[resultIndex]
            resultIndex++
        }
    }
    
    es.logger.Infof("Generated batch embeddings",
        "total_texts", len(texts),
        "cached", len(texts)-len(uncachedTexts),
        "generated", len(uncachedTexts),
        "model", modelName,
        "duration", time.Since(startTime),
    )
    
    return orderedResults, nil
}

func (es *EmbeddingService) generateBatchEmbeddings(ctx context.Context, texts []string, embedder ai.Embedder, modelName string) ([]*EmbeddingResult, error) {
    // Convert texts to documents
    docs := make([]*ai.Document, len(texts))
    for i, text := range texts {
        docs[i] = ai.NewDocument(ai.NewTextPart(text))
    }
    
    // Generate embeddings
    result, err := genkit.Embed(ctx, es.genkit,
        ai.WithEmbedder(embedder),
        ai.WithDocs(docs...))
    if err != nil {
        return nil, err
    }
    
    // Convert to EmbeddingResult
    var results []*EmbeddingResult
    for i, embedding := range result.Embeddings {
        results = append(results, &EmbeddingResult{
            Text:       texts[i],
            Embedding:  embedding.Embedding,
            Dimensions: len(embedding.Embedding),
            Model:      modelName,
            Cached:     false,
            Duration:   0, // Will be set by caller
        })
    }
    
    return results, nil
}

func (es *EmbeddingService) getBatchSize(modelName string) int {
    if config, exists := ModelConfigs[modelName]; exists {
        return config.BatchSize
    }
    return 50 // Default batch size
}
```

### **4. Vector Database Operations**

#### **Enhanced Vector Search**
```go
// internal/database/vector_search.go
package database

import (
    "context"
    "fmt"
    "strings"
    "time"
    "q-maw/internal/embeddings"
    "q-maw/internal/models"
    "github.com/firebase/genkit/go/ai"
    "github.com/firebase/genkit/go/core/logger"
    "github.com/pgvector/pgvector-go"
)

type VectorSearchService struct {
    db              *Database
    embeddingService *embeddings.EmbeddingService
    logger          *logrus.Logger
}

func NewVectorSearchService(db *Database, embeddingService *embeddings.EmbeddingService, logger *logrus.Logger) *VectorSearchService {
    return &VectorSearchService{
        db:              db,
        embeddingService: embeddingService,
        logger:          logger,
    }
}

// SemanticSearch performs semantic search with multiple vector dimensions
func (vs *VectorSearchService) SemanticSearch(ctx context.Context, query string, userID, sessionID, chatID string, options *SearchOptions) (*SearchResults, error) {
    startTime := time.Now()
    
    // Build enhanced query with context
    enhancedQuery, err := vs.buildEnhancedQuery(ctx, query, userID, sessionID, chatID)
    if err != nil {
        return nil, fmt.Errorf("failed to build enhanced query: %w", err)
    }
    
    // Generate embeddings for different models
    embeddings, err := vs.generateQueryEmbeddings(ctx, enhancedQuery, options.Models)
    if err != nil {
        return nil, fmt.Errorf("failed to generate query embeddings: %w", err)
    }
    
    // Perform vector search
    results, err := vs.performVectorSearch(ctx, embeddings, options)
    if err != nil {
        return nil, fmt.Errorf("failed to perform vector search: %w", err)
    }
    
    // Apply post-processing
    processedResults, err := vs.postProcessResults(ctx, results, userID, sessionID, options)
    if err != nil {
        return nil, fmt.Errorf("failed to post-process results: %w", err)
    }
    
    vs.logger.Infof("Semantic search completed",
        "query_length", len(query),
        "enhanced_query_length", len(enhancedQuery),
        "models_used", len(options.Models),
        "results_count", len(processedResults.Documents),
        "duration", time.Since(startTime),
    )
    
    return processedResults, nil
}

func (vs *VectorSearchService) buildEnhancedQuery(ctx context.Context, query, userID, sessionID, chatID string) (string, error) {
    // Get user preferences
    user, err := vs.db.GetUserByID(ctx, userID)
    if err != nil {
        return query, err
    }
    
    // Get chat history
    history, err := vs.db.GetChatHistory(ctx, chatID, 10)
    if err != nil {
        return query, err
    }
    
    // Get context memory
    memory, err := vs.db.GetContextMemory(ctx, userID, sessionID)
    if err != nil {
        return query, err
    }
    
    // Build enhanced query
    var parts []string
    parts = append(parts, query)
    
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
            if mem.ImportanceScore > 0.7 {
                memoryContext = append(memoryContext, fmt.Sprintf("%s: %v", mem.Key, mem.Value))
            }
        }
        if len(memoryContext) > 0 {
            parts = append(parts, fmt.Sprintf("Relevant context: %s", strings.Join(memoryContext, " | ")))
        }
    }
    
    return strings.Join(parts, ". "), nil
}

func (vs *VectorSearchService) generateQueryEmbeddings(ctx context.Context, query string, models []string) (map[string]*embeddings.EmbeddingResult, error) {
    embeddings := make(map[string]*embeddings.EmbeddingResult)
    
    for _, model := range models {
        result, err := vs.embeddingService.GenerateEmbedding(ctx, query, model)
        if err != nil {
            vs.logger.Warnf("Failed to generate embedding for model %s: %v", model, err)
            continue
        }
        embeddings[model] = result
    }
    
    return embeddings, nil
}

func (vs *VectorSearchService) performVectorSearch(ctx context.Context, queryEmbeddings map[string]*embeddings.EmbeddingResult, options *SearchOptions) (*SearchResults, error) {
    var allResults []*SearchResult
    
    // Search using different vector dimensions
    for model, embedding := range queryEmbeddings {
        results, err := vs.searchWithModel(ctx, embedding, model, options)
        if err != nil {
            vs.logger.Warnf("Failed to search with model %s: %v", model, err)
            continue
        }
        allResults = append(allResults, results...)
    }
    
    // Merge and deduplicate results
    mergedResults := vs.mergeResults(allResults, options.MaxResults)
    
    return &SearchResults{
        Documents: mergedResults,
        Total:     len(mergedResults),
        Models:    queryEmbeddings,
    }, nil
}

func (vs *VectorSearchService) searchWithModel(ctx context.Context, embedding *embeddings.EmbeddingResult, model string, options *SearchOptions) ([]*SearchResult, error) {
    var query string
    var args []interface{}
    
    // Determine which vector column to search based on model
    switch model {
    case embeddings.GoogleTextEmbeddingV1:
        query = `
            SELECT show_id, season_number, episode_id, chunk, chunk_type, metadata,
                   embedding_768 <#> $1 as distance
            FROM embeddings
            WHERE embedding_768 IS NOT NULL
            ORDER BY embedding_768 <#> $1
            LIMIT $2
        `
        args = []interface{}{pgvector.NewVector(embedding.Embedding), options.MaxResults}
    case embeddings.GoogleTextEmbeddingV2:
        query = `
            SELECT show_id, season_number, episode_id, chunk, chunk_type, metadata,
                   embedding_1536 <#> $1 as distance
            FROM embeddings
            WHERE embedding_1536 IS NOT NULL
            ORDER BY embedding_1536 <#> $1
            LIMIT $2
        `
        args = []interface{}{pgvector.NewVector(embedding.Embedding), options.MaxResults}
    case embeddings.GoogleTextEmbeddingV3:
        query = `
            SELECT show_id, season_number, episode_id, chunk, chunk_type, metadata,
                   embedding_3072 <#> $1 as distance
            FROM embeddings
            WHERE embedding_3072 IS NOT NULL
            ORDER BY embedding_3072 <#> $1
            LIMIT $2
        `
        args = []interface{}{pgvector.NewVector(embedding.Embedding), options.MaxResults}
    default:
        return nil, fmt.Errorf("unsupported model: %s", model)
    }
    
    rows, err := vs.db.db.QueryContext(ctx, query, args...)
    if err != nil {
        return nil, err
    }
    defer rows.Close()
    
    var results []*SearchResult
    for rows.Next() {
        var result SearchResult
        var metadataJSON []byte
        
        err := rows.Scan(
            &result.ShowID, &result.SeasonNumber, &result.EpisodeID,
            &result.Chunk, &result.ChunkType, &metadataJSON, &result.Distance,
        )
        if err != nil {
            return nil, err
        }
        
        if err := json.Unmarshal(metadataJSON, &result.Metadata); err != nil {
            return nil, err
        }
        
        result.Model = model
        result.Similarity = 1 - result.Distance // Convert distance to similarity
        results = append(results, &result)
    }
    
    return results, nil
}

func (vs *VectorSearchService) mergeResults(results []*SearchResult, maxResults int) []*SearchResult {
    // Create a map to deduplicate by content
    seen := make(map[string]*SearchResult)
    
    for _, result := range results {
        key := fmt.Sprintf("%s_%d_%d_%s", result.ShowID, result.SeasonNumber, result.EpisodeID, result.Chunk)
        
        if existing, exists := seen[key]; exists {
            // Keep the result with higher similarity
            if result.Similarity > existing.Similarity {
                seen[key] = result
            }
        } else {
            seen[key] = result
        }
    }
    
    // Convert map to slice and sort by similarity
    var mergedResults []*SearchResult
    for _, result := range seen {
        mergedResults = append(mergedResults, result)
    }
    
    // Sort by similarity (descending)
    sort.Slice(mergedResults, func(i, j int) bool {
        return mergedResults[i].Similarity > mergedResults[j].Similarity
    })
    
    // Limit results
    if len(mergedResults) > maxResults {
        mergedResults = mergedResults[:maxResults]
    }
    
    return mergedResults
}

func (vs *VectorSearchService) postProcessResults(ctx context.Context, results *SearchResults, userID, sessionID string, options *SearchOptions) (*SearchResults, error) {
    // Apply user-specific filtering
    if options.FilterByUser {
        filteredDocs, err := vs.filterByUserPreferences(ctx, results.Documents, userID)
        if err != nil {
            return nil, err
        }
        results.Documents = filteredDocs
    }
    
    // Apply relevance scoring
    if options.ScoreRelevance {
        scoredDocs, err := vs.scoreRelevance(ctx, results.Documents, userID, sessionID)
        if err != nil {
            return nil, err
        }
        results.Documents = scoredDocs
    }
    
    // Store search context for future use
    if options.StoreContext {
        err := vs.storeSearchContext(ctx, userID, sessionID, results)
        if err != nil {
            vs.logger.Warnf("Failed to store search context: %v", err)
        }
    }
    
    return results, nil
}
```

### **5. Performance Optimization**

#### **Vector Index Optimization**
```sql
-- Optimize vector indexes for different use cases
-- For high-dimensional vectors (3072), use more lists
CREATE INDEX CONCURRENTLY idx_embeddings_3072_optimized 
ON embeddings USING ivfflat (embedding_3072 vector_cosine_ops) 
WITH (lists = 200);

-- For medium-dimensional vectors (1536), use balanced lists
CREATE INDEX CONCURRENTLY idx_embeddings_1536_optimized 
ON embeddings USING ivfflat (embedding_1536 vector_cosine_ops) 
WITH (lists = 100);

-- For low-dimensional vectors (768), use fewer lists
CREATE INDEX CONCURRENTLY idx_embeddings_768_optimized 
ON embeddings USING ivfflat (embedding_768 vector_cosine_ops) 
WITH (lists = 50);

-- Partial indexes for active content only
CREATE INDEX CONCURRENTLY idx_embeddings_active_768 
ON embeddings USING ivfflat (embedding_768 vector_cosine_ops) 
WITH (lists = 50)
WHERE created_at > NOW() - INTERVAL '30 days';

-- Composite indexes for common queries
CREATE INDEX CONCURRENTLY idx_embeddings_show_chunk 
ON embeddings(show_id, chunk_type) 
INCLUDE (embedding_768, embedding_1536, embedding_3072);
```

#### **Caching Strategy**
```go
// internal/embeddings/cache.go
package embeddings

import (
    "sync"
    "time"
)

type EmbeddingCache struct {
    cache map[string]*EmbeddingResult
    mutex sync.RWMutex
    ttl   time.Duration
}

func NewEmbeddingCache(ttl time.Duration) *EmbeddingCache {
    cache := &EmbeddingCache{
        cache: make(map[string]*EmbeddingResult),
        ttl:   ttl,
    }
    
    // Start cleanup goroutine
    go cache.cleanup()
    
    return cache
}

func (ec *EmbeddingCache) Get(text, model string) *EmbeddingResult {
    ec.mutex.RLock()
    defer ec.mutex.RUnlock()
    
    key := ec.generateKey(text, model)
    result, exists := ec.cache[key]
    
    if !exists {
        return nil
    }
    
    // Check if expired
    if time.Since(result.CreatedAt) > ec.ttl {
        return nil
    }
    
    return result
}

func (ec *EmbeddingCache) Set(text, model string, result *EmbeddingResult) {
    ec.mutex.Lock()
    defer ec.mutex.Unlock()
    
    key := ec.generateKey(text, model)
    result.Cached = true
    ec.cache[key] = result
}

func (ec *EmbeddingCache) generateKey(text, model string) string {
    return fmt.Sprintf("%s:%s", model, text)
}

func (ec *EmbeddingCache) cleanup() {
    ticker := time.NewTicker(5 * time.Minute)
    defer ticker.Stop()
    
    for range ticker.C {
        ec.mutex.Lock()
        now := time.Now()
        for key, result := range ec.cache {
            if now.Sub(result.CreatedAt) > ec.ttl {
                delete(ec.cache, key)
            }
        }
        ec.mutex.Unlock()
    }
}
```

### **6. Batch Processing for Performance**

#### **Batch Embedding Generation**
```go
// internal/embeddings/batch_processor.go
package embeddings

import (
    "context"
    "sync"
    "time"
    "github.com/firebase/genkit/go/core/logger"
)

type BatchProcessor struct {
    embeddingService *EmbeddingService
    batchSize        int
    flushInterval    time.Duration
    pendingTexts     []string
    pendingModels    []string
    mutex            sync.Mutex
    logger           *logrus.Logger
}

func NewBatchProcessor(embeddingService *EmbeddingService, batchSize int, flushInterval time.Duration, logger *logrus.Logger) *BatchProcessor {
    bp := &BatchProcessor{
        embeddingService: embeddingService,
        batchSize:        batchSize,
        flushInterval:    flushInterval,
        pendingTexts:     make([]string, 0, batchSize),
        pendingModels:    make([]string, 0, batchSize),
        logger:           logger,
    }
    
    // Start batch processing goroutine
    go bp.processBatches()
    
    return bp
}

func (bp *BatchProcessor) AddText(text, model string) {
    bp.mutex.Lock()
    defer bp.mutex.Unlock()
    
    bp.pendingTexts = append(bp.pendingTexts, text)
    bp.pendingModels = append(bp.pendingModels, model)
    
    // Flush if batch is full
    if len(bp.pendingTexts) >= bp.batchSize {
        go bp.flushBatch()
    }
}

func (bp *BatchProcessor) processBatches() {
    ticker := time.NewTicker(bp.flushInterval)
    defer ticker.Stop()
    
    for range ticker.C {
        bp.mutex.Lock()
        if len(bp.pendingTexts) > 0 {
            go bp.flushBatch()
        }
        bp.mutex.Unlock()
    }
}

func (bp *BatchProcessor) flushBatch() {
    bp.mutex.Lock()
    defer bp.mutex.Unlock()
    
    if len(bp.pendingTexts) == 0 {
        return
    }
    
    // Process batch
    texts := make([]string, len(bp.pendingTexts))
    models := make([]string, len(bp.pendingModels))
    copy(texts, bp.pendingTexts)
    copy(models, bp.pendingModels)
    
    // Clear pending
    bp.pendingTexts = bp.pendingTexts[:0]
    bp.pendingModels = bp.pendingModels[:0]
    
    bp.mutex.Unlock()
    
    // Generate embeddings
    ctx := context.Background()
    results, err := bp.embeddingService.GenerateBatchEmbeddings(ctx, texts, models[0]) // Use first model for batch
    if err != nil {
        bp.logger.Errorf("Failed to generate batch embeddings: %v", err)
        return
    }
    
    bp.logger.Infof("Processed batch embeddings",
        "count", len(results),
        "duration", time.Since(time.Now()),
    )
}
```

## 📊 **Performance Metrics and Monitoring**

### **1. Performance Targets**
- **Embedding Generation**: < 100ms per text
- **Vector Search**: < 50ms per query
- **Batch Processing**: 1000+ texts per minute
- **Cache Hit Rate**: > 80%
- **Memory Usage**: < 500MB for embeddings

### **2. Monitoring Queries**
```sql
-- Monitor vector index usage
SELECT 
    schemaname,
    tablename,
    indexname,
    idx_scan,
    idx_tup_read,
    idx_tup_fetch
FROM pg_stat_user_indexes
WHERE indexname LIKE '%embedding%'
ORDER BY idx_scan DESC;

-- Monitor embedding table size
SELECT 
    schemaname,
    tablename,
    pg_size_pretty(pg_total_relation_size(schemaname||'.'||tablename)) as size
FROM pg_tables
WHERE tablename LIKE '%embedding%';

-- Monitor query performance
SELECT 
    query,
    mean_time,
    calls,
    total_time
FROM pg_stat_statements
WHERE query LIKE '%embedding%'
ORDER BY mean_time DESC
LIMIT 10;
```

## 🚀 **Benefits of This Embedding System**

### **1. Multi-Dimensional Support**
- **768 dimensions** - Fast, good for simple queries
- **1536 dimensions** - Balanced performance and accuracy
- **3072 dimensions** - High accuracy for complex queries

### **2. Performance Optimization**
- **Batch Processing** - Efficient bulk operations
- **Caching** - Reduce redundant API calls
- **Index Optimization** - Fast vector searches
- **Connection Pooling** - Efficient database usage

### **3. Context Awareness**
- **User Preferences** - Personalized search results
- **Chat History** - Conversation context
- **Context Memory** - Long-term memory
- **Semantic Search** - Meaning-based matching

### **4. Scalability**
- **Horizontal Scaling** - Multiple embedding models
- **Vertical Scaling** - Optimized indexes
- **Caching** - Reduced computational load
- **Batch Processing** - Efficient resource usage

This embedding system provides a robust foundation for semantic search with multidimensional numeric vectors while maintaining high performance for Q-MAW's AI Agent Pattern! 🚀
