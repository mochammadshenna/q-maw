# Embedding Implementation Plan - Q-MAW

## 🎯 **Implementation Overview**

This document provides a step-by-step implementation plan for integrating embedding models with the database vector system for semantic search and multidimensional numeric vectors in Q-MAW.

## 📋 **Implementation Phases**

### **Phase 1: Embedding Service Setup (Week 1)**

#### **1.1 Create Embedding Service Structure**

```bash
# Create embedding service directory
mkdir -p internal/embeddings
touch internal/embeddings/service.go
touch internal/embeddings/cache.go
touch internal/embeddings/batch_processor.go
touch internal/embeddings/config.go
touch internal/embeddings/models.go
```

#### **1.2 Embedding Configuration**

```go
// internal/embeddings/config.go
package embeddings

import (
    "time"
)

type Config struct {
    Models           map[string]ModelConfig `json:"models"`
    DefaultModel     string                 `json:"default_model"`
    CacheEnabled     bool                   `json:"cache_enabled"`
    CacheTTL         time.Duration          `json:"cache_ttl"`
    BatchSize        int                    `json:"batch_size"`
    MaxConcurrency   int                    `json:"max_concurrency"`
    RetryAttempts    int                    `json:"retry_attempts"`
    RetryDelay       time.Duration          `json:"retry_delay"`
}

type ModelConfig struct {
    Name        string  `json:"name"`
    Dimensions  int     `json:"dimensions"`
    MaxTokens   int     `json:"max_tokens"`
    BatchSize   int     `json:"batch_size"`
    CostPer1K   float64 `json:"cost_per_1k_tokens"`
    Enabled     bool    `json:"enabled"`
}

// Default configuration
var DefaultConfig = Config{
    Models: map[string]ModelConfig{
        "text-embedding-004": {
            Name:       "text-embedding-004",
            Dimensions: 768,
            MaxTokens:  2048,
            BatchSize:  100,
            CostPer1K:  0.0001,
            Enabled:    true,
        },
        "text-embedding-3-small": {
            Name:       "text-embedding-3-small",
            Dimensions: 1536,
            MaxTokens:  8192,
            BatchSize:  50,
            CostPer1K:  0.00002,
            Enabled:    true,
        },
        "text-embedding-3-large": {
            Name:       "text-embedding-3-large",
            Dimensions: 3072,
            MaxTokens:  8192,
            BatchSize:  25,
            CostPer1K:  0.00013,
            Enabled:    true,
        },
    },
    DefaultModel:   "text-embedding-3-small",
    CacheEnabled:   true,
    CacheTTL:       1 * time.Hour,
    BatchSize:      50,
    MaxConcurrency: 10,
    RetryAttempts:  3,
    RetryDelay:     1 * time.Second,
}
```

#### **1.3 Embedding Models**

