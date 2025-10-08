package tests

import (
	"context"
	"fmt"
	"testing"
	"time"

	"q-maw/internal/config"
	"q-maw/internal/database"

	"github.com/firebase/genkit/go/genkit"
	"github.com/firebase/genkit/go/plugins/googlegenai"
)

// TestSimpleEmbeddingCreation tests simple embedding creation
func TestSimpleEmbeddingCreation(t *testing.T) {
	ctx := context.Background()

	// Load configuration
	cfg := config.Load()

	// Initialize Genkit
	g := genkit.Init(ctx,
		genkit.WithPlugins(&googlegenai.GoogleAI{}),
	)

	// Initialize database
	db, err := database.New(&cfg.Database, g)
	if err != nil {
		t.Fatalf("Failed to create database: %v", err)
	}
	defer db.Close()

	// Setup database
	if err := db.SetupDatabase(ctx); err != nil {
		t.Fatalf("Failed to setup database: %v", err)
	}

	// Create simple embedding service
	embeddingService := database.NewSimpleEmbeddingService(db.GetDB(), g, &cfg.Database)

	tests := []struct {
		name        string
		request     *database.SimpleEmbeddingRequest
		expectError bool
		description string
	}{
		{
			name: "Hotel Information Embedding",
			request: &database.SimpleEmbeddingRequest{
				Content:     "Luxury hotel with world-class spa services, fine dining restaurant, and panoramic city views. Located in the heart of downtown with easy access to major attractions.",
				ContentType: "description",
				EntityID:    "hotel-001",
				TableName:   "hotel",
				Metadata: map[string]interface{}{
					"name":    "Grand Plaza Hotel",
					"city":    "New York",
					"country": "USA",
					"rating":  5.0,
				},
			},
			expectError: false,
			description: "Test hotel information embedding creation",
		},
		{
			name: "Menu Item Embedding",
			request: &database.SimpleEmbeddingRequest{
				Content:     "Grilled Atlantic Salmon with lemon herb butter, seasonal vegetables, and wild rice pilaf. Gluten-free and dairy-free options available.",
				ContentType: "description",
				EntityID:    "menu-001",
				TableName:   "menu",
				Metadata: map[string]interface{}{
					"title":     "Grilled Atlantic Salmon",
					"category":  "main_course",
					"price":     32.99,
					"allergens": []string{"fish"},
				},
			},
			expectError: false,
			description: "Test menu item embedding creation",
		},
		{
			name: "Guest Preference Embedding",
			request: &database.SimpleEmbeddingRequest{
				Content:     "Prefers vegetarian cuisine, interested in spa services, enjoys cultural activities and museums",
				ContentType: "dietary",
				EntityID:    "guest-001",
				TableName:   "guest_preference",
				Metadata: map[string]interface{}{
					"importance_score": 0.9,
					"preference_type":  "dietary",
				},
			},
			expectError: false,
			description: "Test guest preference embedding creation",
		},
		{
			name: "Invalid Request - Missing Content",
			request: &database.SimpleEmbeddingRequest{
				Content:     "",
				ContentType: "description",
				EntityID:    "invalid-001",
				TableName:   "hotel",
			},
			expectError: true,
			description: "Test error handling for invalid embedding request",
		},
		{
			name: "Invalid Request - Missing EntityID",
			request: &database.SimpleEmbeddingRequest{
				Content:     "Valid content",
				ContentType: "description",
				EntityID:    "",
				TableName:   "hotel",
			},
			expectError: true,
			description: "Test error handling for missing EntityID",
		},
		{
			name: "Invalid Request - Missing TableName",
			request: &database.SimpleEmbeddingRequest{
				Content:     "Valid content",
				ContentType: "description",
				EntityID:    "entity-001",
				TableName:   "",
			},
			expectError: true,
			description: "Test error handling for missing TableName",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			result, err := embeddingService.CreateEmbedding(ctx, test.request)

			if test.expectError {
				if err == nil {
					t.Errorf("Expected error but got none")
				}
			} else {
				if err != nil {
					t.Errorf("Unexpected error: %v", err)
				} else if result == nil {
					t.Errorf("Expected result but got nil")
				} else {
					// Validate result structure
					ValidateSimpleEmbeddingResult(t, result)
					t.Logf("Simple embedding created successfully: %s", result.ID)
					t.Logf("Embedding dimensions: %d", len(result.Embedding))
				}
			}
		})
	}
}

