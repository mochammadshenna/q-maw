package database

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"q-maw/internal/config"

	"github.com/firebase/genkit/go/ai"
	"github.com/firebase/genkit/go/core/logger"
	"github.com/firebase/genkit/go/genkit"
	"github.com/firebase/genkit/go/plugins/googlegenai"
	_ "github.com/lib/pq"
	pgv "github.com/pgvector/pgvector-go"
)

// SimpleEmbeddingService provides basic embedding functionality
type SimpleEmbeddingService struct {
	db       *sql.DB
	genkit   *genkit.Genkit
	embedder ai.Embedder
	config   *config.DatabaseConfig
}

// SimpleEmbeddingRequest represents a simple embedding request
type SimpleEmbeddingRequest struct {
	Content     string                 `json:"content"`
	ContentType string                 `json:"content_type"`
	EntityID    string                 `json:"entity_id"`
	TableName   string                 `json:"table_name"`
	Metadata    map[string]interface{} `json:"metadata"`
}

// SimpleEmbeddingResult represents the result of embedding creation
type SimpleEmbeddingResult struct {
	ID          string                 `json:"id"`
	EntityID    string                 `json:"entity_id"`
	ContentType string                 `json:"content_type"`
	Content     string                 `json:"content"`
	Embedding   []float32              `json:"embedding"`
	Metadata    map[string]interface{} `json:"metadata"`
	CreatedAt   time.Time              `json:"created_at"`
}

// SimpleSearchRequest represents a simple search request
type SimpleSearchRequest struct {
	Query       string                 `json:"query"`
	TableName   string                 `json:"table_name"`
	ContentType string                 `json:"content_type,omitempty"`
	EntityID    string                 `json:"entity_id,omitempty"`
	Limit       int                    `json:"limit"`
	Threshold   float64                `json:"threshold"`
	Metadata    map[string]interface{} `json:"metadata,omitempty"`
}

// SimpleSearchResult represents a simple search result
type SimpleSearchResult struct {
	ID          string                 `json:"id"`
	EntityID    string                 `json:"entity_id"`
	ContentType string                 `json:"content_type"`
	Content     string                 `json:"content"`
	Score       float64                `json:"score"`
	Metadata    map[string]interface{} `json:"metadata"`
}

// NewSimpleEmbeddingService creates a new simple embedding service
func NewSimpleEmbeddingService(db *sql.DB, g *genkit.Genkit, cfg *config.DatabaseConfig) *SimpleEmbeddingService {
	// Initialize embedder
	embedder := googlegenai.GoogleAIEmbedder(g, cfg.EmbedderName)
	if embedder == nil {
		logger.FromContext(context.Background()).Warn("Failed to initialize embedder, using fallback")
	}

	return &SimpleEmbeddingService{
		db:       db,
		genkit:   g,
		embedder: embedder,
		config:   cfg,
	}
}

// CreateEmbedding creates a single embedding for content
func (ses *SimpleEmbeddingService) CreateEmbedding(ctx context.Context, req *SimpleEmbeddingRequest) (*SimpleEmbeddingResult, error) {
	logger.FromContext(ctx).Info("Creating embedding",
		"entity_id", req.EntityID,
		"content_type", req.ContentType,
		"table_name", req.TableName,
		"content_length", len(req.Content),
	)

	// Generate embedding
	eres, err := genkit.Embed(ctx, ses.genkit,
		ai.WithEmbedder(ses.embedder),
		ai.WithDocs(&ai.Document{
			Content: []*ai.Part{ai.NewTextPart(req.Content)},
		}))
	if err != nil {
		return nil, fmt.Errorf("failed to generate embedding: %w", err)
	}

	if len(eres.Embeddings) == 0 {
		return nil, fmt.Errorf("no embeddings generated")
	}

	embedding := eres.Embeddings[0].Embedding

	// Insert into database
	result, err := ses.insertEmbedding(ctx, req, embedding)
	if err != nil {
		return nil, fmt.Errorf("failed to insert embedding: %w", err)
	}

	logger.FromContext(ctx).Info("Embedding created successfully",
		"embedding_id", result.ID,
	)

	return result, nil
}

