package database

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"q-maw/internal/config"

	"github.com/firebase/genkit/go/ai"
	"github.com/firebase/genkit/go/core/logger"
	"github.com/firebase/genkit/go/genkit"
	"github.com/firebase/genkit/go/plugins/googlegenai"
	pgv "github.com/pgvector/pgvector-go"
)

// EmbeddingService handles multi-model embedding operations
type EmbeddingService struct {
	db        *sql.DB
	genkit    *genkit.Genkit
	embedders map[string]ai.Embedder
	config    *config.DatabaseConfig
}

// EmbeddingModel represents an embedding model configuration
type EmbeddingModel struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Provider    string `json:"provider"`
	ModelName   string `json:"model_name"`
	Dimensions  int    `json:"dimensions"`
	Description string `json:"description"`
	IsActive    bool   `json:"is_active"`
}

// EmbeddingRequest represents a request to create embeddings
type EmbeddingRequest struct {
	Content     string                 `json:"content"`
	ContentType string                 `json:"content_type"`
	EntityID    string                 `json:"entity_id"`
	TableName   string                 `json:"table_name"`
	Metadata    map[string]interface{} `json:"metadata"`
}

// EmbeddingResult represents the result of embedding creation
type EmbeddingResult struct {
	ID          string                 `json:"id"`
	EntityID    string                 `json:"entity_id"`
	ContentType string                 `json:"content_type"`
	Content     string                 `json:"content"`
	Embeddings  map[string][]float32   `json:"embeddings"` // model_name -> embedding
	Metadata    map[string]interface{} `json:"metadata"`
	CreatedAt   time.Time              `json:"created_at"`
}

// SearchRequest represents a search request
type SearchRequest struct {
	Query       string                 `json:"query"`
	TableName   string                 `json:"table_name"`
	ContentType string                 `json:"content_type,omitempty"`
	EntityID    string                 `json:"entity_id,omitempty"`
	ModelName   string                 `json:"model_name"`
	Limit       int                    `json:"limit"`
	Threshold   float64                `json:"threshold"`
	Metadata    map[string]interface{} `json:"metadata,omitempty"`
}

// SearchResult represents a search result
type SearchResult struct {
	ID          string                 `json:"id"`
	EntityID    string                 `json:"entity_id"`
	ContentType string                 `json:"content_type"`
	Content     string                 `json:"content"`
	Score       float64                `json:"score"`
	Metadata    map[string]interface{} `json:"metadata"`
}

// NewEmbeddingService creates a new embedding service
func NewEmbeddingService(db *sql.DB, g *genkit.Genkit, cfg *config.DatabaseConfig) *EmbeddingService {
	embedders := make(map[string]ai.Embedder)

	// Initialize all supported embedding models
	models := []struct {
		name       string
		model      string
		dimensions int
	}{
		{"text-embedding-004", "text-embedding-004", 768},
		{"text-embedding-3-small", "text-embedding-3-small", 1536},
		{"text-embedding-3-large", "text-embedding-3-large", 3072},
	}

	for _, model := range models {
		embedder := googlegenai.GoogleAIEmbedder(g, model.model)
		if embedder != nil {
			embedders[model.name] = embedder
		}
	}

	return &EmbeddingService{
		db:        db,
		genkit:    g,
		embedders: embedders,
		config:    cfg,
	}
}

// CreateEmbeddings creates embeddings for content using multiple models
func (es *EmbeddingService) CreateEmbeddings(ctx context.Context, req *EmbeddingRequest) (*EmbeddingResult, error) {
	logger.FromContext(ctx).Info("Creating embeddings",
		"entity_id", req.EntityID,
		"content_type", req.ContentType,
		"table_name", req.TableName,
		"content_length", len(req.Content),
	)

	// Generate embeddings using all available models
	embeddings := make(map[string][]float32)

	for modelName, embedder := range es.embedders {
		eres, err := genkit.Embed(ctx, es.genkit,
			ai.WithEmbedder(embedder),
			ai.WithDocs(&ai.Document{
				Content: []*ai.Part{ai.NewTextPart(req.Content)},
			}))
		if err != nil {
			logger.FromContext(ctx).Warn("Failed to generate embedding",
				"model", modelName,
				"error", err.Error(),
			)
			continue
		}

		if len(eres.Embeddings) > 0 {
			embeddings[modelName] = eres.Embeddings[0].Embedding
		}
	}

	if len(embeddings) == 0 {
		return nil, fmt.Errorf("failed to generate any embeddings")
	}

	// Insert into database
	result, err := es.insertEmbeddings(ctx, req, embeddings)
	if err != nil {
		return nil, fmt.Errorf("failed to insert embeddings: %w", err)
	}

	logger.FromContext(ctx).Info("Embeddings created successfully",
		"embedding_id", result.ID,
		"models_used", len(embeddings),
	)

	return result, nil
}

