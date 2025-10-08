package database

import (
	"context"
	"fmt"
	"strings"

	"q-maw/internal/config"

	"github.com/firebase/genkit/go/ai"
	"github.com/firebase/genkit/go/core/logger"
	"github.com/firebase/genkit/go/genkit"
	_ "github.com/lib/pq"
)

// EnhancedDatabase extends the base Database with advanced embedding capabilities
type EnhancedDatabase struct {
	*Database
	embeddingService *EmbeddingService
}

// NewEnhancedDatabase creates a new enhanced database instance
func NewEnhancedDatabase(cfg *config.DatabaseConfig, g *genkit.Genkit) (*EnhancedDatabase, error) {
	// Create base database
	baseDB, err := New(cfg, g)
	if err != nil {
		return nil, fmt.Errorf("failed to create base database: %w", err)
	}

	// Create embedding service
	embeddingService := NewEmbeddingService(baseDB.db, g, cfg)

	return &EnhancedDatabase{
		Database:         baseDB,
		embeddingService: embeddingService,
	}, nil
}

// GetEmbeddingService returns the embedding service
func (ed *EnhancedDatabase) GetEmbeddingService() *EmbeddingService {
	return ed.embeddingService
}

// SetupEnhancedDatabase sets up the enhanced database schema
func (ed *EnhancedDatabase) SetupEnhancedDatabase(ctx context.Context) error {
	// Setup base database first
	if err := ed.SetupDatabase(ctx); err != nil {
		return fmt.Errorf("failed to setup base database: %w", err)
	}

	// Read and execute enhanced schema
	schemaSQL, err := readEmbeddingSchema()
	if err != nil {
		return fmt.Errorf("failed to read embedding schema: %w", err)
	}

	// Execute schema
	if _, err := ed.db.ExecContext(ctx, schemaSQL); err != nil {
		return fmt.Errorf("failed to execute enhanced schema: %w", err)
	}

	logger.FromContext(ctx).Info("Enhanced database schema setup completed")
	return nil
}

// DefineHotelRetriever creates a retriever for hotel information
func (ed *EnhancedDatabase) DefineHotelRetriever() (ai.Retriever, error) {
	retOpts := &ai.RetrieverOptions{
		ConfigSchema: nil,
		Label:        "Hotel Information",
		Supports: &ai.RetrieverSupports{
			Media: false,
		},
	}

	f := func(ctx context.Context, req *ai.RetrieverRequest) (*ai.RetrieverResponse, error) {
		// Use embedding service for search
		// Extract query text from documents
		var queryText string
		if req.Query != nil && len(req.Query.Content) > 0 {
			if textPart := req.Query.Content[0].Text; textPart != "" {
				queryText = textPart
			}
		}

		searchReq := &SearchRequest{
			Query:       queryText,
			TableName:   "hotel",
			ContentType: getStringFromOptions(req.Options, "content_type"),
			EntityID:    getStringFromOptions(req.Options, "hotel_id"),
			ModelName:   "text-embedding-3-small", // Use high-quality model
			Limit:       ed.config.MaxResults,
			Threshold:   0.7, // High similarity threshold
		}

		results, err := ed.embeddingService.SearchEmbeddings(ctx, searchReq)
		if err != nil {
			return nil, fmt.Errorf("failed to search hotel embeddings: %w", err)
		}

		// Convert to AI documents
		documents := make([]*ai.Document, 0, len(results))
		for _, result := range results {
			doc := &ai.Document{
				Content: []*ai.Part{ai.NewTextPart(result.Content)},
				Metadata: map[string]any{
					"hotel_id":     result.EntityID,
					"content_type": result.ContentType,
					"similarity":   result.Score,
					"id":           result.ID,
				},
			}

			// Merge additional metadata
			for key, value := range result.Metadata {
				doc.Metadata[key] = value
			}

			documents = append(documents, doc)
		}

		return &ai.RetrieverResponse{
			Documents: documents,
		}, nil
	}

	return genkit.DefineRetriever(ed.genkit, "hotel-information", retOpts, f), nil
}