// insertEmbedding inserts embedding into the appropriate table
func (ses *SimpleEmbeddingService) insertEmbedding(ctx context.Context, req *SimpleEmbeddingRequest, embedding []float32) (*SimpleEmbeddingResult, error) {
	// Determine the correct table and column names
	tableName := ses.getTableName(req.TableName)
	entityIDColumn := ses.getEntityIDColumn(req.TableName)
	embeddingColumn := ses.getEmbeddingColumn(len(embedding))

	// Build the INSERT query
	query := fmt.Sprintf(`
		INSERT INTO %s (id, %s, content_type, content, %s, metadata, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id, created_at
	`, tableName, entityIDColumn, embeddingColumn)

	// Prepare values
	values := []interface{}{
		generateSimpleUUID(),
		req.EntityID,
		req.ContentType,
		req.Content,
		pgv.NewVector(embedding),
		req.Metadata,
		time.Now(),
		time.Now(),
	}

	// Execute query
	var id string
	var createdAt time.Time
	err := ses.db.QueryRowContext(ctx, query, values...).Scan(&id, &createdAt)
	if err != nil {
		return nil, err
	}

	return &SimpleEmbeddingResult{
		ID:          id,
		EntityID:    req.EntityID,
		ContentType: req.ContentType,
		Content:     req.Content,
		Embedding:   embedding,
		Metadata:    req.Metadata,
		CreatedAt:   createdAt,
	}, nil
}

// SearchEmbeddings performs vector similarity search
func (ses *SimpleEmbeddingService) SearchEmbeddings(ctx context.Context, req *SimpleSearchRequest) ([]*SimpleSearchResult, error) {
	logger.FromContext(ctx).Info("Searching embeddings",
		"query_length", len(req.Query),
		"table_name", req.TableName,
		"limit", req.Limit,
	)

	// Generate query embedding
	eres, err := genkit.Embed(ctx, ses.genkit,
		ai.WithEmbedder(ses.embedder),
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
	tableName := ses.getTableName(req.TableName)
	entityIDColumn := ses.getEntityIDColumn(req.TableName)
	embeddingColumn := ses.getEmbeddingColumn(dimensions)

	query := fmt.Sprintf(`
		SELECT id, %s, content_type, content, metadata,
		       1 - (%s <#> $1) as similarity_score
		FROM %s
		WHERE %s IS NOT NULL
	`, entityIDColumn, embeddingColumn, tableName, embeddingColumn)

	// Add filters
	args := []interface{}{pgv.NewVector(queryEmbedding)}
	argIndex := 2

	if req.ContentType != "" {
		query += fmt.Sprintf(" AND content_type = $%d", argIndex)
		args = append(args, req.ContentType)
		argIndex++
	}

	if req.EntityID != "" {
		query += fmt.Sprintf(" AND %s = $%d", entityIDColumn, argIndex)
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
	rows, err := ses.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to execute search query: %w", err)
	}
	defer rows.Close()

	var results []*SimpleSearchResult
	for rows.Next() {
		var id, entityID, contentType, content string
		var metadata map[string]interface{}
		var score float64

		err := rows.Scan(&id, &entityID, &contentType, &content, &metadata, &score)
		if err != nil {
			logger.FromContext(ctx).Warn("Failed to scan search result", "error", err.Error())
			continue
		}

		results = append(results, &SimpleSearchResult{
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

// Helper methods

func (ses *SimpleEmbeddingService) getTableName(tableType string) string {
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

func (ses *SimpleEmbeddingService) getEntityIDColumn(tableType string) string {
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

func (ses *SimpleEmbeddingService) getEmbeddingColumn(dimensions int) string {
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

func generateSimpleUUID() string {
	// Simple UUID generation - in production, use a proper UUID library
	return fmt.Sprintf("%d", time.Now().UnixNano())
}