```go
// internal/embeddings/models.go
package embeddings

import (
    "time"
)

type EmbeddingResult struct {
    ID          string    `json:"id"`
    Text        string    `json:"text"`
    Embedding   []float32 `json:"embedding"`
    Dimensions  int       `json:"dimensions"`
    Model       string    `json:"model"`
    Tokens      int       `json:"tokens"`
    Cached      bool      `json:"cached"`
    Duration    time.Duration `json:"duration"`
    CreatedAt   time.Time `json:"created_at"`
    Cost        float64   `json:"cost"`
}

type BatchEmbeddingRequest struct {
    Texts       []string `json:"texts"`
    Model       string   `json:"model"`
    BatchID     string   `json:"batch_id"`
    Priority    int      `json:"priority"`
    CallbackURL string   `json:"callback_url"`
}

type BatchEmbeddingResponse struct {
    BatchID     string             `json:"batch_id"`
    Results     []*EmbeddingResult `json:"results"`
    TotalTokens int                `json:"total_tokens"`
    TotalCost   float64            `json:"total_cost"`
    Duration    time.Duration      `json:"duration"`
    Status      string             `json:"status"`
}

type SearchOptions struct {
    Models           []string  `json:"models"`
    MaxResults       int       `json:"max_results"`
    SimilarityThreshold float64 `json:"similarity_threshold"`
    FilterByUser     bool      `json:"filter_by_user"`
    ScoreRelevance   bool      `json:"score_relevance"`
    StoreContext     bool      `json:"store_context"`
    IncludeMetadata  bool      `json:"include_metadata"`
}

type SearchResult struct {
    ID           string                 `json:"id"`
    ShowID       string                 `json:"show_id"`
    SeasonNumber int                    `json:"season_number"`
    EpisodeID    int                    `json:"episode_id"`
    Chunk        string                 `json:"chunk"`
    ChunkType    string                 `json:"chunk_type"`
    Metadata     map[string]interface{} `json:"metadata"`
    Similarity   float64                `json:"similarity"`
    Distance     float64                `json:"distance"`
    Model        string                 `json:"model"`
    Score        float64                `json:"score"`
}

type SearchResults struct {
    Documents []*SearchResult `json:"documents"`
    Total     int             `json:"total"`
    Models    map[string]*EmbeddingResult `json:"models"`
    Duration  time.Duration   `json:"duration"`
    Query     string          `json:"query"`
}
```

### **Phase 2: Database Schema Enhancement (Week 2)**

#### **2.1 Vector Database Migration**

```sql
-- migrations/003_vector_embeddings.sql
-- Enable pgvector extension
CREATE EXTENSION IF NOT EXISTS vector;

-- Create enhanced embeddings table with multiple vector dimensions
CREATE TABLE embeddings (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    show_id TEXT NOT NULL,
    season_number INTEGER NOT NULL,
    episode_id INTEGER NOT NULL,
    chunk TEXT NOT NULL,
    chunk_type TEXT DEFAULT 'content',
    embedding_768 vector(768),
    embedding_1536 vector(1536),
    embedding_3072 vector(3072),
    metadata JSONB DEFAULT '{}',
    tokens_used INTEGER DEFAULT 0,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW(),
    UNIQUE(show_id, season_number, episode_id, chunk_type)
);

-- Create user-specific embeddings table
CREATE TABLE user_embeddings (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID REFERENCES users(user_id) ON DELETE CASCADE,
    content TEXT NOT NULL,
    content_type TEXT NOT NULL,
    embedding_768 vector(768),
    embedding_1536 vector(1536),
    embedding_3072 vector(3072),
    importance_score FLOAT DEFAULT 0.5,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- Create context embeddings table
CREATE TABLE context_embeddings (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID REFERENCES users(user_id) ON DELETE CASCADE,
    session_id UUID REFERENCES sessions(session_id) ON DELETE CASCADE,
    chat_id UUID REFERENCES chats(chat_id) ON DELETE CASCADE,
    content TEXT NOT NULL,
    content_type TEXT NOT NULL,
    embedding_768 vector(768),
    embedding_1536 vector(1536),
    embedding_3072 vector(3072),
    relevance_score FLOAT DEFAULT 0.5,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- Create embedding cache table
CREATE TABLE embedding_cache (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    text_hash TEXT UNIQUE NOT NULL,
    model TEXT NOT NULL,
    embedding_768 vector(768),
    embedding_1536 vector(1536),
    embedding_3072 vector(3072),
    tokens_used INTEGER DEFAULT 0,
    created_at TIMESTAMP DEFAULT NOW(),
    expires_at TIMESTAMP DEFAULT (NOW() + INTERVAL '1 hour')
);
```

#### **2.2 Vector Indexes**