// TestSimpleEmbeddingSearch tests simple embedding search functionality
func TestSimpleEmbeddingSearch(t *testing.T) {
	ctx := context.Background()

	// Load configuration
	cfg := config.Load()

	// Initialize Genkit
	g := genkit.Init(ctx,
		genkit.WithPlugins(&googlegenai.GoogleAI{}),
	)

	// Initialize database
	db, err := database.New(&cfg.Database, g)
	if err != nil {
		t.Fatalf("Failed to create database: %v", err)
	}
	defer db.Close()

	// Setup database
	if err := db.SetupDatabase(ctx); err != nil {
		t.Fatalf("Failed to setup database: %v", err)
	}

	// Create simple embedding service
	embeddingService := database.NewSimpleEmbeddingService(db.GetDB(), g, &cfg.Database)

	// First create some test embeddings
	testRequests := []*database.SimpleEmbeddingRequest{
		{
			Content:     "Luxury hotel with world-class spa services, fine dining restaurant, and panoramic city views",
			ContentType: "description",
			EntityID:    "hotel-001",
			TableName:   "hotel",
			Metadata: map[string]interface{}{
				"name":    "Grand Plaza Hotel",
				"city":    "New York",
				"country": "USA",
			},
		},
		{
			Content:     "Modern business hotel with conference facilities and high-speed internet",
			ContentType: "description",
			EntityID:    "hotel-002",
			TableName:   "hotel",
			Metadata: map[string]interface{}{
				"name":    "Business Center Hotel",
				"city":    "San Francisco",
				"country": "USA",
			},
		},
		{
			Content:     "Grilled Atlantic Salmon with lemon herb butter, seasonal vegetables, and wild rice pilaf",
			ContentType: "description",
			EntityID:    "menu-001",
			TableName:   "menu",
			Metadata: map[string]interface{}{
				"title":    "Grilled Atlantic Salmon",
				"category": "main_course",
				"price":    32.99,
			},
		},
	}

	// Create test embeddings
	for _, req := range testRequests {
		_, err := embeddingService.CreateEmbedding(ctx, req)
		if err != nil {
			t.Logf("Warning: Failed to create test embedding: %v", err)
		}
	}

	// Test search functionality
	searchTests := []struct {
		name        string
		request     *database.SimpleSearchRequest
		expectError bool
		description string
	}{
		{
			name: "Hotel Search - Luxury Spa",
			request: &database.SimpleSearchRequest{
				Query:       "luxury hotel with spa services",
				TableName:   "hotel",
				ContentType: "description",
				Limit:       5,
				Threshold:   0.7,
			},
			expectError: false,
			description: "Test hotel search for luxury spa services",
		},
		{
			name: "Hotel Search - Business",
			request: &database.SimpleSearchRequest{
				Query:       "business hotel with conference facilities",
				TableName:   "hotel",
				ContentType: "description",
				Limit:       5,
				Threshold:   0.7,
			},
			expectError: false,
			description: "Test hotel search for business facilities",
		},
		{
			name: "Menu Search - Seafood",
			request: &database.SimpleSearchRequest{
				Query:       "grilled salmon with vegetables",
				TableName:   "menu",
				ContentType: "description",
				Limit:       5,
				Threshold:   0.7,
			},
			expectError: false,
			description: "Test menu search for seafood items",
		},
		{
			name: "Invalid Search - Missing Query",
			request: &database.SimpleSearchRequest{
				Query:       "",
				TableName:   "hotel",
				ContentType: "description",
				Limit:       5,
				Threshold:   0.7,
			},
			expectError: true,
			description: "Test error handling for missing query",
		},
		{
			name: "Invalid Search - Missing TableName",
			request: &database.SimpleSearchRequest{
				Query:       "test query",
				TableName:   "",
				ContentType: "description",
				Limit:       5,
				Threshold:   0.7,
			},
			expectError: true,
			description: "Test error handling for missing table name",
		},
	}

	for _, test := range searchTests {
		t.Run(test.name, func(t *testing.T) {
			results, err := embeddingService.SearchEmbeddings(ctx, test.request)

			if test.expectError {
				if err == nil {
					t.Errorf("Expected error but got none")
				}
			} else {
				if err != nil {
					t.Errorf("Unexpected error: %v", err)
				} else {
					t.Logf("Search completed: %d results found", len(results))
					for i, result := range results {
						ValidateSimpleSearchResult(t, result)
						t.Logf("Result %d: Score %.3f, Content: %.50s...", i+1, result.Score, result.Content)
					}
				}
			}
		})
	}
}

