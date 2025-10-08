package database

import (
	"context"
	"fmt"

	"q-maw/internal/config"

	"github.com/firebase/genkit/go/ai"
	"github.com/firebase/genkit/go/core/logger"
	"github.com/firebase/genkit/go/genkit"
)

// GenkitRAGService provides Genkit-compliant RAG functionality
type GenkitRAGService struct {
	genkit           *genkit.Genkit
	embeddingService *EmbeddingService
	config           *config.DatabaseConfig
}

// NewGenkitRAGService creates a new Genkit RAG service
func NewGenkitRAGService(g *genkit.Genkit, embeddingService *EmbeddingService, cfg *config.DatabaseConfig) *GenkitRAGService {
	return &GenkitRAGService{
		genkit:           g,
		embeddingService: embeddingService,
		config:           cfg,
	}
}

// SetupGenkitRetrievers sets up all Genkit-compliant retrievers
func (grs *GenkitRAGService) SetupGenkitRetrievers(ctx context.Context) error {
	// Setup hotel information retriever
	if err := grs.setupHotelRetriever(ctx); err != nil {
		return fmt.Errorf("failed to setup hotel retriever: %w", err)
	}

	// Setup menu information retriever
	if err := grs.setupMenuRetriever(ctx); err != nil {
		return fmt.Errorf("failed to setup menu retriever: %w", err)
	}

	// Setup guest preference retriever
	if err := grs.setupGuestPreferenceRetriever(ctx); err != nil {
		return fmt.Errorf("failed to setup guest preference retriever: %w", err)
	}

	// Setup destination retriever
	if err := grs.setupDestinationRetriever(ctx); err != nil {
		return fmt.Errorf("failed to setup destination retriever: %w", err)
	}

	// Setup service retriever
	if err := grs.setupServiceRetriever(ctx); err != nil {
		return fmt.Errorf("failed to setup service retriever: %w", err)
	}

	logger.FromContext(ctx).Info("All Genkit retrievers setup completed")
	return nil
}

// setupHotelRetriever sets up the hotel information retriever
func (grs *GenkitRAGService) setupHotelRetriever(ctx context.Context) error {
	retOpts := &ai.RetrieverOptions{
		ConfigSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"content_type": map[string]interface{}{
					"type":        "string",
					"description": "Type of content to search (description, amenities, location, reviews)",
					"enum":        []string{"description", "amenities", "location", "reviews"},
				},
				"hotel_id": map[string]interface{}{
					"type":        "string",
					"description": "Specific hotel ID to search within",
				},
				"city": map[string]interface{}{
					"type":        "string",
					"description": "Filter by city",
				},
				"country": map[string]interface{}{
					"type":        "string",
					"description": "Filter by country",
				},
			},
		},
		Label: "Hotel Information Retrieval",
		Supports: &ai.RetrieverSupports{
			Media: false,
		},
	}

	f := func(ctx context.Context, req *ai.RetrieverRequest) (*ai.RetrieverResponse, error) {
		// Extract configuration
		config := extractRetrieverConfig(req.Options)

		// Extract query text from documents
		var queryText string
		if req.Query != nil && len(req.Query.Content) > 0 {
			if textPart := req.Query.Content[0].Text; textPart != "" {
				queryText = textPart
			}
		}

		// Build search request
		searchReq := &SearchRequest{
			Query:       queryText,
			TableName:   "hotel",
			ContentType: getStringFromConfig(config, "content_type"),
			EntityID:    getStringFromConfig(config, "hotel_id"),
			ModelName:   "text-embedding-3-small",
			Limit:       grs.config.MaxResults,
			Threshold:   0.7,
			Metadata: map[string]interface{}{
				"city":    getStringFromConfig(config, "city"),
				"country": getStringFromConfig(config, "country"),
			},
		}

		// Perform search
		results, err := grs.embeddingService.SearchEmbeddings(ctx, searchReq)
		if err != nil {
			return nil, fmt.Errorf("hotel search failed: %w", err)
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

		logger.FromContext(ctx).Debug("Hotel retriever search completed",
			"query", queryText,
			"results_count", len(documents),
		)

		return &ai.RetrieverResponse{
			Documents: documents,
		}, nil
	}

	genkit.DefineRetriever(grs.genkit, "hotel-information", retOpts, f)
	return nil
}