```sql
-- migrations/004_vector_indexes.sql
-- Vector similarity indexes for different dimensions
CREATE INDEX CONCURRENTLY idx_embeddings_768 
ON embeddings USING ivfflat (embedding_768 vector_cosine_ops) 
WITH (lists = 100);

CREATE INDEX CONCURRENTLY idx_embeddings_1536 
ON embeddings USING ivfflat (embedding_1536 vector_cosine_ops) 
WITH (lists = 100);

CREATE INDEX CONCURRENTLY idx_embeddings_3072 
ON embeddings USING ivfflat (embedding_3072 vector_cosine_ops) 
WITH (lists = 200);

-- User embeddings indexes
CREATE INDEX CONCURRENTLY idx_user_embeddings_768 
ON user_embeddings USING ivfflat (embedding_768 vector_cosine_ops) 
WITH (lists = 50);

CREATE INDEX CONCURRENTLY idx_user_embeddings_1536 
ON user_embeddings USING ivfflat (embedding_1536 vector_cosine_ops) 
WITH (lists = 50);

CREATE INDEX CONCURRENTLY idx_user_embeddings_3072 
ON user_embeddings USING ivfflat (embedding_3072 vector_cosine_ops) 
WITH (lists = 50);

-- Context embeddings indexes
CREATE INDEX CONCURRENTLY idx_context_embeddings_768 
ON context_embeddings USING ivfflat (embedding_768 vector_cosine_ops) 
WITH (lists = 50);

CREATE INDEX CONCURRENTLY idx_context_embeddings_1536 
ON context_embeddings USING ivfflat (embedding_1536 vector_cosine_ops) 
WITH (lists = 50);

CREATE INDEX CONCURRENTLY idx_context_embeddings_3072 
ON context_embeddings USING ivfflat (embedding_3072 vector_cosine_ops) 
WITH (lists = 50);

-- Additional performance indexes
CREATE INDEX CONCURRENTLY idx_embeddings_show_id ON embeddings(show_id);
CREATE INDEX CONCURRENTLY idx_embeddings_chunk_type ON embeddings(chunk_type);
CREATE INDEX CONCURRENTLY idx_embeddings_created_at ON embeddings(created_at);
CREATE INDEX CONCURRENTLY idx_user_embeddings_user_id ON user_embeddings(user_id);
CREATE INDEX CONCURRENTLY idx_user_embeddings_content_type ON user_embeddings(content_type);
CREATE INDEX CONCURRENTLY idx_context_embeddings_user_id ON context_embeddings(user_id);
CREATE INDEX CONCURRENTLY idx_context_embeddings_session_id ON context_embeddings(session_id);
CREATE INDEX CONCURRENTLY idx_context_embeddings_chat_id ON context_embeddings(chat_id);
```

### **Phase 3: Embedding Service Implementation (Week 3)**

#### **3.1 Core Embedding Service**

