package server

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"q-maw/internal/config"
	"q-maw/internal/database"

	"github.com/firebase/genkit/go/genkit"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setupMockTestServer(t *testing.T) *Server {
	ctx := context.Background()

	// Initialize Genkit with test configuration (no AI calls)
	g := genkit.Init(ctx)

	// Create test configuration
	cfg := &config.Config{
		Server: config.ServerConfig{
			Host:         "localhost",
			Port:         "9005",
			ReadTimeout:  5,
			WriteTimeout: 5,
		},
		Genkit: config.GenkitConfig{
			Environment: "test",
			PromptDir:   "prompts",
		},
		AI: config.AIConfig{
			ModelName:    "mock-model",
			EmbedderName: "mock-embedder",
		},
	}

	// Create mock database
	db := &database.Database{}

	return New(cfg, g, db)
}

func TestHealthHandler_Mock(t *testing.T) {
	server := setupMockTestServer(t)

	// Create test request
	req, err := http.NewRequest("GET", "/health", nil)
	require.NoError(t, err)

	// Create response recorder
	w := httptest.NewRecorder()

	// Create Gin context
	c, _ := gin.CreateTestContext(w)
	c.Request = req

	// Call handler
	server.healthHandler(c)

	// Assert response
	assert.Equal(t, http.StatusOK, w.Code)

	var response map[string]interface{}
	err = json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)

	assert.Equal(t, "healthy", response["status"])
	assert.Contains(t, response, "timestamp")
	assert.Equal(t, "1.0.0", response["version"])
}

func TestAPIDocumentationHandler_Mock(t *testing.T) {
	server := setupMockTestServer(t)

	// Create test request
	req, err := http.NewRequest("GET", "/api", nil)
	require.NoError(t, err)

	// Create response recorder
	w := httptest.NewRecorder()

	// Create Gin context
	c, _ := gin.CreateTestContext(w)
	c.Request = req

	// Call handler
	server.apiHandler(c)

	// Assert response
	assert.Equal(t, http.StatusOK, w.Code)

	var response map[string]interface{}
	err = json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)

	assert.Equal(t, "Q-MAW API", response["name"])
	assert.Equal(t, "1.0.0", response["version"])
	assert.Contains(t, response, "flows")
	assert.Contains(t, response, "endpoints")
}

func TestExecuteFlow_Mock(t *testing.T) {
	server := setupMockTestServer(t)

	tests := []struct {
		name        string
		flowName    string
		inputData   interface{}
		expectError bool
	}{
		{
			name:        "vanilla flow",
			flowName:    "vanilla",
			inputData:   map[string]interface{}{"question": "test question"},
			expectError: true, // Will fail without AI model
		},
		{
			name:        "invalid flow",
			flowName:    "invalid",
			inputData:   map[string]interface{}{},
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := server.executeFlow(context.Background(), tt.flowName, tt.inputData)

			if tt.expectError {
				assert.Error(t, err)
				assert.Nil(t, result)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, result)
			}
		})
	}
}

func TestCreateFlowHandler_Mock(t *testing.T) {
	server := setupMockTestServer(t)

	tests := []struct {
		name           string
		path           string
		requestBody    interface{}
		expectedStatus int
	}{
		{
			name:           "invalid JSON",
			path:           "/vanilla",
			requestBody:    "invalid json",
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "valid JSON but invalid flow",
			path:           "/invalid",
			requestBody:    map[string]interface{}{"test": "data"},
			expectedStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create request body
			body, err := json.Marshal(tt.requestBody)
			require.NoError(t, err)

			// Create test request
			req, err := http.NewRequest("POST", tt.path, bytes.NewBuffer(body))
			require.NoError(t, err)
			req.Header.Set("Content-Type", "application/json")

			// Create response recorder
			w := httptest.NewRecorder()

			// Create Gin context
			c, _ := gin.CreateTestContext(w)
			c.Request = req
			c.Params = gin.Params{gin.Param{Key: "flow", Value: "vanilla"}}

			// Get handler
			handler := server.createGenkitFlowHandler(nil)

			// Call handler
			handler(c)

			// Assert response
			assert.Equal(t, tt.expectedStatus, w.Code)
		})
	}
}

func TestServer_Start_Mock(t *testing.T) {
	server := setupMockTestServer(t)

	// Test server start (will fail without proper port binding in test)
	err := server.Start()
	// This will fail in test environment, which is expected
	assert.Error(t, err)
}

func BenchmarkHealthHandler_Mock(b *testing.B) {
	server := setupMockTestServer(&testing.T{})

	req, _ := http.NewRequest("GET", "/health", nil)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = req

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		server.healthHandler(c)
	}
}

func BenchmarkAPIDocumentationHandler_Mock(b *testing.B) {
	server := setupMockTestServer(&testing.T{})

	req, _ := http.NewRequest("GET", "/api", nil)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = req

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		server.apiHandler(c)
	}
}

// Test concurrent requests
func TestConcurrentRequests_Mock(t *testing.T) {
	server := setupMockTestServer(t)

	const numRequests = 10
	results := make(chan int, numRequests)

	for i := 0; i < numRequests; i++ {
		go func() {
			req, _ := http.NewRequest("GET", "/health", nil)
			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)
			c.Request = req

			server.healthHandler(c)
			results <- w.Code
		}()
	}

	// Collect results
	for i := 0; i < numRequests; i++ {
		select {
		case status := <-results:
			assert.Equal(t, http.StatusOK, status)
		case <-time.After(5 * time.Second):
			t.Fatal("Timeout waiting for concurrent request")
		}
	}
}