// TestSimpleEmbeddingBatchProcessing tests batch processing functionality
func TestSimpleEmbeddingBatchProcessing(t *testing.T) {
	ctx := context.Background()

	// Load configuration
	cfg := config.Load()

	// Initialize Genkit
	g := genkit.Init(ctx,
		genkit.WithPlugins(&googlegenai.GoogleAI{}),
	)

	// Initialize database
	db, err := database.New(&cfg.Database, g)
	if err != nil {
		t.Fatalf("Failed to create database: %v", err)
	}
	defer db.Close()

	// Setup database
	if err := db.SetupDatabase(ctx); err != nil {
		t.Fatalf("Failed to setup database: %v", err)
	}

	// Create simple embedding service
	embeddingService := database.NewSimpleEmbeddingService(db.GetDB(), g, &cfg.Database)

	t.Run("BatchEmbeddingCreation", func(t *testing.T) {
		batchRequests := []*database.SimpleEmbeddingRequest{
			{
				Content:     "Luxury hotel with world-class spa services",
				ContentType: "description",
				EntityID:    "hotel-001",
				TableName:   "hotel",
				Metadata: map[string]interface{}{
					"name": "Grand Plaza Hotel",
					"city": "New York",
				},
			},
			{
				Content:     "Modern business hotel with conference facilities",
				ContentType: "description",
				EntityID:    "hotel-002",
				TableName:   "hotel",
				Metadata: map[string]interface{}{
					"name": "Business Center Hotel",
					"city": "San Francisco",
				},
			},
			{
				Content:     "Caesar Salad with romaine lettuce and parmesan cheese",
				ContentType: "description",
				EntityID:    "menu-001",
				TableName:   "menu",
				Metadata: map[string]interface{}{
					"title":    "Caesar Salad",
					"category": "appetizer",
					"price":    12.99,
				},
			},
		}

		// Process batch requests individually (simple embedding service doesn't have batch method)
		var results []*database.SimpleEmbeddingResult
		for _, req := range batchRequests {
			result, err := embeddingService.CreateEmbedding(ctx, req)
			if err != nil {
				t.Logf("Warning: Failed to create embedding for %s: %v", req.EntityID, err)
				continue
			}
			results = append(results, result)
		}

		t.Logf("Batch processing completed: %d items processed", len(results))
		for i, result := range results {
			ValidateSimpleEmbeddingResult(t, result)
			t.Logf("Batch item %d: %s", i+1, result.ID)
		}
	})
}

// TestSimpleEmbeddingPerformance tests performance characteristics
func TestSimpleEmbeddingPerformance(t *testing.T) {
	ctx := context.Background()

	// Load configuration
	cfg := config.Load()

	// Initialize Genkit
	g := genkit.Init(ctx,
		genkit.WithPlugins(&googlegenai.GoogleAI{}),
	)

	// Initialize database
	db, err := database.New(&cfg.Database, g)
	if err != nil {
		t.Fatalf("Failed to create database: %v", err)
	}
	defer db.Close()

	// Setup database
	if err := db.SetupDatabase(ctx); err != nil {
		t.Fatalf("Failed to setup database: %v", err)
	}

	// Create simple embedding service
	embeddingService := database.NewSimpleEmbeddingService(db.GetDB(), g, &cfg.Database)

	t.Run("EmbeddingCreationPerformance", func(t *testing.T) {
		request := &database.SimpleEmbeddingRequest{
			Content:     "Test content for performance testing",
			ContentType: "description",
			EntityID:    "perf-test-001",
			TableName:   "test",
			Metadata: map[string]interface{}{
				"test": true,
			},
		}

		start := time.Now()
		result, err := embeddingService.CreateEmbedding(ctx, request)
		duration := time.Since(start)

		if err != nil {
			t.Errorf("Performance test failed: %v", err)
		} else {
			ValidateSimpleEmbeddingResult(t, result)
			t.Logf("Embedding creation took: %v", duration)

			// Performance assertion (adjust threshold as needed)
			if duration > 30*time.Second {
				t.Errorf("Embedding creation took too long: %v", duration)
			}
		}
	})

	t.Run("SearchPerformance", func(t *testing.T) {
		searchRequest := &database.SimpleSearchRequest{
			Query:       "test search query",
			TableName:   "test",
			ContentType: "description",
			Limit:       5,
			Threshold:   0.7,
		}

		start := time.Now()
		results, err := embeddingService.SearchEmbeddings(ctx, searchRequest)
		duration := time.Since(start)

		if err != nil {
			t.Logf("Search performance test warning: %v", err)
		} else {
			t.Logf("Search completed in: %v, found %d results", duration, len(results))

			// Performance assertion (adjust threshold as needed)
			if duration > 10*time.Second {
				t.Errorf("Search took too long: %v", duration)
			}
		}
	})
}