```go
// internal/embeddings/service.go
package embeddings

import (
    "context"
    "crypto/md5"
    "encoding/hex"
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

type Service struct {
    genkit        *genkit.Genkit
    config        *Config
    embedders     map[string]ai.Embedder
    cache         *Cache
    batchProcessor *BatchProcessor
    logger        *logrus.Logger
    mutex         sync.RWMutex
}

func NewService(genkit *genkit.Genkit, config *Config, logger *logrus.Logger) *Service {
    service := &Service{
        genkit:    genkit,
        config:    config,
        embedders: make(map[string]ai.Embedder),
        cache:     NewCache(config.CacheTTL),
        logger:    logger,
    }
    
    // Initialize embedders
    service.initializeEmbedders()
    
    // Initialize batch processor
    service.batchProcessor = NewBatchProcessor(service, config.BatchSize, 5*time.Second, logger)
    
    return service
}

func (s *Service) initializeEmbedders() {
    for modelName, modelConfig := range s.config.Models {
        if !modelConfig.Enabled {
            continue
        }
        
        embedder := googlegenai.GoogleAIEmbedder(s.genkit, modelName)
        if embedder != nil {
            s.embedders[modelName] = embedder
            s.logger.Infof("Initialized embedder: %s (%d dimensions)", modelName, modelConfig.Dimensions)
        } else {
            s.logger.Warnf("Failed to initialize embedder: %s", modelName)
        }
    }
}

func (s *Service) GenerateEmbedding(ctx context.Context, text, model string) (*EmbeddingResult, error) {
    startTime := time.Now()
    
    // Check cache first
    if s.config.CacheEnabled {
        if cached := s.cache.Get(text, model); cached != nil {
            return cached, nil
        }
    }
    
    // Get embedder
    embedder, exists := s.embedders[model]
    if !exists {
        return nil, fmt.Errorf("embedder not found: %s", model)
    }
    
    // Generate embedding
    result, err := genkit.Embed(ctx, s.genkit,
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
    tokens := s.estimateTokens(text)
    cost := s.calculateCost(tokens, model)
    
    embeddingResult := &EmbeddingResult{
        ID:         s.generateID(text, model),
        Text:       text,
        Embedding:  embedding,
        Dimensions: dimensions,
        Model:      model,
        Tokens:     tokens,
        Cached:     false,
        Duration:   time.Since(startTime),
        CreatedAt:  time.Now(),
        Cost:       cost,
    }
    
    // Cache result
    if s.config.CacheEnabled {
        s.cache.Set(text, model, embeddingResult)
    }
    
    s.logger.Debugf("Generated embedding",
        "text_length", len(text),
        "model", model,
        "dimensions", dimensions,
        "tokens", tokens,
        "cost", cost,
        "duration", embeddingResult.Duration,
    )
    
    return embeddingResult, nil
}

func (s *Service) GenerateBatchEmbeddings(ctx context.Context, texts []string, model string) ([]*EmbeddingResult, error) {
    startTime := time.Now()
    
    // Check cache for all texts
    var uncachedTexts []string
    var uncachedIndices []int
    var results []*EmbeddingResult
    
    if s.config.CacheEnabled {
        for i, text := range texts {
            if cached := s.cache.Get(text, model); cached != nil {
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
        embedder, exists := s.embedders[model]
        if !exists {
            return nil, fmt.Errorf("embedder not found: %s", model)
        }
        
        // Process in batches
        batchSize := s.getBatchSize(model)
        for i := 0; i < len(uncachedTexts); i += batchSize {
            end := i + batchSize
            if end > len(uncachedTexts) {
                end = len(uncachedTexts)
            }
            
            batch := uncachedTexts[i:end]
            batchResults, err := s.generateBatchEmbeddings(ctx, batch, embedder, model)
            if err != nil {
                return nil, fmt.Errorf("failed to generate batch embeddings: %w", err)
            }
            
            // Cache results
            if s.config.CacheEnabled {
                for j, result := range batchResults {
                    s.cache.Set(batch[j], model, result)
                }
            }
            
            results = append(results, batchResults...)
        }
    }
    
    // Reorder results to match original text order
    orderedResults := make([]*EmbeddingResult, len(texts))
    resultIndex := 0
    
    for i, text := range texts {
        if s.config.CacheEnabled && s.cache.Get(text, model) != nil {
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
    
    s.logger.Infof("Generated batch embeddings",
        "total_texts", len(texts),
        "cached", len(texts)-len(uncachedTexts),
        "generated", len(uncachedTexts),
        "model", model,
        "duration", time.Since(startTime),
    )
    
    return orderedResults, nil
}

func (s *Service) generateBatchEmbeddings(ctx context.Context, texts []string, embedder ai.Embedder, model string) ([]*EmbeddingResult, error) {
    // Convert texts to documents
    docs := make([]*ai.Document, len(texts))
    for i, text := range texts {
        docs[i] = ai.NewDocument(ai.NewTextPart(text))
    }
    
    // Generate embeddings
    result, err := genkit.Embed(ctx, s.genkit,
        ai.WithEmbedder(embedder),
        ai.WithDocs(docs...))
    if err != nil {
        return nil, err
    }
    
    // Convert to EmbeddingResult
    var results []*EmbeddingResult
    for i, embedding := range result.Embeddings {
        tokens := s.estimateTokens(texts[i])
        cost := s.calculateCost(tokens, model)
        
        results = append(results, &EmbeddingResult{
            ID:         s.generateID(texts[i], model),
            Text:       texts[i],
            Embedding:  embedding.Embedding,
            Dimensions: len(embedding.Embedding),
            Model:      model,
            Tokens:     tokens,
            Cached:     false,
            Duration:   0, // Will be set by caller
            CreatedAt:  time.Now(),
            Cost:       cost,
        })
    }
    
    return results, nil
}

func (s *Service) generateID(text, model string) string {
    hash := md5.Sum([]byte(text + model))
    return hex.EncodeToString(hash[:])
}

func (s *Service) estimateTokens(text string) int {
    // Simple token estimation (roughly 4 characters per token)
    return len(text) / 4
}

func (s *Service) calculateCost(tokens int, model string) float64 {
    if config, exists := s.config.Models[model]; exists {
        return float64(tokens) / 1000 * config.CostPer1K
    }
    return 0
}

func (s *Service) getBatchSize(model string) int {
    if config, exists := s.config.Models[model]; exists {
        return config.BatchSize
    }
    return 50 // Default batch size
}
```

