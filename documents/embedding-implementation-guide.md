# Q-MAW Embedding Implementation Guide

## Overview

This guide documents the complete implementation of the multi-model embedding system for Q-MAW, supporting multiple Google Text Embedding models with different vector dimensions for enhanced semantic search and RAG capabilities.

## Architecture

### Multi-Model Embedding Support

The system supports three Google Text Embedding models:

- **text-embedding-004**: 768 dimensions (V1 model)
- **text-embedding-3-small**: 1536 dimensions (V3 small)
- **text-embedding-3-large**: 3072 dimensions (V3 large)

### Database Schema

The enhanced schema includes:

- **embedding_models**: Tracks available embedding models
- **hotel_embeddings**: Hotel information vectors
- **menu_embeddings**: Menu item vectors
- **guest_preference_embeddings**: Guest preference vectors
- **destination_embeddings**: Destination and attraction vectors
- **service_embeddings**: Service and facility vectors

Each table supports multiple vector dimensions with optimized indexes.

## Implementation Components

### 1. EmbeddingService (`internal/database/embedding_service.go`)

Core service for managing embeddings:

```go
type EmbeddingService struct {
    db        *sql.DB
    genkit    *genkit.Genkit
    embedders map[string]ai.Embedder
    config    *config.DatabaseConfig
}
```

**Key Features:**
- Multi-model embedding generation
- Batch processing for efficiency
- Vector similarity search
- Configurable similarity thresholds
- Metadata support for filtering

**Main Methods:**
- `CreateEmbeddings()`: Generate embeddings for content
- `SearchEmbeddings()`: Perform vector similarity search
- `BatchCreateEmbeddings()`: Process multiple items efficiently
- `GetEmbeddingModels()`: List available models

### 2. Enhanced Database (`internal/database/enhanced_database.go`)

Extended database with embedding capabilities:

```go
type EnhancedDatabase struct {
    *Database
    embeddingService *EmbeddingService
}
```

**Key Features:**
- Integration with embedding service
- Specialized retrievers for different content types
- Batch indexing operations
- Context-aware search

**Main Methods:**
- `IndexHotelInformation()`: Index hotel data
- `IndexMenuItems()`: Index menu items
- `IndexGuestPreferences()`: Index guest preferences
- `DefineHotelRetriever()`: Create hotel-specific retriever

### 3. Genkit RAG Service (`internal/database/genkit_rag.go`)

Genkit-compliant RAG implementation:

```go
type GenkitRAGService struct {
    genkit           *genkit.Genkit
    embeddingService *EmbeddingService
    config           *config.DatabaseConfig
}
```

**Key Features:**
- Genkit-compliant retrievers
- Configurable search parameters
- JSON schema validation
- Optimized for AI flows

**Retrievers:**
- `hotel-information`: Hotel data retrieval
- `menu-information`: Menu data retrieval
- `guest-preferences`: Guest preference retrieval
- `destination-information`: Destination data retrieval
- `service-information`: Service data retrieval

### 4. Embedding Flows (`internal/flows/embedding_flows.go`)

AI flows that use the embedding system:

**Available Flows:**
- `hotel-recommendation-rag`: Hotel recommendations with RAG
- `menu-recommendation-rag`: Menu recommendations with RAG
- `destination-recommendation-rag`: Destination recommendations with RAG
- `service-recommendation-rag`: Service recommendations with RAG

## Usage Examples

### 1. Creating Embeddings

```go
// Create embedding service
embeddingService := NewEmbeddingService(db, genkit, config)

// Create embeddings for hotel information
req := &EmbeddingRequest{
    Content:     "Luxury hotel with spa services and fine dining",
    ContentType: "description",
    EntityID:    "hotel-123",
    TableName:   "hotel",
    Metadata: map[string]interface{}{
        "name":    "Grand Hotel",
        "city":    "Paris",
        "country": "France",
    },
}

result, err := embeddingService.CreateEmbeddings(ctx, req)
if err != nil {
    log.Fatal(err)
}
```

### 2. Searching Embeddings

```go
// Search for similar content
searchReq := &SearchRequest{
    Query:       "luxury hotel with spa",
    TableName:   "hotel",
    ContentType: "description",
    ModelName:   "text-embedding-3-small",
    Limit:       10,
    Threshold:   0.7,
}

results, err := embeddingService.SearchEmbeddings(ctx, searchReq)
if err != nil {
    log.Fatal(err)
}

for _, result := range results {
    fmt.Printf("Score: %.3f, Content: %s\n", result.Score, result.Content)
}
```

### 3. Using in AI Flows

```go
// Hotel recommendation with RAG
input := &types.HotelRecommendationInput{
    GuestID: "guest-456",
    Query:   "I want a luxury hotel with spa services",
    City:    "Paris",
    Country: "France",
}

result, err := genkit.CallFlow(ctx, genkit, "hotel-recommendation-rag", input)
if err != nil {
    log.Fatal(err)
}
```

