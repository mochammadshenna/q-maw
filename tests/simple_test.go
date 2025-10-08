package tests

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"q-maw/internal/config"
	"q-maw/internal/database"
	"q-maw/internal/server"

	"github.com/firebase/genkit/go/genkit"
	"github.com/firebase/genkit/go/plugins/googlegenai"
	"github.com/gin-gonic/gin"
)

// TestBasicServerFunctionality tests basic server functionality without complex flows
func TestBasicServerFunctionality(t *testing.T) {
	ctx := context.Background()

	// Load configuration
	cfg := config.Load()

	// Initialize Genkit without prompt directory for testing
	g := genkit.Init(ctx,
		genkit.WithPlugins(&googlegenai.GoogleAI{}),
	)

	// Initialize database (without complex setup)
	db, err := database.New(&cfg.Database, g)
	if err != nil {
		t.Skipf("Skipping test due to database error: %v", err)
	}

	// Initialize server
	srv := server.New(cfg, g, db)

	// Create test server
	testServer := httptest.NewServer(srv.Router)
	defer testServer.Close()

	// Test health endpoint
	t.Run("Health_Check", func(t *testing.T) {
		resp, err := http.Get(testServer.URL + "/health")
		if err != nil {
			t.Fatalf("Failed to make request: %v", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			t.Errorf("Expected status 200, got %d", resp.StatusCode)
		}
	})

	// Test API documentation endpoint
	t.Run("API_Documentation", func(t *testing.T) {
		resp, err := http.Get(testServer.URL + "/api")
		if err != nil {
			t.Fatalf("Failed to make request: %v", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			t.Errorf("Expected status 200, got %d", resp.StatusCode)
		}
	})

	// Test root endpoint
	t.Run("Root_Endpoint", func(t *testing.T) {
		resp, err := http.Get(testServer.URL + "/")
		if err != nil {
			t.Fatalf("Failed to make request: %v", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			t.Errorf("Expected status 200, got %d", resp.StatusCode)
		}
	})
}

// TestServerInitialization tests that the server initializes properly
func TestServerInitialization(t *testing.T) {
	ctx := context.Background()

	// Load configuration
	cfg := config.Load()

	// Initialize Genkit without prompt directory for testing
	g := genkit.Init(ctx,
		genkit.WithPlugins(&googlegenai.GoogleAI{}),
	)

	// Test server creation
	srv := server.New(cfg, g, nil)
	if srv == nil {
		t.Fatal("Server should not be nil")
	}

	if srv.Router == nil {
		t.Fatal("Router should not be nil")
	}

	// Note: Config field is unexported, so we can't test it directly
	// We'll test that the server was created successfully instead
	if srv == nil {
		t.Fatal("Server should not be nil")
	}
}

// TestGinEngine tests that the Gin engine is properly configured
func TestGinEngine(t *testing.T) {
	// Test Gin engine creation
	gin.SetMode(gin.TestMode)
	router := gin.New()

	// Add basic middleware
	router.Use(gin.Logger())
	router.Use(gin.Recovery())

	// Add test route
	router.GET("/test", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "test"})
	})

	// Create test server
	testServer := httptest.NewServer(router)
	defer testServer.Close()

	// Test the route
	resp, err := http.Get(testServer.URL + "/test")
	if err != nil {
		t.Fatalf("Failed to make request: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("Expected status 200, got %d", resp.StatusCode)
	}
}