#### **3.2 Embedding Cache**

```go
// internal/embeddings/cache.go
package embeddings

import (
    "fmt"
    "sync"
    "time"
)

type Cache struct {
    cache map[string]*EmbeddingResult
    mutex sync.RWMutex
    ttl   time.Duration
}

func NewCache(ttl time.Duration) *Cache {
    cache := &Cache{
        cache: make(map[string]*EmbeddingResult),
        ttl:   ttl,
    }
    
    // Start cleanup goroutine
    go cache.cleanup()
    
    return cache
}

func (c *Cache) Get(text, model string) *EmbeddingResult {
    c.mutex.RLock()
    defer c.mutex.RUnlock()
    
    key := c.generateKey(text, model)
    result, exists := c.cache[key]
    
    if !exists {
        return nil
    }
    
    // Check if expired
    if time.Since(result.CreatedAt) > c.ttl {
        return nil
    }
    
    return result
}

func (c *Cache) Set(text, model string, result *EmbeddingResult) {
    c.mutex.Lock()
    defer c.mutex.Unlock()
    
    key := c.generateKey(text, model)
    result.Cached = true
    c.cache[key] = result
}

func (c *Cache) generateKey(text, model string) string {
    return fmt.Sprintf("%s:%s", model, text)
}

func (c *Cache) cleanup() {
    ticker := time.NewTicker(5 * time.Minute)
    defer ticker.Stop()
    
    for range ticker.C {
        c.mutex.Lock()
        now := time.Now()
        for key, result := range c.cache {
            if now.Sub(result.CreatedAt) > c.ttl {
                delete(c.cache, key)
            }
        }
        c.mutex.Unlock()
    }
}

func (c *Cache) Stats() map[string]interface{} {
    c.mutex.RLock()
    defer c.mutex.RUnlock()
    
    return map[string]interface{}{
        "total_entries": len(c.cache),
        "ttl_seconds":   c.ttl.Seconds(),
    }
}
```

### **Phase 4: Vector Search Implementation (Week 4)**

#### **4.1 Vector Search Service**