// TestSimpleEmbeddingConcurrency tests concurrent operations
func TestSimpleEmbeddingConcurrency(t *testing.T) {
	ctx := context.Background()

	// Load configuration
	cfg := config.Load()

	// Initialize Genkit
	g := genkit.Init(ctx,
		genkit.WithPlugins(&googlegenai.GoogleAI{}),
	)

	// Initialize database
	db, err := database.New(&cfg.Database, g)
	if err != nil {
		t.Fatalf("Failed to create database: %v", err)
	}
	defer db.Close()

	// Setup database
	if err := db.SetupDatabase(ctx); err != nil {
		t.Fatalf("Failed to setup database: %v", err)
	}

	// Create simple embedding service
	embeddingService := database.NewSimpleEmbeddingService(db.GetDB(), g, &cfg.Database)

	t.Run("ConcurrentEmbeddingCreation", func(t *testing.T) {
		const numGoroutines = 5
		done := make(chan error, numGoroutines)

		for i := 0; i < numGoroutines; i++ {
			go func(index int) {
				request := &database.SimpleEmbeddingRequest{
					Content:     fmt.Sprintf("Concurrent test content %d", index),
					ContentType: "description",
					EntityID:    fmt.Sprintf("concurrent-test-%d", index),
					TableName:   "test",
					Metadata: map[string]interface{}{
						"index": index,
					},
				}

				_, err := embeddingService.CreateEmbedding(ctx, request)
				done <- err
			}(i)
		}

		// Wait for all goroutines to complete
		for i := 0; i < numGoroutines; i++ {
			select {
			case err := <-done:
				if err != nil {
					t.Logf("Concurrent embedding creation warning %d: %v", i, err)
				}
			case <-time.After(30 * time.Second):
				t.Fatal("Concurrent embedding creation timeout")
			}
		}

		t.Logf("Successfully handled %d concurrent embedding creations", numGoroutines)
	})

	t.Run("ConcurrentSearch", func(t *testing.T) {
		const numGoroutines = 5
		done := make(chan error, numGoroutines)

		for i := 0; i < numGoroutines; i++ {
			go func(index int) {
				searchRequest := &database.SimpleSearchRequest{
					Query:       fmt.Sprintf("concurrent search query %d", index),
					TableName:   "test",
					ContentType: "description",
					Limit:       5,
					Threshold:   0.7,
				}

				_, err := embeddingService.SearchEmbeddings(ctx, searchRequest)
				done <- err
			}(i)
		}

		// Wait for all goroutines to complete
		for i := 0; i < numGoroutines; i++ {
			select {
			case err := <-done:
				if err != nil {
					t.Logf("Concurrent search warning %d: %v", i, err)
				}
			case <-time.After(30 * time.Second):
				t.Fatal("Concurrent search timeout")
			}
		}

		t.Logf("Successfully handled %d concurrent searches", numGoroutines)
	})
}

// ValidateSimpleEmbeddingResult validates simple embedding result structure
func ValidateSimpleEmbeddingResult(t *testing.T, result *database.SimpleEmbeddingResult) {
	if result == nil {
		t.Error("Simple embedding result is nil")
		return
	}

	if result.ID == "" {
		t.Error("Simple embedding result ID is empty")
	}

	if result.EntityID == "" {
		t.Error("Simple embedding result EntityID is empty")
	}

	if result.ContentType == "" {
		t.Error("Simple embedding result ContentType is empty")
	}

	if result.Content == "" {
		t.Error("Simple embedding result Content is empty")
	}

	if len(result.Embedding) == 0 {
		t.Error("Simple embedding result has no embedding vector")
	}

	if result.CreatedAt.IsZero() {
		t.Error("Simple embedding result CreatedAt is zero")
	}
}

// ValidateSimpleSearchResult validates simple search result structure
func ValidateSimpleSearchResult(t *testing.T, result *database.SimpleSearchResult) {
	if result == nil {
		t.Error("Simple search result is nil")
		return
	}

	if result.ID == "" {
		t.Error("Simple search result ID is empty")
	}

	if result.Content == "" {
		t.Error("Simple search result Content is empty")
	}

	if result.Score < 0 || result.Score > 1 {
		t.Errorf("Simple search result Score %f is not between 0 and 1", result.Score)
	}
}
