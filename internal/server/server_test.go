package server

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"q-maw/internal/config"
	"q-maw/internal/database"

	"github.com/firebase/genkit/go/genkit"
	"github.com/firebase/genkit/go/plugins/googlegenai"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setupTestServer(t *testing.T) *Server {
	ctx := context.Background()

	// Set test API key for testing
	os.Setenv("GEMINI_API_KEY", "test-key")

	// Initialize Genkit with test configuration
	g := genkit.Init(ctx,
		genkit.WithPlugins(&googlegenai.GoogleAI{}),
		genkit.WithPromptDir("../../prompts"),
	)

	// Create test configuration
	cfg := &config.Config{
		Server: config.ServerConfig{
			Host:         "localhost",
			Port:         "9005",
			ReadTimeout:  30,
			WriteTimeout: 30,
		},
		Genkit: config.GenkitConfig{
			Environment: "test",
			PromptDir:   "prompts",
		},
		AI: config.AIConfig{
			ModelName:    "googleai/gemini-2.5-flash",
			EmbedderName: "text-embedding-004",
		},
	}

	// Create mock database
	db := &database.Database{}

	return New(cfg, g, db)
}

func TestHealthHandler(t *testing.T) {
	server := setupTestServer(t)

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

	// Assertions
	assert.Equal(t, http.StatusOK, w.Code)

	var response map[string]interface{}
	err = json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)

	assert.Equal(t, "healthy", response["status"])
	assert.NotNil(t, response["timestamp"])
	assert.Equal(t, "1.0.0", response["version"])
}

func TestAPIDocumentationHandler(t *testing.T) {
	server := setupTestServer(t)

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

	// Assertions
	assert.Equal(t, http.StatusOK, w.Code)

	var response map[string]interface{}
	err = json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)

	assert.Equal(t, "Q-MAW API", response["name"])
	assert.Equal(t, "1.0.0", response["version"])
	assert.Equal(t, "AI-powered developer management system with hybrid architecture", response["description"])
	assert.NotNil(t, response["flows"])
	assert.NotNil(t, response["endpoints"])
}

func TestExecuteFlow_Vanilla(t *testing.T) {
	server := setupTestServer(t)

	// Test input
	inputData := map[string]interface{}{
		"question": "What is a good appetizer?",
	}

	// Execute flow
	result, err := server.executeFlow(context.Background(), "vanilla", inputData)
	require.NoError(t, err)

	// Assertions
	resultMap, ok := result.(gin.H)
	require.True(t, ok)
	assert.NotNil(t, resultMap["text"])
	assert.IsType(t, "", resultMap["text"])
}

func TestExecuteFlow_Generate(t *testing.T) {
	server := setupTestServer(t)

	// Test input
	inputData := map[string]interface{}{
		"prompt": "Say hello world",
	}

	// Execute flow
	result, err := server.executeFlow(context.Background(), "generate", inputData)
	require.NoError(t, err)

	// Assertions
	assert.IsType(t, "", result)
	assert.NotEmpty(t, result)
}

func TestExecuteFlow_Chat(t *testing.T) {
	server := setupTestServer(t)

	// Test input
	inputData := map[string]interface{}{
		"message":    "Hello, how are you?",
		"session_id": "test_session",
	}

	// Execute flow
	result, err := server.executeFlow(context.Background(), "chat", inputData)
	require.NoError(t, err)

	// Assertions
	resultMap, ok := result.(gin.H)
	require.True(t, ok)
	assert.NotNil(t, resultMap["response"])
	assert.Equal(t, "test_session", resultMap["session_id"])
	assert.NotNil(t, resultMap["timestamp"])
}

func TestExecuteFlow_GenerateStructured(t *testing.T) {
	server := setupTestServer(t)

	// Test input
	inputData := map[string]interface{}{
		"theme":   "Italian",
		"course":  "main",
		"dietary": "vegetarian",
	}

	// Execute flow
	result, err := server.executeFlow(context.Background(), "generate-structured", inputData)
	require.NoError(t, err)

	// Assertions
	resultMap, ok := result.(gin.H)
	require.True(t, ok)
	assert.NotNil(t, resultMap["name"])
	assert.NotNil(t, resultMap["description"])
	assert.NotNil(t, resultMap["price"])
	assert.NotNil(t, resultMap["ingredients"])
	assert.NotNil(t, resultMap["allergens"])
	assert.NotNil(t, resultMap["dietary"])
}

func TestExecuteFlow_GenerateStreaming(t *testing.T) {
	server := setupTestServer(t)

	// Test input
	inputData := map[string]interface{}{
		"prompt": "Create a simple menu",
	}

	// Execute flow
	result, err := server.executeFlow(context.Background(), "generate-streaming", inputData)
	require.NoError(t, err)

	// Assertions
	resultMap, ok := result.(gin.H)
	require.True(t, ok)
	assert.NotNil(t, resultMap["stream"])
	assert.IsType(t, "", resultMap["stream"])
}

func TestExecuteFlow_GenerateMultimodal(t *testing.T) {
	server := setupTestServer(t)

	// Test input
	inputData := map[string]interface{}{
		"image_url": "https://example.com/menu.jpg",
		"question":  "What are the vegetarian options?",
	}

	// Execute flow
	result, err := server.executeFlow(context.Background(), "generate-multimodal", inputData)
	require.NoError(t, err)

	// Assertions
	resultMap, ok := result.(gin.H)
	require.True(t, ok)
	assert.NotNil(t, resultMap["analysis"])
	assert.NotNil(t, resultMap["items"])
}