// setupMenuRetriever sets up the menu information retriever
func (grs *GenkitRAGService) setupMenuRetriever(ctx context.Context) error {
	retOpts := &ai.RetrieverOptions{
		ConfigSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"content_type": map[string]interface{}{
					"type":        "string",
					"description": "Type of content to search (description, ingredients, allergens, nutrition)",
					"enum":        []string{"description", "ingredients", "allergens", "nutrition"},
				},
				"menu_item_id": map[string]interface{}{
					"type":        "string",
					"description": "Specific menu item ID to search within",
				},
				"category": map[string]interface{}{
					"type":        "string",
					"description": "Filter by menu category",
				},
				"dietary_restrictions": map[string]interface{}{
					"type":        "array",
					"description": "Filter by dietary restrictions",
					"items": map[string]interface{}{
						"type": "string",
					},
				},
			},
		},
		Label: "Menu Information Retrieval",
		Supports: &ai.RetrieverSupports{
			Media: false,
		},
	}

	f := func(ctx context.Context, req *ai.RetrieverRequest) (*ai.RetrieverResponse, error) {
		config := extractRetrieverConfig(req.Options)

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
			ContentType: getStringFromConfig(config, "content_type"),
			EntityID:    getStringFromConfig(config, "menu_item_id"),
			ModelName:   "text-embedding-3-small",
			Limit:       grs.config.MaxResults,
			Threshold:   0.7,
			Metadata: map[string]interface{}{
				"category":             getStringFromConfig(config, "category"),
				"dietary_restrictions": config["dietary_restrictions"],
			},
		}

		results, err := grs.embeddingService.SearchEmbeddings(ctx, searchReq)
		if err != nil {
			return nil, fmt.Errorf("menu search failed: %w", err)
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

		logger.FromContext(ctx).Debug("Menu retriever search completed",
			"query", queryText,
			"results_count", len(documents),
		)

		return &ai.RetrieverResponse{
			Documents: documents,
		}, nil
	}

	genkit.DefineRetriever(grs.genkit, "menu-information", retOpts, f)
	return nil
}

// setupGuestPreferenceRetriever sets up the guest preference retriever
func (grs *GenkitRAGService) setupGuestPreferenceRetriever(ctx context.Context) error {
	retOpts := &ai.RetrieverOptions{
		ConfigSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"preference_type": map[string]interface{}{
					"type":        "string",
					"description": "Type of preference to search (dietary, room, service, activity)",
					"enum":        []string{"dietary", "room", "service", "activity"},
				},
				"guest_id": map[string]interface{}{
					"type":        "string",
					"description": "Specific guest ID to search within",
				},
				"importance_threshold": map[string]interface{}{
					"type":        "number",
					"description": "Minimum importance score for preferences",
					"minimum":     0.0,
					"maximum":     1.0,
				},
			},
		},
		Label: "Guest Preference Retrieval",
		Supports: &ai.RetrieverSupports{
			Media: false,
		},
	}

	f := func(ctx context.Context, req *ai.RetrieverRequest) (*ai.RetrieverResponse, error) {
		config := extractRetrieverConfig(req.Options)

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
			ContentType: getStringFromConfig(config, "preference_type"),
			EntityID:    getStringFromConfig(config, "guest_id"),
			ModelName:   "text-embedding-3-small",
			Limit:       grs.config.MaxResults,
			Threshold:   0.6, // Lower threshold for preferences
			Metadata: map[string]interface{}{
				"importance_threshold": config["importance_threshold"],
			},
		}

		results, err := grs.embeddingService.SearchEmbeddings(ctx, searchReq)
		if err != nil {
			return nil, fmt.Errorf("guest preference search failed: %w", err)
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

		logger.FromContext(ctx).Debug("Guest preference retriever search completed",
			"query", queryText,
			"results_count", len(documents),
		)

		return &ai.RetrieverResponse{
			Documents: documents,
		}, nil
	}

	genkit.DefineRetriever(grs.genkit, "guest-preferences", retOpts, f)
	return nil
}