// DefineMenuRetriever creates a retriever for menu information
func (ed *EnhancedDatabase) DefineMenuRetriever() (ai.Retriever, error) {
	retOpts := &ai.RetrieverOptions{
		ConfigSchema: nil,
		Label:        "Menu Information",
		Supports: &ai.RetrieverSupports{
			Media: false,
		},
	}

	f := func(ctx context.Context, req *ai.RetrieverRequest) (*ai.RetrieverResponse, error) {
		// Extract query text from documents
		var queryText string
		if req.Query != nil && len(req.Query.Content) > 0 {
			if textPart := req.Query.Content[0].Text; textPart != "" {
				queryText = textPart
			}
		}

		searchReq := &SearchRequest{
			Query:       queryText,
			TableName:   "menu",
			ContentType: getStringFromOptions(req.Options, "content_type"),
			EntityID:    getStringFromOptions(req.Options, "menu_item_id"),
			ModelName:   "text-embedding-3-small",
			Limit:       ed.config.MaxResults,
			Threshold:   0.7,
		}

		results, err := ed.embeddingService.SearchEmbeddings(ctx, searchReq)
		if err != nil {
			return nil, fmt.Errorf("failed to search menu embeddings: %w", err)
		}

		documents := make([]*ai.Document, 0, len(results))
		for _, result := range results {
			doc := &ai.Document{
				Content: []*ai.Part{ai.NewTextPart(result.Content)},
				Metadata: map[string]any{
					"menu_item_id": result.EntityID,
					"content_type": result.ContentType,
					"similarity":   result.Score,
					"id":           result.ID,
				},
			}

			for key, value := range result.Metadata {
				doc.Metadata[key] = value
			}

			documents = append(documents, doc)
		}

		return &ai.RetrieverResponse{
			Documents: documents,
		}, nil
	}

	return genkit.DefineRetriever(ed.genkit, "menu-information", retOpts, f), nil
}

// DefineGuestPreferenceRetriever creates a retriever for guest preferences
func (ed *EnhancedDatabase) DefineGuestPreferenceRetriever() (ai.Retriever, error) {
	retOpts := &ai.RetrieverOptions{
		ConfigSchema: nil,
		Label:        "Guest Preferences",
		Supports: &ai.RetrieverSupports{
			Media: false,
		},
	}

	f := func(ctx context.Context, req *ai.RetrieverRequest) (*ai.RetrieverResponse, error) {
		// Extract query text from documents
		var queryText string
		if req.Query != nil && len(req.Query.Content) > 0 {
			if textPart := req.Query.Content[0].Text; textPart != "" {
				queryText = textPart
			}
		}

		searchReq := &SearchRequest{
			Query:       queryText,
			TableName:   "guest_preference",
			ContentType: getStringFromOptions(req.Options, "preference_type"),
			EntityID:    getStringFromOptions(req.Options, "guest_id"),
			ModelName:   "text-embedding-3-small",
			Limit:       ed.config.MaxResults,
			Threshold:   0.6, // Lower threshold for preferences
		}

		results, err := ed.embeddingService.SearchEmbeddings(ctx, searchReq)
		if err != nil {
			return nil, fmt.Errorf("failed to search guest preference embeddings: %w", err)
		}

		documents := make([]*ai.Document, 0, len(results))
		for _, result := range results {
			doc := &ai.Document{
				Content: []*ai.Part{ai.NewTextPart(result.Content)},
				Metadata: map[string]any{
					"guest_id":        result.EntityID,
					"preference_type": result.ContentType,
					"similarity":      result.Score,
					"id":              result.ID,
				},
			}

			for key, value := range result.Metadata {
				doc.Metadata[key] = value
			}

			documents = append(documents, doc)
		}

		return &ai.RetrieverResponse{
			Documents: documents,
		}, nil
	}

	return genkit.DefineRetriever(ed.genkit, "guest-preferences", retOpts, f), nil
}

// IndexHotelInformation indexes hotel information for search
func (ed *EnhancedDatabase) IndexHotelInformation(ctx context.Context, hotels []Hotel) error {
	logger.FromContext(ctx).Info("Indexing hotel information",
		"hotel_count", len(hotels),
	)

	requests := make([]*EmbeddingRequest, 0)

	for _, hotel := range hotels {
		// Index hotel description
		if hotel.Description != "" {
			requests = append(requests, &EmbeddingRequest{
				Content:     hotel.Description,
				ContentType: "description",
				EntityID:    hotel.ID,
				TableName:   "hotel",
				Metadata: map[string]interface{}{
					"name":    hotel.Name,
					"city":    hotel.City,
					"country": hotel.Country,
				},
			})
		}

		// Index amenities
		if len(hotel.Amenities) > 0 {
			amenitiesText := strings.Join(hotel.Amenities, ", ")
			requests = append(requests, &EmbeddingRequest{
				Content:     amenitiesText,
				ContentType: "amenities",
				EntityID:    hotel.ID,
				TableName:   "hotel",
				Metadata: map[string]interface{}{
					"name":    hotel.Name,
					"city":    hotel.City,
					"country": hotel.Country,
				},
			})
		}

		// Index location information
		locationText := fmt.Sprintf("%s, %s, %s", hotel.Address, hotel.City, hotel.Country)
		requests = append(requests, &EmbeddingRequest{
			Content:     locationText,
			ContentType: "location",
			EntityID:    hotel.ID,
			TableName:   "hotel",
			Metadata: map[string]interface{}{
				"name":    hotel.Name,
				"city":    hotel.City,
				"country": hotel.Country,
			},
		})
	}

	// Batch create embeddings
	_, err := ed.embeddingService.BatchCreateEmbeddings(ctx, requests)
	if err != nil {
		return fmt.Errorf("failed to index hotel information: %w", err)
	}

	logger.FromContext(ctx).Info("Hotel information indexing completed",
		"hotels_indexed", len(hotels),
		"embeddings_created", len(requests),
	)

	return nil
}