// insertEmbeddings inserts embeddings into the appropriate table
func (es *EmbeddingService) insertEmbeddings(ctx context.Context, req *EmbeddingRequest, embeddings map[string][]float32) (*EmbeddingResult, error) {
	// Determine the correct table and column names
	tableName := es.getTableName(req.TableName)
	columns := es.getColumnNames(embeddings)

	// Build the INSERT query
	query := fmt.Sprintf(`
		INSERT INTO %s (id, %s, content_type, content, %s, metadata, created_at, updated_at)
		VALUES ($1, $2, $3, $4, %s, $5, $6, $7)
		RETURNING id, created_at
	`, tableName, es.getEntityIDColumn(req.TableName), strings.Join(columns, ", "), es.getPlaceholders(len(columns)))

	// Prepare values
	values := []interface{}{
		generateUUID(),
		req.EntityID,
		req.ContentType,
		req.Content,
	}

	// Add embedding values
	for _, modelName := range es.getModelNames(embeddings) {
		if embedding, exists := embeddings[modelName]; exists {
			values = append(values, pgv.NewVector(embedding))
		} else {
			values = append(values, nil)
		}
	}

	// Add metadata and timestamps
	values = append(values, req.Metadata, time.Now(), time.Now())

	// Execute query
	var id string
	var createdAt time.Time
	err := es.db.QueryRowContext(ctx, query, values...).Scan(&id, &createdAt)
	if err != nil {
		return nil, err
	}

	return &EmbeddingResult{
		ID:          id,
		EntityID:    req.EntityID,
		ContentType: req.ContentType,
		Content:     req.Content,
		Embeddings:  embeddings,
		Metadata:    req.Metadata,
		CreatedAt:   createdAt,
	}, nil
}

// SearchEmbeddings performs vector similarity search
func (es *EmbeddingService) SearchEmbeddings(ctx context.Context, req *SearchRequest) ([]*SearchResult, error) {
	logger.FromContext(ctx).Info("Searching embeddings",
		"query_length", len(req.Query),
		"table_name", req.TableName,
		"model_name", req.ModelName,
		"limit", req.Limit,
	)

	// Get embedder for the specified model
	embedder, exists := es.embedders[req.ModelName]
	if !exists {
		return nil, fmt.Errorf("embedder %s not found", req.ModelName)
	}

	// Generate query embedding
	eres, err := genkit.Embed(ctx, es.genkit,
		ai.WithEmbedder(embedder),
		ai.WithDocs(&ai.Document{
			Content: []*ai.Part{ai.NewTextPart(req.Query)},
		}))
	if err != nil {
		return nil, fmt.Errorf("failed to generate query embedding: %w", err)
	}

	if len(eres.Embeddings) == 0 {
		return nil, fmt.Errorf("no embeddings generated for query")
	}

	queryEmbedding := eres.Embeddings[0].Embedding
	dimensions := len(queryEmbedding)

	// Build search query
	tableName := es.getTableName(req.TableName)
	embeddingColumn := es.getEmbeddingColumn(req.ModelName, dimensions)

	query := fmt.Sprintf(`
		SELECT id, %s, content_type, content, metadata,
		       1 - (%s <#> $1) as similarity_score
		FROM %s
		WHERE %s IS NOT NULL
	`, es.getEntityIDColumn(req.TableName), embeddingColumn, tableName, embeddingColumn)

	// Add filters
	args := []interface{}{pgv.NewVector(queryEmbedding)}
	argIndex := 2

	if req.ContentType != "" {
		query += fmt.Sprintf(" AND content_type = $%d", argIndex)
		args = append(args, req.ContentType)
		argIndex++
	}

	if req.EntityID != "" {
		query += fmt.Sprintf(" AND %s = $%d", es.getEntityIDColumn(req.TableName), argIndex)
		args = append(args, req.EntityID)
		argIndex++
	}

	// Add metadata filters
	if len(req.Metadata) > 0 {
		for key, value := range req.Metadata {
			query += fmt.Sprintf(" AND metadata->>'%s' = $%d", key, argIndex)
			args = append(args, value)
			argIndex++
		}
	}

	// Add similarity threshold and ordering
	query += fmt.Sprintf(`
		AND (1 - (%s <#> $1)) >= $%d
		ORDER BY %s <#> $1
		LIMIT $%d
	`, embeddingColumn, argIndex, embeddingColumn, argIndex+1)

	args = append(args, req.Threshold, req.Limit)

	// Execute query
	rows, err := es.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to execute search query: %w", err)
	}
	defer rows.Close()

	var results []*SearchResult
	for rows.Next() {
		var id, entityID, contentType, content string
		var metadata map[string]interface{}
		var score float64

		err := rows.Scan(&id, &entityID, &contentType, &content, &metadata, &score)
		if err != nil {
			logger.FromContext(ctx).Warn("Failed to scan search result", "error", err.Error())
			continue
		}

		results = append(results, &SearchResult{
			ID:          id,
			EntityID:    entityID,
			ContentType: contentType,
			Content:     content,
			Score:       score,
			Metadata:    metadata,
		})
	}

	logger.FromContext(ctx).Info("Search completed",
		"results_count", len(results),
		"query", req.Query,
	)

	return results, nil
}