```go
// internal/database/vector_search.go
package database

import (
    "context"
    "fmt"
    "sort"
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
    embeddingService *embeddings.Service
    logger          *logrus.Logger
}

func NewVectorSearchService(db *Database, embeddingService *embeddings.Service, logger *logrus.Logger) *VectorSearchService {
    return &VectorSearchService{
        db:              db,
        embeddingService: embeddingService,
        logger:          logger,
    }
}

func (vs *VectorSearchService) SemanticSearch(ctx context.Context, query string, userID, sessionID, chatID string, options *embeddings.SearchOptions) (*embeddings.SearchResults, error) {
    startTime := time.Now()
    
    // Build enhanced query with context
    enhancedQuery, err := vs.buildEnhancedQuery(ctx, query, userID, sessionID, chatID)
    if err != nil {
        return nil, fmt.Errorf("failed to build enhanced query: %w", err)
    }
    
    // Generate embeddings for different models
    queryEmbeddings, err := vs.generateQueryEmbeddings(ctx, enhancedQuery, options.Models)
    if err != nil {
        return nil, fmt.Errorf("failed to generate query embeddings: %w", err)
    }
    
    // Perform vector search
    results, err := vs.performVectorSearch(ctx, queryEmbeddings, options)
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
    queryEmbeddings := make(map[string]*embeddings.EmbeddingResult)
    
    for _, model := range models {
        result, err := vs.embeddingService.GenerateEmbedding(ctx, query, model)
        if err != nil {
            vs.logger.Warnf("Failed to generate embedding for model %s: %v", model, err)
            continue
        }
        queryEmbeddings[model] = result
    }
    
    return queryEmbeddings, nil
}

func (vs *VectorSearchService) performVectorSearch(ctx context.Context, queryEmbeddings map[string]*embeddings.EmbeddingResult, options *embeddings.SearchOptions) (*embeddings.SearchResults, error) {
    var allResults []*embeddings.SearchResult
    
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
    
    return &embeddings.SearchResults{
        Documents: mergedResults,
        Total:     len(mergedResults),
        Models:    queryEmbeddings,
        Duration:  time.Since(time.Now()),
        Query:     queryEmbeddings[options.Models[0]].Text,
    }, nil
}

func (vs *VectorSearchService) searchWithModel(ctx context.Context, embedding *embeddings.EmbeddingResult, model string, options *embeddings.SearchOptions) ([]*embeddings.SearchResult, error) {
    var query string
    var args []interface{}
    
    // Determine which vector column to search based on model
    switch model {
    case "text-embedding-004":
        query = `
            SELECT show_id, season_number, episode_id, chunk, chunk_type, metadata,
                   embedding_768 <#> $1 as distance
            FROM embeddings
            WHERE embedding_768 IS NOT NULL
            ORDER BY embedding_768 <#> $1
            LIMIT $2
        `
        args = []interface{}{pgvector.NewVector(embedding.Embedding), options.MaxResults}
    case "text-embedding-3-small":
        query = `
            SELECT show_id, season_number, episode_id, chunk, chunk_type, metadata,
                   embedding_1536 <#> $1 as distance
            FROM embeddings
            WHERE embedding_1536 IS NOT NULL
            ORDER BY embedding_1536 <#> $1
            LIMIT $2
        `
        args = []interface{}{pgvector.NewVector(embedding.Embedding), options.MaxResults}
    case "text-embedding-3-large":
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
    
    var results []*embeddings.SearchResult
    for rows.Next() {
        var result embeddings.SearchResult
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

func (vs *VectorSearchService) mergeResults(results []*embeddings.SearchResult, maxResults int) []*embeddings.SearchResult {
    // Create a map to deduplicate by content
    seen := make(map[string]*embeddings.SearchResult)
    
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
    var mergedResults []*embeddings.SearchResult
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
```

### **Phase 5: Testing and Optimization (Week 5)**

#### **5.1 Unit Tests**