## Configuration

### Environment Variables

```bash
# Database configuration
DATABASE_URL="postgres://localhost/qmaw?sslmode=disable"
DB_EMBEDDER_NAME="text-embedding-3-small"
DB_MAX_RESULTS=10
DB_AUTO_INDEX=true

# AI configuration
AI_EMBEDDER_NAME="text-embedding-3-small"
GEMINI_API_KEY="your-api-key"
```

### Database Setup

1. **Enable Extensions:**
```sql
CREATE EXTENSION IF NOT EXISTS vector;
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
```

2. **Run Schema Migration:**
```bash
psql -d qmaw -f internal/database/embedding_schema.sql
```

3. **Initialize Models:**
```sql
INSERT INTO embedding_models (name, provider, model_name, dimensions, description) VALUES 
    ('text-embedding-004', 'google', 'text-embedding-004', 768, 'Google Text Embedding V1'),
    ('text-embedding-3-small', 'google', 'text-embedding-3-small', 1536, 'Google Text Embedding V3 Small'),
    ('text-embedding-3-large', 'google', 'text-embedding-3-large', 3072, 'Google Text Embedding V3 Large');
```

## Performance Optimization

### 1. Indexing Strategy

- **IVFFlat indexes** for vector similarity search
- **Composite indexes** for common query patterns
- **GIN indexes** for JSONB metadata queries
- **Partial indexes** for filtered searches

### 2. Batch Processing

- Process embeddings in batches of 50-100 items
- Use connection pooling for database operations
- Implement proper error handling and retry logic

### 3. Caching

- Cache frequently accessed embeddings
- Use Redis for distributed caching
- Implement cache invalidation strategies

## Monitoring and Maintenance

### 1. Performance Metrics

- Embedding generation time
- Search query performance
- Index usage statistics
- Memory and CPU utilization

### 2. Data Quality

- Monitor embedding quality
- Track search result relevance
- Implement feedback mechanisms
- Regular data validation

### 3. Maintenance Tasks

- Regular index maintenance
- Data cleanup and archiving
- Model performance evaluation
- Schema updates and migrations

## Best Practices

### 1. Content Preparation

- Clean and normalize text before embedding
- Use appropriate chunking strategies
- Include relevant metadata
- Handle special characters properly

### 2. Search Optimization

- Use appropriate similarity thresholds
- Implement query expansion
- Apply result ranking and filtering
- Monitor search performance

### 3. Error Handling

- Implement proper error handling
- Use circuit breakers for external services
- Log errors with context
- Implement retry mechanisms

### 4. Security

- Validate all inputs
- Implement proper access controls
- Protect sensitive data
- Monitor for abuse

## Troubleshooting

### Common Issues

1. **Embedding Generation Failures**
   - Check API key configuration
   - Verify model availability
   - Monitor rate limits

2. **Search Performance Issues**
   - Check index usage
   - Optimize query patterns
   - Monitor database performance

3. **Memory Issues**
   - Implement batch processing
   - Use connection pooling
   - Monitor memory usage

### Debugging

1. **Enable Debug Logging**
```go
logger.FromContext(ctx).Debug("Embedding search completed",
    "query", searchReq.Query,
    "results_count", len(results),
)
```

2. **Monitor Database Queries**
```sql
EXPLAIN ANALYZE SELECT * FROM hotel_embeddings 
WHERE embedding <#> $1 ORDER BY embedding <#> $1 LIMIT 10;
```

3. **Check Index Usage**
```sql
SELECT schemaname, tablename, indexname, idx_scan, idx_tup_read, idx_tup_fetch
FROM pg_stat_user_indexes
WHERE tablename LIKE '%embeddings%';
```

## Future Enhancements

### 1. Advanced Features

- Multi-modal embeddings (text + images)
- Real-time embedding updates
- A/B testing for different models
- Custom embedding fine-tuning

### 2. Integration Improvements

- GraphQL API for embeddings
- WebSocket support for real-time updates
- Mobile SDK for embedding operations
- Third-party service integrations

### 3. Analytics and Insights

- Embedding quality metrics
- Search pattern analysis
- User behavior tracking
- Performance optimization recommendations

## Conclusion

The Q-MAW embedding implementation provides a robust, scalable foundation for semantic search and RAG capabilities. By supporting multiple embedding models and providing comprehensive tooling, it enables sophisticated AI-powered recommendations and search functionality for the hospitality industry.

The system is designed to be:
- **Scalable**: Handles large datasets efficiently
- **Flexible**: Supports multiple models and use cases
- **Performant**: Optimized for speed and accuracy
- **Maintainable**: Well-structured and documented
- **Extensible**: Easy to add new features and models