// BatchCreateEmbeddings creates embeddings for multiple content items
func (es *EmbeddingService) BatchCreateEmbeddings(ctx context.Context, requests []*EmbeddingRequest) ([]*EmbeddingResult, error) {
	logger.FromContext(ctx).Info("Batch creating embeddings",
		"request_count", len(requests),
	)

	results := make([]*EmbeddingResult, 0, len(requests))

	// Process in batches to avoid memory issues
	batchSize := 50
	for i := 0; i < len(requests); i += batchSize {
		end := i + batchSize
		if end > len(requests) {
			end = len(requests)
		}

		batch := requests[i:end]
		batchResults, err := es.processBatch(ctx, batch)
		if err != nil {
			logger.FromContext(ctx).Error("Batch processing failed",
				"batch_start", i,
				"batch_end", end,
				"error", err.Error(),
			)
			continue
		}

		results = append(results, batchResults...)
	}

	logger.FromContext(ctx).Info("Batch embedding creation completed",
		"total_results", len(results),
		"total_requests", len(requests),
	)

	return results, nil
}

// processBatch processes a batch of embedding requests
func (es *EmbeddingService) processBatch(ctx context.Context, requests []*EmbeddingRequest) ([]*EmbeddingResult, error) {
	results := make([]*EmbeddingResult, 0, len(requests))

	for _, req := range requests {
		result, err := es.CreateEmbeddings(ctx, req)
		if err != nil {
			logger.FromContext(ctx).Warn("Failed to create embedding",
				"entity_id", req.EntityID,
				"error", err.Error(),
			)
			continue
		}

		results = append(results, result)
	}

	return results, nil
}

// GetEmbeddingModels returns available embedding models
func (es *EmbeddingService) GetEmbeddingModels(ctx context.Context) ([]*EmbeddingModel, error) {
	query := `
		SELECT id, name, provider, model_name, dimensions, description, is_active
		FROM embedding_models
		WHERE is_active = true
		ORDER BY name
	`

	rows, err := es.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to query embedding models: %w", err)
	}
	defer rows.Close()

	var models []*EmbeddingModel
	for rows.Next() {
		var model EmbeddingModel
		err := rows.Scan(
			&model.ID, &model.Name, &model.Provider, &model.ModelName,
			&model.Dimensions, &model.Description, &model.IsActive,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan embedding model: %w", err)
		}
		models = append(models, &model)
	}

	return models, nil
}

// Helper methods

func (es *EmbeddingService) getTableName(tableType string) string {
	switch tableType {
	case "hotel":
		return "hotel_embeddings"
	case "menu":
		return "menu_embeddings"
	case "guest_preference":
		return "guest_preference_embeddings"
	case "destination":
		return "destination_embeddings"
	case "service":
		return "service_embeddings"
	default:
		return "embeddings" // fallback to original table
	}
}

func (es *EmbeddingService) getEntityIDColumn(tableType string) string {
	switch tableType {
	case "hotel":
		return "hotel_id"
	case "menu":
		return "menu_item_id"
	case "guest_preference":
		return "guest_id"
	case "destination":
		return "destination_id"
	case "service":
		return "service_id"
	default:
		return "show_id" // fallback to original column
	}
}

func (es *EmbeddingService) getEmbeddingColumn(modelName string, dimensions int) string {
	switch dimensions {
	case 768:
		return "embedding_768"
	case 1536:
		return "embedding_1536"
	case 3072:
		return "embedding_3072"
	default:
		return "embedding" // fallback
	}
}

func (es *EmbeddingService) getColumnNames(embeddings map[string][]float32) []string {
	columns := make([]string, 0, len(embeddings))
	for modelName, embedding := range embeddings {
		columns = append(columns, es.getEmbeddingColumn(modelName, len(embedding)))
	}
	return columns
}

func (es *EmbeddingService) getModelNames(embeddings map[string][]float32) []string {
	names := make([]string, 0, len(embeddings))
	for name := range embeddings {
		names = append(names, name)
	}
	return names
}

func (es *EmbeddingService) getPlaceholders(count int) string {
	placeholders := make([]string, count)
	for i := 0; i < count; i++ {
		placeholders[i] = fmt.Sprintf("$%d", i+5) // Start from $5 (after id, entity_id, content_type, content)
	}
	return strings.Join(placeholders, ", ")
}

func generateUUID() string {
	// Simple UUID generation - in production, use a proper UUID library
	return fmt.Sprintf("%d", time.Now().UnixNano())
}