```go
// internal/embeddings/service_test.go
package embeddings

import (
    "context"
    "testing"
    "time"
    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/require"
)

func TestEmbeddingService_GenerateEmbedding(t *testing.T) {
    // Setup test
    service := setupTestEmbeddingService(t)
    defer cleanupTestEmbeddingService(t, service)
    
    text := "What vegetarian options do you have?"
    model := "text-embedding-3-small"
    
    result, err := service.GenerateEmbedding(context.Background(), text, model)
    require.NoError(t, err)
    assert.NotNil(t, result)
    assert.Equal(t, text, result.Text)
    assert.Equal(t, model, result.Model)
    assert.Equal(t, 1536, result.Dimensions)
    assert.NotEmpty(t, result.Embedding)
    assert.Greater(t, result.Tokens, 0)
    assert.Greater(t, result.Cost, 0.0)
}

func TestEmbeddingService_GenerateBatchEmbeddings(t *testing.T) {
    // Setup test
    service := setupTestEmbeddingService(t)
    defer cleanupTestEmbeddingService(t, service)
    
    texts := []string{
        "What vegetarian options do you have?",
        "I'm looking for spicy food",
        "Do you have any gluten-free options?",
    }
    model := "text-embedding-3-small"
    
    results, err := service.GenerateBatchEmbeddings(context.Background(), texts, model)
    require.NoError(t, err)
    assert.Len(t, results, len(texts))
    
    for i, result := range results {
        assert.Equal(t, texts[i], result.Text)
        assert.Equal(t, model, result.Model)
        assert.Equal(t, 1536, result.Dimensions)
        assert.NotEmpty(t, result.Embedding)
    }
}

func TestEmbeddingService_Cache(t *testing.T) {
    // Setup test
    service := setupTestEmbeddingService(t)
    defer cleanupTestEmbeddingService(t, service)
    
    text := "Test text for caching"
    model := "text-embedding-3-small"
    
    // First call - should generate embedding
    result1, err := service.GenerateEmbedding(context.Background(), text, model)
    require.NoError(t, err)
    assert.False(t, result1.Cached)
    
    // Second call - should use cache
    result2, err := service.GenerateEmbedding(context.Background(), text, model)
    require.NoError(t, err)
    assert.True(t, result2.Cached)
    assert.Equal(t, result1.ID, result2.ID)
}
```

#### **5.2 Integration Tests**

```go
// tests/integration/embedding_test.go
package integration

import (
    "context"
    "testing"
    "q-maw/internal/embeddings"
    "q-maw/internal/database"
    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/require"
)

func TestEmbeddingIntegration_CompleteFlow(t *testing.T) {
    // Setup test database
    db := setupTestDatabase(t)
    defer cleanupTestDatabase(t, db)
    
    // Setup embedding service
    embeddingService := setupTestEmbeddingService(t)
    defer cleanupTestEmbeddingService(t, embeddingService)
    
    // Setup vector search service
    vectorSearchService := database.NewVectorSearchService(db, embeddingService, logger)
    
    // Test semantic search
    query := "What vegetarian options do you have?"
    userID := "test_user_123"
    sessionID := "test_session_123"
    chatID := "test_chat_123"
    
    options := &embeddings.SearchOptions{
        Models:           []string{"text-embedding-3-small"},
        MaxResults:       10,
        SimilarityThreshold: 0.7,
        FilterByUser:     true,
        ScoreRelevance:   true,
        StoreContext:     true,
    }
    
    results, err := vectorSearchService.SemanticSearch(
        context.Background(),
        query,
        userID,
        sessionID,
        chatID,
        options,
    )
    
    require.NoError(t, err)
    assert.NotNil(t, results)
    assert.Greater(t, results.Total, 0)
    assert.NotEmpty(t, results.Documents)
    
    // Verify results have similarity scores
    for _, doc := range results.Documents {
        assert.Greater(t, doc.Similarity, 0.0)
        assert.LessOrEqual(t, doc.Similarity, 1.0)
        assert.NotEmpty(t, doc.Chunk)
        assert.NotEmpty(t, doc.ShowID)
    }
}
```

#### **5.3 Performance Tests**