func TestExecuteFlow_RAGMenu(t *testing.T) {
	server := setupTestServer(t)

	// Test input
	inputData := map[string]interface{}{
		"query":       "Find spicy dishes",
		"max_results": 3.0,
	}

	// Execute flow
	result, err := server.executeFlow(context.Background(), "rag-menu", inputData)
	require.NoError(t, err)

	// Assertions
	resultMap, ok := result.(gin.H)
	require.True(t, ok)
	assert.NotNil(t, resultMap["results"])
	assert.NotNil(t, resultMap["query"])
	assert.NotNil(t, resultMap["total_results"])
}

func TestExecuteFlow_VisionMenu(t *testing.T) {
	server := setupTestServer(t)

	// Test input
	inputData := map[string]interface{}{
		"image_url": "https://example.com/restaurant.jpg",
		"context":   "Analyze this restaurant menu",
	}

	// Execute flow
	result, err := server.executeFlow(context.Background(), "vision-menu", inputData)
	require.NoError(t, err)

	// Assertions
	resultMap, ok := result.(gin.H)
	require.True(t, ok)
	assert.NotNil(t, resultMap["analysis"])
	assert.NotNil(t, resultMap["menu_items"])
}

func TestExecuteFlow_InvalidFlow(t *testing.T) {
	server := setupTestServer(t)

	// Test input
	inputData := map[string]interface{}{
		"test": "data",
	}

	// Execute flow
	result, err := server.executeFlow(context.Background(), "invalid-flow", inputData)
	require.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "not implemented")
}

func TestExecuteFlow_InvalidInput(t *testing.T) {
	server := setupTestServer(t)

	// Test with invalid input type
	inputData := "invalid input"

	// Execute flow
	result, err := server.executeFlow(context.Background(), "vanilla", inputData)
	require.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "invalid input format")
}

func TestExecuteFlow_MissingRequiredFields(t *testing.T) {
	server := setupTestServer(t)

	// Test input without required fields
	inputData := map[string]interface{}{
		"wrong_field": "value",
	}

	// Execute flow
	result, err := server.executeFlow(context.Background(), "vanilla", inputData)
	require.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "question field is required")
}

func TestCreateFlowHandler_ValidJSON(t *testing.T) {
	server := setupTestServer(t)

	// Create test request
	requestBody := map[string]interface{}{
		"question": "What is a good appetizer?",
	}
	jsonBody, _ := json.Marshal(requestBody)

	req, err := http.NewRequest("POST", "/vanilla", bytes.NewBuffer(jsonBody))
	require.NoError(t, err)
	req.Header.Set("Content-Type", "application/json")

	// Create response recorder
	w := httptest.NewRecorder()

	// Create Gin context
	c, _ := gin.CreateTestContext(w)
	c.Request = req

	// Get handler
	handler := server.createGenkitFlowHandler(nil)

	// Call handler
	handler(c)

	// Assertions
	assert.Equal(t, http.StatusOK, w.Code)

	var response map[string]interface{}
	err = json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)

	assert.NotNil(t, response["text"])
}

func TestCreateFlowHandler_InvalidJSON(t *testing.T) {
	server := setupTestServer(t)

	// Create test request with invalid JSON
	req, err := http.NewRequest("POST", "/vanilla", bytes.NewBufferString("invalid json"))
	require.NoError(t, err)
	req.Header.Set("Content-Type", "application/json")

	// Create response recorder
	w := httptest.NewRecorder()

	// Create Gin context
	c, _ := gin.CreateTestContext(w)
	c.Request = req

	// Get handler
	handler := server.createGenkitFlowHandler(nil)

	// Call handler
	handler(c)

	// Assertions
	assert.Equal(t, http.StatusBadRequest, w.Code)

	var response map[string]interface{}
	err = json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)

	assert.Contains(t, response["error"], "invalid JSON input")
}

func TestCreateFlowHandler_FlowError(t *testing.T) {
	server := setupTestServer(t)

	// Create test request for invalid flow
	requestBody := map[string]interface{}{
		"test": "data",
	}
	jsonBody, _ := json.Marshal(requestBody)

	req, err := http.NewRequest("POST", "/invalid-flow", bytes.NewBuffer(jsonBody))
	require.NoError(t, err)
	req.Header.Set("Content-Type", "application/json")

	// Create response recorder
	w := httptest.NewRecorder()

	// Create Gin context
	c, _ := gin.CreateTestContext(w)
	c.Request = req

	// Get handler
	handler := server.createGenkitFlowHandler(nil)

	// Call handler
	handler(c)

	// Assertions
	assert.Equal(t, http.StatusInternalServerError, w.Code)

	var response map[string]interface{}
	err = json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)

	assert.Contains(t, response["error"], "not implemented")
}

// Benchmark tests
func BenchmarkExecuteFlow_Vanilla(b *testing.B) {
	server := setupTestServer(&testing.T{})

	inputData := map[string]interface{}{
		"question": "What is a good appetizer?",
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := server.executeFlow(context.Background(), "vanilla", inputData)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkExecuteFlow_Generate(b *testing.B) {
	server := setupTestServer(&testing.T{})

	inputData := map[string]interface{}{
		"prompt": "Say hello world",
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := server.executeFlow(context.Background(), "generate", inputData)
		if err != nil {
			b.Fatal(err)
		}
	}
}