// IndexMenuItems indexes menu items for search
func (ed *EnhancedDatabase) IndexMenuItems(ctx context.Context, menuItems []MenuItem) error {
	logger.FromContext(ctx).Info("Indexing menu items",
		"menu_item_count", len(menuItems),
	)

	requests := make([]*EmbeddingRequest, 0)

	for _, item := range menuItems {
		// Index item description
		if item.Description != "" {
			requests = append(requests, &EmbeddingRequest{
				Content:     item.Description,
				ContentType: "description",
				EntityID:    item.ID,
				TableName:   "menu",
				Metadata: map[string]interface{}{
					"title":    item.Title,
					"category": item.Category,
					"price":    item.Price,
				},
			})
		}

		// Index ingredients
		if len(item.Ingredients) > 0 {
			ingredientsText := strings.Join(item.Ingredients, ", ")
			requests = append(requests, &EmbeddingRequest{
				Content:     ingredientsText,
				ContentType: "ingredients",
				EntityID:    item.ID,
				TableName:   "menu",
				Metadata: map[string]interface{}{
					"title":    item.Title,
					"category": item.Category,
					"price":    item.Price,
				},
			})
		}

		// Index allergens
		if len(item.Allergens) > 0 {
			allergensText := strings.Join(item.Allergens, ", ")
			requests = append(requests, &EmbeddingRequest{
				Content:     allergensText,
				ContentType: "allergens",
				EntityID:    item.ID,
				TableName:   "menu",
				Metadata: map[string]interface{}{
					"title":    item.Title,
					"category": item.Category,
					"price":    item.Price,
				},
			})
		}
	}

	// Batch create embeddings
	_, err := ed.embeddingService.BatchCreateEmbeddings(ctx, requests)
	if err != nil {
		return fmt.Errorf("failed to index menu items: %w", err)
	}

	logger.FromContext(ctx).Info("Menu items indexing completed",
		"items_indexed", len(menuItems),
		"embeddings_created", len(requests),
	)

	return nil
}

// IndexGuestPreferences indexes guest preferences for personalization
func (ed *EnhancedDatabase) IndexGuestPreferences(ctx context.Context, preferences []GuestPreference) error {
	logger.FromContext(ctx).Info("Indexing guest preferences",
		"preference_count", len(preferences),
	)

	requests := make([]*EmbeddingRequest, 0)

	for _, pref := range preferences {
		requests = append(requests, &EmbeddingRequest{
			Content:     pref.Value,
			ContentType: pref.Type,
			EntityID:    pref.GuestID,
			TableName:   "guest_preference",
			Metadata: map[string]interface{}{
				"importance_score": pref.Importance,
				"preference_type":  pref.Type,
			},
		})
	}

	// Batch create embeddings
	_, err := ed.embeddingService.BatchCreateEmbeddings(ctx, requests)
	if err != nil {
		return fmt.Errorf("failed to index guest preferences: %w", err)
	}

	logger.FromContext(ctx).Info("Guest preferences indexing completed",
		"preferences_indexed", len(preferences),
		"embeddings_created", len(requests),
	)

	return nil
}

// Helper functions

func readEmbeddingSchema() (string, error) {
	// In a real implementation, you would read from the embedding_schema.sql file
	// For now, return a placeholder
	return `
		-- This would be the content of embedding_schema.sql
		-- In production, read from the actual file
	`, nil
}

func getStringFromOptions(options interface{}, key string) string {
	if options == nil {
		return ""
	}

	if opts, ok := options.(map[string]interface{}); ok {
		if value, exists := opts[key]; exists {
			if str, ok := value.(string); ok {
				return str
			}
		}
	}

	return ""
}

// Hotel and MenuItem types (these would be defined in your types package)
type Hotel struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Address     string   `json:"address"`
	City        string   `json:"city"`
	Country     string   `json:"country"`
	Description string   `json:"description"`
	Amenities   []string `json:"amenities"`
}

type MenuItem struct {
	ID          string   `json:"id"`
	Title       string   `json:"title"`
	Description string   `json:"description"`
	Category    string   `json:"category"`
	Price       float64  `json:"price"`
	Ingredients []string `json:"ingredients"`
	Allergens   []string `json:"allergens"`
}

type GuestPreference struct {
	GuestID    string  `json:"guest_id"`
	Type       string  `json:"type"`
	Value      string  `json:"value"`
	Importance float64 `json:"importance"`
}