```go
// tests/performance/embedding_test.go
package performance

import (
    "context"
    "testing"
    "time"
    "q-maw/internal/embeddings"
)

func BenchmarkEmbeddingService_GenerateEmbedding(b *testing.B) {
    service := setupBenchmarkEmbeddingService(b)
    defer cleanupBenchmarkEmbeddingService(b, service)
    
    text := "What vegetarian options do you have?"
    model := "text-embedding-3-small"
    
    b.ResetTimer()
    for i := 0; i < b.N; i++ {
        _, err := service.GenerateEmbedding(context.Background(), text, model)
        if err != nil {
            b.Fatal(err)
        }
    }
}

func BenchmarkEmbeddingService_GenerateBatchEmbeddings(b *testing.B) {
    service := setupBenchmarkEmbeddingService(b)
    defer cleanupBenchmarkEmbeddingService(b, service)
    
    texts := make([]string, 100)
    for i := range texts {
        texts[i] = fmt.Sprintf("Test text %d for batch processing", i)
    }
    model := "text-embedding-3-small"
    
    b.ResetTimer()
    for i := 0; i < b.N; i++ {
        _, err := service.GenerateBatchEmbeddings(context.Background(), texts, model)
        if err != nil {
            b.Fatal(err)
        }
    }
}

func BenchmarkVectorSearchService_SemanticSearch(b *testing.B) {
    db := setupBenchmarkDatabase(b)
    defer cleanupBenchmarkDatabase(b, db)
    
    embeddingService := setupBenchmarkEmbeddingService(b)
    defer cleanupBenchmarkEmbeddingService(b, embeddingService)
    
    vectorSearchService := database.NewVectorSearchService(db, embeddingService, logger)
    
    query := "What vegetarian options do you have?"
    userID := "test_user_123"
    sessionID := "test_session_123"
    chatID := "test_chat_123"
    
    options := &embeddings.SearchOptions{
        Models:           []string{"text-embedding-3-small"},
        MaxResults:       10,
        SimilarityThreshold: 0.7,
    }
    
    b.ResetTimer()
    for i := 0; i < b.N; i++ {
        _, err := vectorSearchService.SemanticSearch(
            context.Background(),
            query,
            userID,
            sessionID,
            chatID,
            options,
        )
        if err != nil {
            b.Fatal(err)
        }
    }
}
```

## 🚀 **Deployment Checklist**

### **1. Database Setup**

- [ ] PostgreSQL server running
- [ ] pgvector extension installed
- [ ] Vector tables created
- [ ] Vector indexes created
- [ ] Connection pool configured

### **2. Embedding Service**

- [ ] Google AI API key configured
- [ ] Embedding models initialized
- [ ] Cache system working
- [ ] Batch processor running
- [ ] Error handling implemented

### **3. Performance Optimization**

- [ ] Vector indexes optimized
- [ ] Connection pooling configured
- [ ] Caching enabled
- [ ] Batch processing working
- [ ] Monitoring configured

### **4. Testing**

- [ ] Unit tests passing
- [ ] Integration tests passing
- [ ] Performance tests passing
- [ ] Load tests passing
- [ ] Security tests passing

## 📊 **Performance Targets**

### **Target Metrics**

- **Embedding Generation**: < 100ms per text
- **Vector Search**: < 50ms per query
- **Batch Processing**: 1000+ texts per minute
- **Cache Hit Rate**: > 80%
- **Memory Usage**: < 500MB for embeddings
- **Database Connections**: < 25 concurrent

### **Monitoring Queries**

```sql
-- Monitor embedding generation performance
SELECT 
    model,
    COUNT(*) as total_embeddings,
    AVG(duration_ms) as avg_duration,
    MAX(duration_ms) as max_duration,
    SUM(tokens_used) as total_tokens,
    SUM(cost) as total_cost
FROM embedding_logs
WHERE created_at > NOW() - INTERVAL '1 hour'
GROUP BY model;

-- Monitor vector search performance
SELECT 
    endpoint,
    COUNT(*) as total_searches,
    AVG(response_time_ms) as avg_response_time,
    MAX(response_time_ms) as max_response_time
FROM api_key_usage_logs
WHERE endpoint LIKE '%search%'
AND created_at > NOW() - INTERVAL '1 hour'
GROUP BY endpoint;

-- Monitor cache performance
SELECT 
    COUNT(*) as total_entries,
    COUNT(CASE WHEN created_at > NOW() - INTERVAL '1 hour' THEN 1 END) as recent_entries
FROM embedding_cache;
```

This implementation plan provides a comprehensive roadmap for integrating embedding models with the database vector system for semantic search and multidimensional numeric vectors in Q-MAW! 🚀