// setupDestinationRetriever sets up the destination retriever
func (grs *GenkitRAGService) setupDestinationRetriever(ctx context.Context) error {
	retOpts := &ai.RetrieverOptions{
		ConfigSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"content_type": map[string]interface{}{
					"type":        "string",
					"description": "Type of content to search (description, attractions, reviews, location)",
					"enum":        []string{"description", "attractions", "reviews", "location"},
				},
				"destination_id": map[string]interface{}{
					"type":        "string",
					"description": "Specific destination ID to search within",
				},
				"city": map[string]interface{}{
					"type":        "string",
					"description": "Filter by city",
				},
			},
		},
		Label: "Destination Information Retrieval",
		Supports: &ai.RetrieverSupports{
			Media: false,
		},
	}

	f := func(ctx context.Context, req *ai.RetrieverRequest) (*ai.RetrieverResponse, error) {
		config := extractRetrieverConfig(req.Options)

		// Extract query text from documents
		var queryText string
		if req.Query != nil && len(req.Query.Content) > 0 {
			if textPart := req.Query.Content[0].Text; textPart != "" {
				queryText = textPart
			}
		}

		searchReq := &SearchRequest{
			Query:       queryText,
			TableName:   "destination",
			ContentType: getStringFromConfig(config, "content_type"),
			EntityID:    getStringFromConfig(config, "destination_id"),
			ModelName:   "text-embedding-3-small",
			Limit:       grs.config.MaxResults,
			Threshold:   0.7,
			Metadata: map[string]interface{}{
				"city": getStringFromConfig(config, "city"),
			},
		}

		results, err := grs.embeddingService.SearchEmbeddings(ctx, searchReq)
		if err != nil {
			return nil, fmt.Errorf("destination search failed: %w", err)
		}

		documents := make([]*ai.Document, 0, len(results))
		for _, result := range results {
			doc := &ai.Document{
				Content: []*ai.Part{ai.NewTextPart(result.Content)},
				Metadata: map[string]any{
					"destination_id": result.EntityID,
					"content_type":   result.ContentType,
					"similarity":     result.Score,
					"id":             result.ID,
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

	genkit.DefineRetriever(grs.genkit, "destination-information", retOpts, f)
	return nil
}

// setupServiceRetriever sets up the service retriever
func (grs *GenkitRAGService) setupServiceRetriever(ctx context.Context) error {
	retOpts := &ai.RetrieverOptions{
		ConfigSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"content_type": map[string]interface{}{
					"type":        "string",
					"description": "Type of content to search (description, features, pricing, availability)",
					"enum":        []string{"description", "features", "pricing", "availability"},
				},
				"service_id": map[string]interface{}{
					"type":        "string",
					"description": "Specific service ID to search within",
				},
				"service_type": map[string]interface{}{
					"type":        "string",
					"description": "Filter by service type",
				},
			},
		},
		Label: "Service Information Retrieval",
		Supports: &ai.RetrieverSupports{
			Media: false,
		},
	}

	f := func(ctx context.Context, req *ai.RetrieverRequest) (*ai.RetrieverResponse, error) {
		config := extractRetrieverConfig(req.Options)

		// Extract query text from documents
		var queryText string
		if req.Query != nil && len(req.Query.Content) > 0 {
			if textPart := req.Query.Content[0].Text; textPart != "" {
				queryText = textPart
			}
		}

		searchReq := &SearchRequest{
			Query:       queryText,
			TableName:   "service",
			ContentType: getStringFromConfig(config, "content_type"),
			EntityID:    getStringFromConfig(config, "service_id"),
			ModelName:   "text-embedding-3-small",
			Limit:       grs.config.MaxResults,
			Threshold:   0.7,
			Metadata: map[string]interface{}{
				"service_type": getStringFromConfig(config, "service_type"),
			},
		}

		results, err := grs.embeddingService.SearchEmbeddings(ctx, searchReq)
		if err != nil {
			return nil, fmt.Errorf("service search failed: %w", err)
		}

		documents := make([]*ai.Document, 0, len(results))
		for _, result := range results {
			doc := &ai.Document{
				Content: []*ai.Part{ai.NewTextPart(result.Content)},
				Metadata: map[string]any{
					"service_id":   result.EntityID,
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

	genkit.DefineRetriever(grs.genkit, "service-information", retOpts, f)
	return nil
}

// Helper function to extract retriever configuration
func extractRetrieverConfig(options interface{}) map[string]interface{} {
	config := make(map[string]interface{})

	if options == nil {
		return config
	}

	if opts, ok := options.(map[string]interface{}); ok {
		for key, value := range opts {
			config[key] = value
		}
	}

	return config
}

// Helper function to get string from config
func getStringFromConfig(config map[string]interface{}, key string) string {
	if value, exists := config[key]; exists {
		if str, ok := value.(string); ok {
			return str
		}
	}
	return ""
}
